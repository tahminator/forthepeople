package service

import (
	"context"
	"fmt"
	"uuid"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/mail"
	"github.com/tahminator/forthepeople/apps/eml/internal/repository"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/secret"
	"github.com/tahminator/forthepeople/internal/users"
)

type MailProviders struct {
	Google mail.MailProvider
	IMAP   mail.MailProvider
}

type OpenMailbox struct {
	Mailbox  domain.Mailbox
	Account  mail.Account
	Provider mail.MailProvider
}

type MailAccess struct {
	mailboxes repository.MailboxRepository
	sealer    Sealer
	providers MailProviders
}

func NewMailAccess(mailboxes repository.MailboxRepository, sealer Sealer, providers MailProviders) *MailAccess {
	return &MailAccess{mailboxes: mailboxes, sealer: sealer, providers: providers}
}

func (a *MailAccess) Open(ctx context.Context, user users.User, mailboxID uuid.UUID) (OpenMailbox, error) {
	mailbox, err := a.mailboxes.Find(ctx, user.ID, mailboxID)
	if err != nil {
		return OpenMailbox{}, err
	}

	return a.For(mailbox)
}

func (a *MailAccess) For(mailbox domain.Mailbox) (OpenMailbox, error) {
	account := mail.Account{Email: mailbox.Email}

	switch mailbox.Kind {
	case domain.MailboxKindGoogle:
		if mailbox.RefreshTokenCiphertext == nil {
			return OpenMailbox{}, fmt.Errorf("%w: mailbox has no refresh token", errs.ErrReauthRequired)
		}

		token, err := a.sealer.DecryptBound(*mailbox.RefreshTokenCiphertext, secretContext(mailbox.UserID, mailbox.ID, columnRefreshToken))
		if err != nil {
			return OpenMailbox{}, fmt.Errorf("decrypt refresh token: %w", err)
		}

		account.RefreshToken = secret.New(token)

		return OpenMailbox{Mailbox: mailbox, Account: account, Provider: a.providers.Google}, nil
	case domain.MailboxKindIMAP:
		if mailbox.PasswordCiphertext == nil {
			return OpenMailbox{}, fmt.Errorf("%w: mailbox has no password", errs.ErrReauthRequired)
		}

		password, err := a.sealer.DecryptBound(*mailbox.PasswordCiphertext, secretContext(mailbox.UserID, mailbox.ID, columnPassword))
		if err != nil {
			return OpenMailbox{}, fmt.Errorf("decrypt password: %w", err)
		}

		account.Username = deref(mailbox.Username)
		account.Password = secret.New(password)
		account.IMAP = serverSettings(mailbox.IMAPHost, mailbox.IMAPPort, mailbox.IMAPSecurity)
		account.SMTP = serverSettings(mailbox.SMTPHost, mailbox.SMTPPort, mailbox.SMTPSecurity)

		return OpenMailbox{Mailbox: mailbox, Account: account, Provider: a.providers.IMAP}, nil
	}

	return OpenMailbox{}, fmt.Errorf("%w: mailbox kind %q", errs.ErrUnsupported, mailbox.Kind)
}

func RemoteFolders(folders []domain.Folder) []mail.RemoteFolder {
	remote := make([]mail.RemoteFolder, 0, len(folders))

	for _, folder := range folders {
		remote = append(remote, mail.RemoteFolder{ExternalID: folder.ExternalID, Name: folder.Name, Role: folder.Role})
	}

	return remote
}

func MessageRef(message domain.MessageWithLocations) mail.MessageRef {
	folders := make([]mail.FolderMembership, 0, len(message.Locations))

	for _, location := range message.Locations {
		folders = append(folders, mail.FolderMembership{FolderExternalID: location.FolderExternalID, UID: location.UID})
	}

	return mail.MessageRef{ExternalID: message.ExternalID, ThreadKey: message.ThreadKey, Folders: folders}
}
