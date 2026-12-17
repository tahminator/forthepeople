package service

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"mime"
	netmail "net/mail"
	"path"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"
	"uuid"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/mail"
	"github.com/tahminator/forthepeople/apps/eml/internal/metrics"
	"github.com/tahminator/forthepeople/apps/eml/internal/repository"
	"github.com/tahminator/forthepeople/apps/eml/internal/sanitize"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/ratelimit"
	"github.com/tahminator/forthepeople/internal/users"
)

const (
	draftPageSize        = 30
	contactLimit         = 15
	contactLookupTimeout = 2500 * time.Millisecond
	maxContactQuery      = 100
	syncAfterTimeout     = 2 * time.Minute
	fallbackFilename     = "attachment"
	fallbackMIMEType     = "application/octet-stream"
)

var sendLimit = ratelimit.Limit{Scope: domain.RateLimitScopeSend, Max: 100, Window: time.Hour}

type DraftStart struct {
	MailboxID *uuid.UUID
	Mode      domain.DraftMode
	MessageID *uuid.UUID
}

type DraftPage struct {
	Items      []domain.Draft
	NextCursor *string
}

type NewAttachment struct {
	Filename string
	MIMEType string
	Content  []byte
}

type SendResult struct {
	MailboxID uuid.UUID
	ThreadID  *uuid.UUID
}

type MailboxSyncer interface {
	SyncMailbox(ctx context.Context, user users.User, mailboxID uuid.UUID) error
}

type DraftDependencies struct {
	Access    MailOpener
	Drafts    repository.DraftRepository
	Contacts  repository.ContactRepository
	Messages  repository.MessageRepository
	Threads   repository.ThreadRepository
	Folders   repository.FolderRepository
	Mailboxes repository.MailboxRepository
	Syncer    MailboxSyncer
	Limiter   *ratelimit.Limiter
	Recorder  metrics.Recorder
	Now       func() time.Time
}

type DraftService struct {
	access     MailOpener
	drafts     repository.DraftRepository
	contacts   repository.ContactRepository
	messages   repository.MessageRepository
	threads    repository.ThreadRepository
	folders    repository.FolderRepository
	mailboxes  repository.MailboxRepository
	syncer     MailboxSyncer
	limiter    *ratelimit.Limiter
	recorder   metrics.Recorder
	now        func() time.Time
	background func(func())
}

func NewDraftService(deps DraftDependencies) *DraftService {
	now := deps.Now

	if now == nil {
		now = time.Now
	}

	return &DraftService{
		access:     deps.Access,
		drafts:     deps.Drafts,
		contacts:   deps.Contacts,
		messages:   deps.Messages,
		threads:    deps.Threads,
		folders:    deps.Folders,
		mailboxes:  deps.Mailboxes,
		syncer:     deps.Syncer,
		limiter:    deps.Limiter,
		recorder:   deps.Recorder,
		now:        now,
		background: func(task func()) { go task() },
	}
}

func (s *DraftService) List(ctx context.Context, user users.User, mailboxID *uuid.UUID, cursor string) (DraftPage, error) {
	after, err := decodeDraftCursor(cursor)
	if err != nil {
		return DraftPage{}, err
	}

	drafts, err := s.drafts.List(ctx, user.ID, mailboxID, after, draftPageSize+1)
	if err != nil {
		return DraftPage{}, err
	}

	page := DraftPage{Items: drafts}

	if len(drafts) > draftPageSize {
		page.Items = drafts[:draftPageSize]

		last := page.Items[draftPageSize-1]
		next := encodeDraftCursor(domain.DraftCursor{UpdatedAt: last.UpdatedAt, ID: last.ID})

		page.NextCursor = &next
	}

	return page, nil
}

func encodeDraftCursor(cursor domain.DraftCursor) string {
	raw := strconv.FormatInt(cursor.UpdatedAt.UnixMicro(), 10) + "|" + cursor.ID.String()

	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

func decodeDraftCursor(value string) (*domain.DraftCursor, error) {
	if value == "" {
		return nil, nil
	}

	invalid := fmt.Errorf("%w: the page cursor is not valid", errs.ErrInvalid)

	raw, err := base64.RawURLEncoding.DecodeString(value)
	if err != nil {
		return nil, invalid
	}

	micros, id, found := strings.Cut(string(raw), "|")
	if !found {
		return nil, invalid
	}

	parsedMicros, err := strconv.ParseInt(micros, 10, 64)
	if err != nil {
		return nil, invalid
	}

	parsedID, err := uuid.Parse(id)
	if err != nil {
		return nil, invalid
	}

	return &domain.DraftCursor{UpdatedAt: time.UnixMicro(parsedMicros).UTC(), ID: parsedID}, nil
}

func (s *DraftService) Get(ctx context.Context, user users.User, draftID uuid.UUID) (domain.DraftDetail, error) {
	draft, err := s.drafts.Find(ctx, user.ID, draftID)
	if err != nil {
		return domain.DraftDetail{}, err
	}

	return s.detail(ctx, user, draft)
}

func (s *DraftService) detail(ctx context.Context, user users.User, draft domain.Draft) (domain.DraftDetail, error) {
	attachments, err := s.drafts.Attachments(ctx, user.ID, draft.ID)
	if err != nil {
		return domain.DraftDetail{}, err
	}

	return domain.DraftDetail{Draft: draft, Attachments: attachments}, nil
}

func (s *DraftService) Create(ctx context.Context, user users.User, start DraftStart) (domain.DraftDetail, error) {
	if !start.Mode.Valid() {
		return domain.DraftDetail{}, fmt.Errorf("%w: unknown draft mode", errs.ErrInvalid)
	}

	mailboxes, err := s.mailboxes.List(ctx, user.ID)
	if err != nil {
		return domain.DraftDetail{}, err
	}

	if start.Mode == domain.DraftModeNew {
		return s.createNew(ctx, user, start, mailboxes)
	}

	if start.MessageID == nil {
		return domain.DraftDetail{}, fmt.Errorf("%w: choose the message to %s", errs.ErrInvalid, strings.ReplaceAll(string(start.Mode), "_", " "))
	}

	message, err := s.messages.Find(ctx, user.ID, *start.MessageID)
	if err != nil {
		return domain.DraftDetail{}, err
	}

	plan := planPrefill(start.Mode, message.Message, ownAddresses(mailboxes))

	content := domain.DraftContent{
		MailboxID: message.MailboxID,
		To:        plan.to,
		Cc:        plan.cc,
		Subject:   plan.subject,
	}

	content.BodyHTML, content.BodyText = s.quote(ctx, user, message)

	next := domain.NewDraft{
		MailboxID:        message.MailboxID,
		ReplyToMessageID: &message.ID,
		Mode:             start.Mode,
		InReplyTo:        plan.inReplyTo,
		References:       plan.references,
		Content:          content,
	}

	if start.Mode != domain.DraftModeForward {
		threadID := message.ThreadID

		next.ThreadID = &threadID
	}

	draft, err := s.drafts.Create(ctx, user.ID, next)
	if err != nil {
		return domain.DraftDetail{}, err
	}

	if start.Mode == domain.DraftModeForward {
		if err := s.attachOriginals(ctx, user, draft.ID, message.ID); err != nil {
			return domain.DraftDetail{}, err
		}
	}

	return s.detail(ctx, user, draft)
}

func (s *DraftService) createNew(ctx context.Context, user users.User, start DraftStart, mailboxes []domain.Mailbox) (domain.DraftDetail, error) {
	mailbox, err := chooseMailbox(mailboxes, start.MailboxID)
	if err != nil {
		return domain.DraftDetail{}, err
	}

	draft, err := s.drafts.Create(ctx, user.ID, domain.NewDraft{
		MailboxID: mailbox.ID,
		Mode:      domain.DraftModeNew,
		Content:   domain.DraftContent{MailboxID: mailbox.ID},
	})
	if err != nil {
		return domain.DraftDetail{}, err
	}

	return s.detail(ctx, user, draft)
}

func chooseMailbox(mailboxes []domain.Mailbox, requested *uuid.UUID) (domain.Mailbox, error) {
	if requested != nil {
		for _, mailbox := range mailboxes {
			if mailbox.ID == *requested {
				return mailbox, nil
			}
		}

		return domain.Mailbox{}, errs.ErrNotFound
	}

	var first *domain.Mailbox

	for i, mailbox := range mailboxes {
		if mailbox.Status != domain.MailboxStatusActive {
			continue
		}

		if mailbox.IsDefault {
			return mailbox, nil
		}

		if first == nil {
			first = &mailboxes[i]
		}
	}

	if first == nil {
		return domain.Mailbox{}, fmt.Errorf("%w: connect a mailbox to write mail", errs.ErrInvalid)
	}

	return *first, nil
}

func (s *DraftService) attachOriginals(ctx context.Context, user users.User, draftID, messageID uuid.UUID) error {
	originals, err := s.messages.Attachments(ctx, user.ID, messageID)
	if err != nil {
		return err
	}

	for _, original := range originals {
		if original.IsInline {
			continue
		}

		sourceID := original.ID

		_, err := s.drafts.AddAttachment(ctx, user.ID, draftID, domain.NewDraftAttachment{
			Filename:           cleanFilename(original.Filename),
			MIMEType:           cleanMIMEType(original.MIMEType),
			SourceAttachmentID: &sourceID,
		})
		if err != nil {
			return err
		}
	}

	return nil
}

func (s *DraftService) Save(ctx context.Context, user users.User, draftID uuid.UUID, version int, content domain.DraftContent) (domain.DraftDetail, error) {
	content, err := validateContent(content)
	if err != nil {
		return domain.DraftDetail{}, err
	}

	current, err := s.drafts.Find(ctx, user.ID, draftID)
	if err != nil {
		return domain.DraftDetail{}, err
	}

	mailbox, err := s.mailboxes.Find(ctx, user.ID, content.MailboxID)
	if err != nil {
		return domain.DraftDetail{}, err
	}

	if mailbox.Status != domain.MailboxStatusActive {
		return domain.DraftDetail{}, fmt.Errorf("%w: this mailbox needs to be reconnected before you can send from it", errs.ErrInvalid)
	}

	unchanged := version == current.Version && sameContent(current, content)

	if unchanged && !current.NeedsSync {
		return s.detail(ctx, user, current)
	}

	saved := current

	if !unchanged {
		saved, err = s.drafts.Update(ctx, user.ID, draftID, version, content)
		if err != nil {
			return domain.DraftDetail{}, err
		}
	}

	saved = s.mirror(ctx, user, current, saved, mailbox)

	return s.detail(ctx, user, saved)
}

func sameContent(draft domain.Draft, content domain.DraftContent) bool {
	return draft.MailboxID == content.MailboxID &&
		draft.Subject == content.Subject &&
		draft.BodyHTML == content.BodyHTML &&
		draft.BodyText == content.BodyText &&
		slices.Equal(draft.To, content.To) &&
		slices.Equal(draft.Cc, content.Cc) &&
		slices.Equal(draft.Bcc, content.Bcc)
}

func validateContent(content domain.DraftContent) (domain.DraftContent, error) {
	var err error

	if content.To, err = cleanAddresses(content.To); err != nil {
		return domain.DraftContent{}, err
	}

	if content.Cc, err = cleanAddresses(content.Cc); err != nil {
		return domain.DraftContent{}, err
	}

	if content.Bcc, err = cleanAddresses(content.Bcc); err != nil {
		return domain.DraftContent{}, err
	}

	if len(content.To)+len(content.Cc)+len(content.Bcc) > domain.MaxRecipients {
		return domain.DraftContent{}, fmt.Errorf("%w: a message can have at most %d recipients", errs.ErrInvalid, domain.MaxRecipients)
	}

	if strings.ContainsAny(content.Subject, "\r\n") {
		return domain.DraftContent{}, fmt.Errorf("%w: the subject must be a single line", errs.ErrInvalid)
	}

	if utf8.RuneCountInString(content.Subject) > domain.MaxDraftSubjectRunes {
		return domain.DraftContent{}, fmt.Errorf("%w: the subject is too long", errs.ErrInvalid)
	}

	content.BodyHTML = sanitize.Composed(content.BodyHTML)

	if int64(len(content.BodyHTML)+len(content.BodyText)) > domain.MaxMessageSizeBytes {
		return domain.DraftContent{}, fmt.Errorf("%w: the message is too large", errs.ErrInvalid)
	}

	return content, nil
}

func cleanAddresses(addresses []domain.Address) ([]domain.Address, error) {
	cleaned := make([]domain.Address, 0, len(addresses))

	for _, address := range addresses {
		parsed, err := netmail.ParseAddress(strings.TrimSpace(address.Email))
		if err != nil || parsed.Name != "" {
			return nil, fmt.Errorf("%w: %q is not an email address", errs.ErrInvalid, address.Email)
		}

		name := strings.Join(strings.Fields(address.Name), " ")

		cleaned = append(cleaned, domain.Address{Name: name, Email: parsed.Address})
	}

	return cleaned, nil
}

func (s *DraftService) outgoing(mailbox domain.Mailbox, draft domain.Draft) mail.Outgoing {
	return mail.Outgoing{
		From:       domain.Address{Name: deref(mailbox.SenderName), Email: mailbox.Email},
		To:         draft.To,
		Cc:         draft.Cc,
		Bcc:        draft.Bcc,
		Subject:    draft.Subject,
		HTML:       draft.BodyHTML,
		Text:       draft.BodyText,
		InReplyTo:  draft.InReplyTo,
		References: draft.References,
		Date:       s.now(),
	}
}

func (s *DraftService) mirror(ctx context.Context, user users.User, previous, saved domain.Draft, mailbox domain.Mailbox) domain.Draft {
	providerID, err := s.pushDraft(ctx, user, previous, saved, mailbox)
	if err != nil {
		slog.WarnContext(ctx, "mirror draft to provider", "draft_id", saved.ID, "mailbox_id", mailbox.ID, "err", err)

		if stateErr := s.drafts.SetProviderState(ctx, user.ID, saved.ID, saved.ProviderDraftID, true); stateErr != nil {
			slog.WarnContext(ctx, "mark draft needs sync", "draft_id", saved.ID, "err", stateErr)
		}

		saved.NeedsSync = true

		return saved
	}

	if stateErr := s.drafts.SetProviderState(ctx, user.ID, saved.ID, &providerID, false); stateErr != nil {
		slog.WarnContext(ctx, "store provider draft id", "draft_id", saved.ID, "err", stateErr)
	}

	saved.ProviderDraftID = &providerID
	saved.NeedsSync = false

	return saved
}

func (s *DraftService) pushDraft(ctx context.Context, user users.User, previous, saved domain.Draft, mailbox domain.Mailbox) (string, error) {
	open, err := s.access.For(mailbox)
	if err != nil {
		return "", err
	}

	folders, err := s.folders.List(ctx, user.ID, mailbox.ID)
	if err != nil {
		return "", err
	}

	request := mail.DraftRequest{Message: s.outgoing(mailbox, saved)}

	request.Message.Folders = RemoteFolders(folders)

	if previous.ProviderDraftID != nil {
		if previous.MailboxID == mailbox.ID {
			request.Previous = &mail.DraftRef{ProviderDraftID: *previous.ProviderDraftID, Folders: request.Message.Folders}
		} else {
			s.dropForeignDraft(ctx, user, previous)
		}
	}

	return open.Provider.SaveDraft(ctx, open.Account, request)
}

func (s *DraftService) dropForeignDraft(ctx context.Context, user users.User, previous domain.Draft) {
	err := s.deleteRemote(ctx, user, previous)
	if err != nil {
		slog.WarnContext(ctx, "delete draft from previous mailbox", "draft_id", previous.ID, "err", err)
	}
}

func (s *DraftService) deleteRemote(ctx context.Context, user users.User, draft domain.Draft) error {
	if draft.ProviderDraftID == nil {
		return nil
	}

	open, err := s.access.Open(ctx, user, draft.MailboxID)
	if err != nil {
		return err
	}

	folders, err := s.folders.List(ctx, user.ID, draft.MailboxID)
	if err != nil {
		return err
	}

	err = open.Provider.DeleteDraft(ctx, open.Account, mail.DraftRef{ProviderDraftID: *draft.ProviderDraftID, Folders: RemoteFolders(folders)})
	if err != nil && !errors.Is(err, mail.ErrNotFound) {
		return err
	}

	return nil
}

func (s *DraftService) Delete(ctx context.Context, user users.User, draftID uuid.UUID) error {
	draft, err := s.drafts.Find(ctx, user.ID, draftID)
	if err != nil {
		return err
	}

	if err := s.deleteRemote(ctx, user, draft); err != nil {
		return providerError(err)
	}

	return s.drafts.Delete(ctx, user.ID, draftID)
}

func (s *DraftService) AddAttachment(ctx context.Context, user users.User, draftID uuid.UUID, attachment NewAttachment) (domain.DraftAttachment, error) {
	if len(attachment.Content) == 0 {
		return domain.DraftAttachment{}, fmt.Errorf("%w: the file is empty", errs.ErrInvalid)
	}

	if _, err := s.drafts.Find(ctx, user.ID, draftID); err != nil {
		return domain.DraftAttachment{}, err
	}

	existing, err := s.drafts.Attachments(ctx, user.ID, draftID)
	if err != nil {
		return domain.DraftAttachment{}, err
	}

	total := int64(len(attachment.Content))

	for _, other := range existing {
		total += other.SizeBytes
	}

	if total > domain.MaxMessageSizeBytes {
		return domain.DraftAttachment{}, fmt.Errorf("%w: attachments can add up to %d MB", errs.ErrInvalid, domain.MaxMessageSizeBytes>>20)
	}

	return s.drafts.AddAttachment(ctx, user.ID, draftID, domain.NewDraftAttachment{
		Filename: cleanFilename(attachment.Filename),
		MIMEType: cleanMIMEType(attachment.MIMEType),
		Content:  attachment.Content,
	})
}

func (s *DraftService) RemoveAttachment(ctx context.Context, user users.User, draftID, attachmentID uuid.UUID) error {
	return s.drafts.DeleteAttachment(ctx, user.ID, draftID, attachmentID)
}

func cleanFilename(name string) string {
	name = strings.ReplaceAll(name, `\`, "/")
	name = path.Base(name)

	name = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}

		return r
	}, name)

	name = strings.TrimSpace(name)

	if name == "" || name == "." || name == ".." || name == "/" {
		return fallbackFilename
	}

	if utf8.RuneCountInString(name) > 200 {
		runes := []rune(name)

		name = string(runes[len(runes)-200:])
	}

	return name
}

func cleanMIMEType(value string) string {
	mediaType, _, err := mime.ParseMediaType(value)
	if err != nil || !strings.Contains(mediaType, "/") {
		return fallbackMIMEType
	}

	return mediaType
}

type mailboxContactBatch struct {
	ownEmail string
	contacts []domain.Contact
}

func (s *DraftService) Contacts(ctx context.Context, user users.User, query string) ([]domain.Contact, error) {
	query = strings.TrimSpace(query)

	if utf8.RuneCountInString(query) > maxContactQuery {
		return nil, fmt.Errorf("%w: the search is too long", errs.ErrInvalid)
	}

	local, err := s.contacts.Search(ctx, user.ID, query, contactLimit)
	if err != nil {
		return nil, err
	}

	if s.mailboxes == nil || s.access == nil {
		return local, nil
	}

	mailboxes, err := s.mailboxes.List(ctx, user.ID)
	if err != nil {
		slog.WarnContext(ctx, "list mailboxes for contacts", "user_id", user.ID, "err", err)

		return local, nil
	}

	remote := s.providerContacts(ctx, mailboxes, query)

	return mergeContacts(local, remote, query, contactLimit), nil
}

func (s *DraftService) providerContacts(ctx context.Context, mailboxes []domain.Mailbox, query string) []mailboxContactBatch {
	type target struct {
		open   OpenMailbox
		finder mail.ContactFinder
	}

	var targets []target

	for _, mailbox := range mailboxes {
		if mailbox.Status != domain.MailboxStatusActive {
			continue
		}

		open, err := s.access.For(mailbox)
		if err != nil {
			slog.WarnContext(ctx, "open mailbox for contacts", "mailbox_id", mailbox.ID, "err", err)

			continue
		}

		finder, ok := open.Provider.(mail.ContactFinder)
		if !ok {
			continue
		}

		targets = append(targets, target{open: open, finder: finder})
	}

	if len(targets) == 0 {
		return nil
	}

	lookupCtx, cancel := context.WithTimeout(ctx, contactLookupTimeout)
	defer cancel()

	batches := make([]mailboxContactBatch, len(targets))

	var wg sync.WaitGroup

	for i, item := range targets {
		wg.Add(1)

		go func(idx int, tgt target) {
			defer wg.Done()

			contacts, err := tgt.finder.Contacts(lookupCtx, tgt.open.Account, query, contactLimit)
			if err != nil {
				slog.WarnContext(lookupCtx, "lookup provider contacts", "mailbox_id", tgt.open.Mailbox.ID, "err", err)

				return
			}

			batches[idx] = mailboxContactBatch{
				ownEmail: tgt.open.Mailbox.Email,
				contacts: contacts,
			}
		}(i, item)
	}

	wg.Wait()

	return batches
}

func mergeContacts(local []domain.Contact, batches []mailboxContactBatch, query string, limit int) []domain.Contact {
	merged := make([]domain.Contact, 0, limit)
	indexByEmail := make(map[string]int, limit)

	add := func(contact domain.Contact) {
		email := strings.TrimSpace(contact.Email)
		name := strings.TrimSpace(contact.Name)
		key := strings.ToLower(email)

		if key == "" {
			return
		}

		if idx, exists := indexByEmail[key]; exists {
			if merged[idx].Name == "" && name != "" {
				merged[idx].Name = name
			}

			return
		}

		if len(merged) >= limit {
			return
		}

		indexByEmail[key] = len(merged)
		merged = append(merged, domain.Contact{Name: name, Email: email})
	}

	for _, contact := range local {
		add(contact)
	}

	for _, batch := range batches {
		for _, contact := range batch.contacts {
			if query == "" && strings.EqualFold(strings.TrimSpace(contact.Email), strings.TrimSpace(batch.ownEmail)) {
				continue
			}

			add(contact)
		}
	}

	return merged
}

func sendKind(mode domain.DraftMode) metrics.SendKind {
	switch mode {
	case domain.DraftModeReply:
		return metrics.SendKindReply
	case domain.DraftModeReplyAll:
		return metrics.SendKindReplyAll
	case domain.DraftModeForward:
		return metrics.SendKindForward
	case domain.DraftModeNew:
		return metrics.SendKindNew
	}

	return metrics.SendKindNew
}

func providerError(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, mail.ErrReauthRequired):
		return fmt.Errorf("%w: %w", errs.ErrReauthRequired, err)
	case errors.Is(err, mail.ErrUnavailable):
		return fmt.Errorf("%w: %w", errs.ErrUnavailable, err)
	}

	return err
}

func (s *DraftService) Send(ctx context.Context, user users.User, draftID uuid.UUID) (SendResult, error) {
	draft, err := s.drafts.Find(ctx, user.ID, draftID)
	if err != nil {
		return SendResult{}, err
	}

	if _, err := validateContent(domain.DraftContent{To: draft.To, Cc: draft.Cc, Bcc: draft.Bcc, Subject: draft.Subject}); err != nil {
		return SendResult{}, err
	}

	if len(draft.To)+len(draft.Cc)+len(draft.Bcc) == 0 {
		return SendResult{}, fmt.Errorf("%w: add at least one recipient", errs.ErrInvalid)
	}

	mailbox, err := s.mailboxes.Find(ctx, user.ID, draft.MailboxID)
	if err != nil {
		return SendResult{}, err
	}

	if mailbox.Status != domain.MailboxStatusActive {
		return SendResult{}, fmt.Errorf("%w: this mailbox needs to be reconnected before you can send from it", errs.ErrInvalid)
	}

	decision, err := s.limiter.Allow(ctx, sendLimit, user.ID.String())
	if err != nil {
		return SendResult{}, err
	}

	if !decision.Allowed {
		return SendResult{}, &errs.ThrottledError{RetryAfter: decision.RetryAfter}
	}

	result, err := s.deliver(ctx, user, draft, mailbox)
	if err != nil {
		s.recorder.MessageSent(sendKind(draft.Mode), metrics.SendOutcomeError)

		if releaseErr := s.limiter.Release(ctx, sendLimit, user.ID.String()); releaseErr != nil {
			slog.WarnContext(ctx, "release send limit", "err", releaseErr)
		}

		return SendResult{}, err
	}

	s.recorder.MessageSent(sendKind(draft.Mode), metrics.SendOutcomeSuccess)

	s.cleanUp(ctx, user, draft)
	s.syncAfter(ctx, user, mailbox.ID)

	return result, nil
}

func (s *DraftService) deliver(ctx context.Context, user users.User, draft domain.Draft, mailbox domain.Mailbox) (SendResult, error) {
	open, err := s.access.For(mailbox)
	if err != nil {
		return SendResult{}, providerError(err)
	}

	message := s.outgoing(mailbox, draft)
	message.HTML = sanitize.Composed(draft.BodyHTML)

	if message.ThreadKey, err = s.threadKey(ctx, user, draft); err != nil {
		return SendResult{}, err
	}

	if message.Attachments, err = s.loadAttachments(ctx, user, draft, open); err != nil {
		return SendResult{}, err
	}

	folders, err := s.folders.List(ctx, user.ID, mailbox.ID)
	if err != nil {
		return SendResult{}, err
	}

	message.Folders = RemoteFolders(folders)

	if _, err := open.Provider.Send(ctx, open.Account, message); err != nil {
		return SendResult{}, providerError(err)
	}

	return SendResult{MailboxID: mailbox.ID, ThreadID: draft.ThreadID}, nil
}

func (s *DraftService) threadKey(ctx context.Context, user users.User, draft domain.Draft) (*string, error) {
	if draft.ThreadID == nil {
		return nil, nil
	}

	thread, err := s.threads.Find(ctx, user.ID, *draft.ThreadID)
	if errors.Is(err, errs.ErrNotFound) {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	key := thread.Key

	return &key, nil
}

func (s *DraftService) loadAttachments(ctx context.Context, user users.User, draft domain.Draft, open OpenMailbox) ([]mail.OutgoingAttachment, error) {
	attachments, err := s.drafts.Attachments(ctx, user.ID, draft.ID)
	if err != nil {
		return nil, err
	}

	var (
		loaded []mail.OutgoingAttachment
		total  int64
	)

	for _, attachment := range attachments {
		content, err := s.attachmentContent(ctx, user, draft, open, attachment)
		if err != nil {
			return nil, err
		}

		total += int64(len(content))

		if total > domain.MaxMessageSizeBytes {
			return nil, fmt.Errorf("%w: attachments can add up to %d MB", errs.ErrInvalid, domain.MaxMessageSizeBytes>>20)
		}

		loaded = append(loaded, mail.OutgoingAttachment{Filename: attachment.Filename, MIMEType: attachment.MIMEType, Content: content})
	}

	return loaded, nil
}

func (s *DraftService) attachmentContent(ctx context.Context, user users.User, draft domain.Draft, open OpenMailbox, attachment domain.DraftAttachment) ([]byte, error) {
	if attachment.SourceAttachmentID == nil {
		return s.drafts.AttachmentContent(ctx, user.ID, draft.ID, attachment.ID)
	}

	unavailable := fmt.Errorf("%w: the original attachment %q is no longer available", errs.ErrInvalid, attachment.Filename)

	if draft.ReplyToMessageID == nil {
		return nil, unavailable
	}

	original, err := s.messages.Find(ctx, user.ID, *draft.ReplyToMessageID)
	if errors.Is(err, errs.ErrNotFound) {
		return nil, unavailable
	}

	if err != nil {
		return nil, err
	}

	source, err := s.messages.FindAttachment(ctx, user.ID, original.ID, *attachment.SourceAttachmentID)
	if errors.Is(err, errs.ErrNotFound) {
		return nil, unavailable
	}

	if err != nil {
		return nil, err
	}

	content, err := open.Provider.Attachment(ctx, open.Account, MessageRef(original), source.ExternalID)
	if err != nil {
		return nil, providerError(err)
	}

	return content, nil
}

func (s *DraftService) cleanUp(ctx context.Context, user users.User, draft domain.Draft) {
	if err := s.deleteRemote(ctx, user, draft); err != nil {
		slog.WarnContext(ctx, "delete sent draft from provider", "draft_id", draft.ID, "err", err)
	}

	if err := s.drafts.Delete(ctx, user.ID, draft.ID); err != nil {
		slog.WarnContext(ctx, "delete sent draft", "draft_id", draft.ID, "err", err)
	}
}

func (s *DraftService) syncAfter(ctx context.Context, user users.User, mailboxID uuid.UUID) {
	if s.syncer == nil {
		return
	}

	detached := context.WithoutCancel(ctx)

	s.background(func() {
		syncCtx, cancel := context.WithTimeout(detached, syncAfterTimeout)
		defer cancel()

		if err := s.syncer.SyncMailbox(syncCtx, user, mailboxID); err != nil {
			slog.WarnContext(syncCtx, "sync after send", "mailbox_id", mailboxID, "err", err)
		}
	})
}
