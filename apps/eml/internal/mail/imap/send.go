package imap

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"slices"
	"strings"

	imapv2 "github.com/emersion/go-imap/v2"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/mail"
	"github.com/tahminator/forthepeople/apps/eml/internal/mail/mime"
	"github.com/tahminator/forthepeople/internal/errs"
)

var autoSaveHosts = []string{"imap.gmail.com", "outlook.office365.com", "imap-mail.outlook.com"}

func (p *Provider) Send(ctx context.Context, account mail.Account, outgoing mail.Outgoing) (mail.SentMessage, error) {
	recipients := recipientsOf(outgoing)

	if len(recipients) == 0 {
		return mail.SentMessage{}, fmt.Errorf("%w: the message has no recipients", errs.ErrInvalid)
	}

	id, err := newMessageID(account.Email)
	if err != nil {
		return mail.SentMessage{}, err
	}

	raw, err := p.build(outgoing, mime.Options{BccHeader: false, MessageID: id})
	if err != nil {
		return mail.SentMessage{}, err
	}

	smtpConn, err := p.connectSMTP(ctx, account)
	if err != nil {
		return mail.SentMessage{}, err
	}

	err = smtpConn.client.SendMail(account.Email, recipients, bytes.NewReader(raw))

	smtpConn.close()

	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return mail.SentMessage{}, ctxErr
		}

		return mail.SentMessage{}, unavailable("SMTP", account.SMTP, err)
	}

	if !autoSaves(account.IMAP.Host) {
		p.saveSent(ctx, account, outgoing.Folders, raw)
	}

	return mail.SentMessage{ExternalID: &id}, nil
}

func autoSaves(host string) bool {
	return slices.Contains(autoSaveHosts, strings.ToLower(host))
}

func (p *Provider) saveSent(ctx context.Context, account mail.Account, known []mail.RemoteFolder, raw []byte) {
	s, err := p.connect(ctx, account)
	if err != nil {
		return
	}

	defer s.close()

	folder, err := s.folderFor(domain.FolderRoleSent, known)
	if err != nil {
		return
	}

	_ = s.appendMessage(folder, raw, []imapv2.Flag{imapv2.FlagSeen})
}

func recipientsOf(outgoing mail.Outgoing) []string {
	var recipients []string

	seen := map[string]bool{}

	for _, list := range [][]domain.Address{outgoing.To, outgoing.Cc, outgoing.Bcc} {
		for _, address := range list {
			email := strings.TrimSpace(address.Email)
			key := strings.ToLower(email)

			if email == "" || seen[key] {
				continue
			}

			seen[key] = true
			recipients = append(recipients, email)
		}
	}

	return recipients
}

func newMessageID(email string) (string, error) {
	random := make([]byte, 16)

	if _, err := rand.Read(random); err != nil {
		return "", err
	}

	host := "localhost"

	if at := strings.LastIndex(email, "@"); at >= 0 && at < len(email)-1 {
		host = email[at+1:]
	}

	return hex.EncodeToString(random) + "@" + host, nil
}

func (s *session) appendMessage(folder string, raw []byte, flags []imapv2.Flag) error {
	command := s.client.Append(folder, int64(len(raw)), &imapv2.AppendOptions{Flags: flags})

	if _, err := command.Write(raw); err != nil {
		_ = command.Close()

		return s.fail("append", err)
	}

	if err := command.Close(); err != nil {
		return s.fail("append", err)
	}

	if _, err := command.Wait(); err != nil {
		return s.fail("append", err)
	}

	return nil
}
