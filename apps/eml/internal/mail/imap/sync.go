package imap

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"net/textproto"
	"slices"
	"strconv"
	"strings"

	imapv2 "github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/mail"
	"github.com/tahminator/forthepeople/apps/eml/internal/snippet"
)

const sinkBatch = 100

var syncedRoles = []domain.FolderRole{
	domain.FolderRoleInbox,
	domain.FolderRoleSent,
	domain.FolderRoleArchive,
	domain.FolderRoleTrash,
	domain.FolderRoleSpam,
}

var headerSection = &imapv2.FetchItemBodySection{
	Specifier:    imapv2.PartSpecifierHeader,
	HeaderFields: []string{"References", "In-Reply-To", "Message-ID"},
	Peek:         true,
}

type messageState struct {
	folders []mail.FolderMembership
	read    bool
	starred bool
}

type syncAccumulator struct {
	seenNew map[string]struct{}
	states  map[string]*messageState
	changes map[string]*mail.FlagChange
}

func newSyncAccumulator() *syncAccumulator {
	return &syncAccumulator{
		seenNew: map[string]struct{}{},
		states:  map[string]*messageState{},
		changes: map[string]*mail.FlagChange{},
	}
}

func mergeMemberships(existing, added []mail.FolderMembership) []mail.FolderMembership {
	result := slices.Clone(existing)

	for _, member := range added {
		seen := false

		for i := range result {
			if result[i].FolderExternalID == member.FolderExternalID {
				result[i] = member
				seen = true

				break
			}
		}

		if !seen {
			result = append(result, member)
		}
	}

	return result
}

func (a *syncAccumulator) recordMessage(message *mail.RemoteMessage) {
	a.seenNew[message.ExternalID] = struct{}{}

	state, ok := a.states[message.ExternalID]
	if !ok {
		state = &messageState{
			folders: slices.Clone(message.Folders),
			read:    message.IsRead,
			starred: message.IsStarred,
		}
		a.states[message.ExternalID] = state

		return
	}

	state.folders = mergeMemberships(state.folders, message.Folders)
	state.read = state.read || message.IsRead
	state.starred = state.starred || message.IsStarred

	message.Folders = slices.Clone(state.folders)
	message.IsRead = state.read
	message.IsStarred = state.starred
}

func (a *syncAccumulator) recordChange(change mail.FlagChange) mail.FlagChange {
	state, ok := a.states[change.ExternalID]
	if !ok {
		state = &messageState{folders: slices.Clone(change.Folders)}
		a.states[change.ExternalID] = state
	} else {
		state.folders = mergeMemberships(state.folders, change.Folders)
		change.Folders = slices.Clone(state.folders)
	}

	prior, hadPrior := a.changes[change.ExternalID]
	if !hadPrior {
		copyChange := change
		a.changes[change.ExternalID] = &copyChange

		return change
	}

	if prior.IsRead != nil && change.IsRead != nil {
		read := *prior.IsRead || *change.IsRead
		change.IsRead = &read
		prior.IsRead = &read
	}

	if prior.IsStarred != nil && change.IsStarred != nil {
		starred := *prior.IsStarred || *change.IsStarred
		change.IsStarred = &starred
		prior.IsStarred = &starred
	}

	prior.Folders = slices.Clone(change.Folders)

	return change
}

func syncFoldersInOrder(listed []listedFolder) []listedFolder {
	var ordered []listedFolder

	for _, role := range syncedRoles {
		for _, folder := range listed {
			if !folder.virtual && folder.role == role {
				ordered = append(ordered, folder)
			}
		}
	}

	return ordered
}

func (p *Provider) Sync(ctx context.Context, account mail.Account, request mail.SyncRequest, sink mail.SyncSink) (mail.SyncCursor, error) {
	s, err := p.connect(ctx, account)
	if err != nil {
		return mail.SyncCursor{}, err
	}

	defer s.close()

	listed, err := s.folders()
	if err != nil {
		return mail.SyncCursor{}, err
	}

	if err := sink.Folders(ctx, remoteFolders(listed)); err != nil {
		return mail.SyncCursor{}, err
	}

	previous := map[string]mail.FolderCursor{}

	for _, cursor := range request.Cursor.Folders {
		previous[cursor.ExternalID] = cursor
	}

	acc := newSyncAccumulator()
	cursor := mail.SyncCursor{}

	for _, folder := range syncFoldersInOrder(listed) {
		var prior *mail.FolderCursor

		if value, ok := previous[folder.name]; ok {
			prior = &value
		}

		folderCursor, err := s.syncFolder(ctx, folder, request, prior, acc, sink)
		if err != nil {
			return mail.SyncCursor{}, err
		}

		cursor.Folders = append(cursor.Folders, folderCursor)
	}

	return cursor, nil
}

func (s *session) syncFolder(
	ctx context.Context,
	folder listedFolder,
	request mail.SyncRequest,
	prior *mail.FolderCursor,
	acc *syncAccumulator,
	sink mail.SyncSink,
) (mail.FolderCursor, error) {
	selected, err := s.selectFolder(folder.name, true)
	if err != nil {
		return mail.FolderCursor{}, err
	}

	validity := strconv.FormatUint(uint64(selected.UIDValidity), 10)
	lastUID, incremental := incrementalStart(prior, validity)

	if request.Full {
		incremental = false
	}

	var newest imapv2.UID

	if incremental {
		newest, err = s.syncIncremental(ctx, folder.name, selected, validity, lastUID, prior, request, acc, sink)
	} else {
		newest, err = s.syncWindow(ctx, folder.name, validity, request, acc, sink)
	}

	if err != nil {
		return mail.FolderCursor{}, err
	}

	if selected.UIDNext > 0 && selected.UIDNext-1 > newest {
		newest = selected.UIDNext - 1
	}

	if incremental && lastUID > newest {
		newest = lastUID
	}

	last := strconv.FormatUint(uint64(newest), 10)
	result := mail.FolderCursor{ExternalID: folder.name, UIDValidity: &validity, LastUID: &last}

	if selected.HighestModSeq > 0 {
		modSeq := strconv.FormatUint(selected.HighestModSeq, 10)
		result.HighestModSeq = &modSeq
	}

	return result, nil
}

func incrementalStart(prior *mail.FolderCursor, validity string) (imapv2.UID, bool) {
	if prior == nil || prior.UIDValidity == nil || prior.LastUID == nil || *prior.UIDValidity != validity {
		return 0, false
	}

	last, err := strconv.ParseUint(*prior.LastUID, 10, 32)
	if err != nil {
		return 0, false
	}

	return imapv2.UID(last), true
}

func (s *session) windowUIDs(request mail.SyncRequest) ([]imapv2.UID, error) {
	criteria := &imapv2.SearchCriteria{}

	if !request.Since.IsZero() {
		criteria.Since = request.Since
	}

	data, err := s.client.UIDSearch(criteria, nil).Wait()
	if err != nil {
		return nil, s.fail("search", err)
	}

	uids := data.AllUIDs()
	slices.Sort(uids)

	if request.Max > 0 && len(uids) > request.Max {
		uids = uids[len(uids)-request.Max:]
	}

	return uids, nil
}

func (s *session) syncWindow(
	ctx context.Context,
	name, validity string,
	request mail.SyncRequest,
	acc *syncAccumulator,
	sink mail.SyncSink,
) (imapv2.UID, error) {
	uids, err := s.windowUIDs(request)
	if err != nil || len(uids) == 0 {
		return 0, err
	}

	for chunk := range slices.Chunk(uids, sinkBatch) {
		if err := s.fetchNew(ctx, name, validity, imapv2.UIDSetNum(chunk...), 0, acc, sink); err != nil {
			return 0, err
		}
	}

	return uids[len(uids)-1], nil
}

func (s *session) syncIncremental(
	ctx context.Context,
	name string,
	selected *imapv2.SelectData,
	validity string,
	last imapv2.UID,
	prior *mail.FolderCursor,
	request mail.SyncRequest,
	acc *syncAccumulator,
	sink mail.SyncSink,
) (imapv2.UID, error) {
	var newest imapv2.UID

	if (selected.UIDNext == 0 && selected.NumMessages > 0) || selected.UIDNext > last+1 {
		var set imapv2.UIDSet

		set.AddRange(last+1, 0)

		if err := s.fetchNew(ctx, name, validity, set, last, acc, sink); err != nil {
			return 0, err
		}

		if selected.UIDNext > 0 {
			newest = selected.UIDNext - 1
		}
	}

	if last == 0 {
		return newest, nil
	}

	return newest, s.syncFlags(ctx, name, selected, validity, last, prior, request, acc, sink)
}

func (s *session) syncFlags(
	ctx context.Context,
	name string,
	selected *imapv2.SelectData,
	validity string,
	last imapv2.UID,
	prior *mail.FolderCursor,
	request mail.SyncRequest,
	acc *syncAccumulator,
	sink mail.SyncSink,
) error {
	options := &imapv2.FetchOptions{UID: true, Flags: true, Envelope: true, BodySection: []*imapv2.FetchItemBodySection{headerSection}}

	var set imapv2.UIDSet

	if modSeq, ok := changedSince(s.client, selected, prior); ok {
		options.ChangedSince = modSeq
		set.AddRange(1, last)
	} else {
		uids, err := s.windowUIDs(request)
		if err != nil {
			return err
		}

		uids = slices.DeleteFunc(uids, func(uid imapv2.UID) bool { return uid > last })

		if len(uids) == 0 {
			return nil
		}

		set = imapv2.UIDSetNum(uids...)
	}

	buffers, err := s.client.Fetch(set, options).Collect()
	if err != nil {
		return s.fail("fetch flags", err)
	}

	changes := make([]mail.FlagChange, 0, min(len(buffers), sinkBatch))

	for _, buffer := range buffers {
		if buffer.UID == 0 || buffer.UID > last {
			continue
		}

		header := parseHeaderFields(buffer.FindBodySection(headerSection))
		external := externalID(header.messageID(buffer.Envelope), name, validity, buffer.UID)

		if _, isNew := acc.seenNew[external]; isNew {
			continue
		}

		read, starred := flagState(buffer.Flags)
		change := acc.recordChange(mail.FlagChange{
			ExternalID: external,
			IsRead:     &read,
			IsStarred:  &starred,
			Folders:    []mail.FolderMembership{membership(name, buffer.UID)},
		})
		changes = append(changes, change)

		if len(changes) == sinkBatch {
			if err := sink.Flags(ctx, changes); err != nil {
				return err
			}

			changes = changes[:0]
		}
	}

	if len(changes) > 0 {
		return sink.Flags(ctx, changes)
	}

	return nil
}

func changedSince(client *imapclient.Client, selected *imapv2.SelectData, prior *mail.FolderCursor) (uint64, bool) {
	if prior == nil || prior.HighestModSeq == nil || selected.HighestModSeq == 0 || !client.Caps().Has(imapv2.CapCondStore) {
		return 0, false
	}

	modSeq, err := strconv.ParseUint(*prior.HighestModSeq, 10, 64)
	if err != nil {
		return 0, false
	}

	return modSeq, true
}

type snippetTarget struct {
	index    int
	uid      imapv2.UID
	attempts []snippetAttempt
}

type snippetAttempt struct {
	part *textPart
	size uint32
}

type snippetKey struct {
	path string
	size uint32
}

func snippetAttempts(texts []*textPart) []snippetAttempt {
	attempts := make([]snippetAttempt, 0, len(texts)+1)

	for _, text := range texts {
		attempts = append(attempts, snippetAttempt{part: text, size: snippetBytes})

		if strings.EqualFold(text.structure.Subtype, "html") && text.structure.Size > snippetBytes {
			attempts = append(attempts, snippetAttempt{part: text, size: htmlSnippetBytes})
		}
	}

	return attempts
}

func (s *session) fetchNew(
	ctx context.Context,
	name, validity string,
	set imapv2.UIDSet,
	after imapv2.UID,
	acc *syncAccumulator,
	sink mail.SyncSink,
) error {
	options := &imapv2.FetchOptions{
		UID:           true,
		Flags:         true,
		Envelope:      true,
		InternalDate:  true,
		RFC822Size:    true,
		BodyStructure: &imapv2.FetchItemBodyStructure{},
		BodySection:   []*imapv2.FetchItemBodySection{headerSection},
	}

	buffers, err := s.client.Fetch(set, options).Collect()
	if err != nil {
		return s.fail("fetch", err)
	}

	valid := make([]*imapclient.FetchMessageBuffer, 0, len(buffers))

	for _, buffer := range buffers {
		if buffer.UID == 0 || buffer.UID <= after || buffer.Envelope == nil {
			continue
		}

		valid = append(valid, buffer)
	}

	for chunk := range slices.Chunk(valid, sinkBatch) {
		if err := s.sinkChunk(ctx, name, validity, chunk, acc, sink); err != nil {
			return err
		}
	}

	return nil
}

func (s *session) sinkChunk(
	ctx context.Context,
	name, validity string,
	buffers []*imapclient.FetchMessageBuffer,
	acc *syncAccumulator,
	sink mail.SyncSink,
) error {
	batch := make([]mail.RemoteMessage, 0, len(buffers))
	var targets []snippetTarget

	for _, buffer := range buffers {
		header := parseHeaderFields(buffer.FindBodySection(headerSection))
		read, starred := flagState(buffer.Flags)
		attachments, texts := structureParts(buffer.BodyStructure)
		messageID := header.messageID(buffer.Envelope)

		message := mail.RemoteMessage{
			ExternalID:  externalID(messageID, name, validity, buffer.UID),
			References:  header.references,
			To:          envelopeAddresses(buffer.Envelope.To),
			Cc:          envelopeAddresses(buffer.Envelope.Cc),
			ReplyTo:     envelopeAddresses(buffer.Envelope.ReplyTo),
			Subject:     buffer.Envelope.Subject,
			ReceivedAt:  buffer.InternalDate,
			IsRead:      read,
			IsStarred:   starred,
			SizeBytes:   buffer.RFC822Size,
			Folders:     []mail.FolderMembership{membership(name, buffer.UID)},
			Attachments: attachments,
		}

		if messageID != "" {
			message.MessageIDHeader = &messageID
		}

		if inReplyTo := header.inReplyTo(buffer.Envelope); inReplyTo != "" {
			message.InReplyTo = &inReplyTo
		}

		if from := envelopeAddresses(buffer.Envelope.From); len(from) > 0 {
			message.From = from[0]
		}

		if !buffer.Envelope.Date.IsZero() {
			sent := buffer.Envelope.Date
			message.SentAt = &sent
		}

		if message.ReceivedAt.IsZero() && message.SentAt != nil {
			message.ReceivedAt = *message.SentAt
		}

		if len(texts) > 0 {
			targets = append(targets, snippetTarget{index: len(batch), uid: buffer.UID, attempts: snippetAttempts(texts)})
		}

		batch = append(batch, message)
	}

	s.fillSnippets(batch, targets)

	for i := range batch {
		acc.recordMessage(&batch[i])
	}

	return sink.Messages(ctx, batch)
}

func (s *session) fillSnippets(messages []mail.RemoteMessage, targets []snippetTarget) {
	for len(targets) > 0 {
		targets = s.fetchSnippets(messages, targets)
	}
}

func (s *session) fetchSnippets(messages []mail.RemoteMessage, targets []snippetTarget) (retry []snippetTarget) {
	var keys []snippetKey

	groups := map[snippetKey][]snippetTarget{}

	for _, target := range targets {
		attempt := target.attempts[0]
		key := snippetKey{path: partPath(attempt.part.path), size: attempt.size}

		if _, exists := groups[key]; !exists {
			keys = append(keys, key)
		}

		groups[key] = append(groups[key], target)
	}

	for _, key := range keys {
		group := groups[key]
		uids := make([]imapv2.UID, 0, len(group))
		byUID := make(map[imapv2.UID]snippetTarget, len(group))

		for _, target := range group {
			uids = append(uids, target.uid)
			byUID[target.uid] = target
		}

		section := &imapv2.FetchItemBodySection{
			Part:    group[0].attempts[0].part.path,
			Peek:    true,
			Partial: &imapv2.SectionPartial{Offset: 0, Size: int64(key.size)},
		}

		buffers, err := s.client.Fetch(
			imapv2.UIDSetNum(uids...),
			&imapv2.FetchOptions{UID: true, BodySection: []*imapv2.FetchItemBodySection{section}},
		).Collect()
		if err != nil {
			continue
		}

		for _, buffer := range buffers {
			target, ok := byUID[buffer.UID]
			if !ok {
				continue
			}

			raw := buffer.FindBodySection(section)
			if len(raw) == 0 && len(buffer.BodySection) > 0 {
				raw = buffer.BodySection[0].Bytes
			}

			preview, readable := snippet.Clean(decodeSnippet(raw, target.attempts[0].part.structure))

			if readable || messages[target.index].Snippet == "" {
				messages[target.index].Snippet = preview
			}

			if !readable && len(target.attempts) > 1 {
				target.attempts = target.attempts[1:]
				retry = append(retry, target)
			}
		}
	}

	return retry
}

func membership(folder string, uid imapv2.UID) mail.FolderMembership {
	value := strconv.FormatUint(uint64(uid), 10)

	return mail.FolderMembership{FolderExternalID: folder, UID: &value}
}

func externalID(messageID, folder, validity string, uid imapv2.UID) string {
	if messageID != "" {
		return messageID
	}

	return fmt.Sprintf("uid:%s:%s:%d", folder, validity, uid)
}

type headerFields struct {
	id         string
	replyTo    string
	references []string
}

func (h headerFields) messageID(envelope *imapv2.Envelope) string {
	if h.id != "" {
		return h.id
	}

	if envelope == nil {
		return ""
	}

	return trimAngle(envelope.MessageID)
}

func (h headerFields) inReplyTo(envelope *imapv2.Envelope) string {
	if h.replyTo != "" {
		return h.replyTo
	}

	if envelope == nil || len(envelope.InReplyTo) == 0 {
		return ""
	}

	return trimAngle(envelope.InReplyTo[0])
}

func parseHeaderFields(raw []byte) headerFields {
	header, _ := textproto.NewReader(bufio.NewReader(bytes.NewReader(raw))).ReadMIMEHeader()

	fields := headerFields{id: trimAngle(header.Get("Message-Id"))}

	if replyTo := strings.Fields(header.Get("In-Reply-To")); len(replyTo) > 0 {
		fields.replyTo = trimAngle(replyTo[0])
	}

	for _, reference := range strings.Fields(header.Get("References")) {
		if trimmed := trimAngle(reference); trimmed != "" {
			fields.references = append(fields.references, trimmed)
		}
	}

	return fields
}
