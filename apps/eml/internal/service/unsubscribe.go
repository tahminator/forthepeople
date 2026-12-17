package service

import (
	"context"
	"fmt"
	"html"
	"log/slog"
	"strings"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/mail"
	"github.com/tahminator/forthepeople/apps/eml/internal/metrics"
	"github.com/tahminator/forthepeople/apps/eml/internal/repository"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/ratelimit"
	"github.com/tahminator/forthepeople/internal/users"
)

type OneClickPoster interface {
	Post(ctx context.Context, rawURL string) error
}

type UnsubscribeDependencies struct {
	Access    MailOpener
	Messages  repository.MessageRepository
	Folders   repository.FolderRepository
	Mailboxes repository.MailboxRepository
	Poster    OneClickPoster
	Limiter   *ratelimit.Limiter
	Recorder  metrics.Recorder
	Now       func() time.Time
}

type UnsubscribeService struct {
	access    MailOpener
	messages  repository.MessageRepository
	folders   repository.FolderRepository
	mailboxes repository.MailboxRepository
	poster    OneClickPoster
	limiter   *ratelimit.Limiter
	recorder  metrics.Recorder
	now       func() time.Time
}

func NewUnsubscribeService(deps UnsubscribeDependencies) *UnsubscribeService {
	now := deps.Now

	if now == nil {
		now = time.Now
	}

	return &UnsubscribeService{
		access:    deps.Access,
		messages:  deps.Messages,
		folders:   deps.Folders,
		mailboxes: deps.Mailboxes,
		poster:    deps.Poster,
		limiter:   deps.Limiter,
		recorder:  deps.Recorder,
		now:       now,
	}
}

func (s *UnsubscribeService) Unsubscribe(ctx context.Context, user users.User, messageID uuid.UUID) (domain.UnsubscribeResult, error) {
	message, err := s.messages.Find(ctx, user.ID, messageID)
	if err != nil {
		return domain.UnsubscribeResult{}, err
	}

	open, err := s.access.Open(ctx, user, message.MailboxID)
	if err != nil {
		return domain.UnsubscribeResult{}, err
	}

	remote, err := open.Provider.Body(ctx, open.Account, MessageRef(message))

	recordProviderCall(s.recorder, open, metrics.ProviderOperationBody, err)

	if err != nil {
		return domain.UnsubscribeResult{}, providerFailure(ctx, s.mailboxes, open, err)
	}

	if remote.Unsubscribe == nil {
		return domain.UnsubscribeResult{}, fmt.Errorf("%w: this message has no unsubscribe option", errs.ErrInvalid)
	}

	list := *remote.Unsubscribe

	var oneClickErr error

	if list.OneClickURL != nil {
		oneClickErr = s.poster.Post(ctx, *list.OneClickURL)
		if oneClickErr == nil {
			s.recorder.Unsubscribed(metrics.UnsubscribeOneClick, metrics.SendOutcomeSuccess)

			return domain.UnsubscribeResult{Method: domain.UnsubscribeOneClick, Completed: true}, nil
		}

		s.recorder.Unsubscribed(metrics.UnsubscribeOneClick, metrics.SendOutcomeError)
		slog.WarnContext(ctx, "one-click unsubscribe failed", "message_id", message.ID, "err", oneClickErr)
	}

	if list.Mail != nil {
		return s.sendRequest(ctx, user, open, *list.Mail)
	}

	if list.URL != nil {
		s.recorder.Unsubscribed(metrics.UnsubscribeLink, metrics.SendOutcomeSuccess)

		return domain.UnsubscribeResult{Method: domain.UnsubscribeLink, URL: list.URL}, nil
	}

	return domain.UnsubscribeResult{}, oneClickErr
}

func (s *UnsubscribeService) sendRequest(ctx context.Context, user users.User, open OpenMailbox, request domain.UnsubscribeMail) (domain.UnsubscribeResult, error) {
	if open.Mailbox.Status != domain.MailboxStatusActive {
		return domain.UnsubscribeResult{}, fmt.Errorf("%w: reconnect this mailbox to unsubscribe by email", errs.ErrReauthRequired)
	}

	decision, err := s.limiter.Allow(ctx, sendLimit, user.ID.String())
	if err != nil {
		return domain.UnsubscribeResult{}, err
	}

	if !decision.Allowed {
		return domain.UnsubscribeResult{}, &errs.ThrottledError{RetryAfter: decision.RetryAfter}
	}

	err = s.deliver(ctx, user, open, request)
	if err != nil {
		s.recorder.Unsubscribed(metrics.UnsubscribeEmail, metrics.SendOutcomeError)

		if releaseErr := s.limiter.Release(ctx, sendLimit, user.ID.String()); releaseErr != nil {
			slog.WarnContext(ctx, "release send limit", "err", releaseErr)
		}

		return domain.UnsubscribeResult{}, err
	}

	s.recorder.Unsubscribed(metrics.UnsubscribeEmail, metrics.SendOutcomeSuccess)

	address := request.Address

	return domain.UnsubscribeResult{Method: domain.UnsubscribeEmail, Completed: true, Email: &address}, nil
}

func (s *UnsubscribeService) deliver(ctx context.Context, user users.User, open OpenMailbox, request domain.UnsubscribeMail) error {
	folders, err := s.folders.List(ctx, user.ID, open.Mailbox.ID)
	if err != nil {
		return err
	}

	message := mail.Outgoing{
		From:    domain.Address{Name: deref(open.Mailbox.SenderName), Email: open.Mailbox.Email},
		To:      []domain.Address{{Email: request.Address}},
		Subject: request.Subject,
		Text:    request.Body,
		HTML:    "<p>" + strings.ReplaceAll(html.EscapeString(request.Body), "\n", "<br>") + "</p>",
		Folders: RemoteFolders(folders),
		Date:    s.now(),
	}

	if _, err := open.Provider.Send(ctx, open.Account, message); err != nil {
		return providerError(err)
	}

	return nil
}
