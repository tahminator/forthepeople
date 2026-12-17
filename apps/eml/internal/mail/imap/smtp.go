package imap

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"time"

	"github.com/emersion/go-sasl"
	"github.com/emersion/go-smtp"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/mail"
)

const smtpAuthFailed = 535

type smtpSession struct {
	client *smtp.Client
	stop   func() bool
}

func (s *smtpSession) close() {
	s.stop()

	_ = s.client.Quit()
	_ = s.client.Close()
}

func (p *Provider) connectSMTP(ctx context.Context, account mail.Account) (*smtpSession, error) {
	conn, err := p.dial(ctx, account.SMTP)
	if err != nil {
		return nil, unavailable("SMTP", account.SMTP, err)
	}

	config := p.tlsConfig(account.SMTP.Host)

	var client *smtp.Client

	switch account.SMTP.Security {
	case domain.ConnectionSecurityTLS:
		client = smtp.NewClient(tls.Client(conn, config))
	case domain.ConnectionSecurityStartTLS:
		client, err = smtp.NewClientStartTLS(conn, config)
		if err != nil {
			_ = conn.Close()

			return nil, unavailable("SMTP", account.SMTP, err)
		}
	default:
		_ = conn.Close()

		return nil, fmt.Errorf("%w: unknown SMTP security %q", mail.ErrUnavailable, account.SMTP.Security)
	}

	if err := client.Hello("localhost"); err != nil {
		_ = client.Close()

		return nil, unavailable("SMTP", account.SMTP, err)
	}

	auth := sasl.NewPlainClient("", account.Username, account.Password.Reveal())

	if !client.SupportsAuth(sasl.Plain) && client.SupportsAuth(sasl.Login) {
		auth = sasl.NewLoginClient(account.Username, account.Password.Reveal())
	}

	if err := client.Auth(auth); err != nil {
		_ = client.Close()

		var smtpErr *smtp.SMTPError

		if errors.As(err, &smtpErr) && (smtpErr.Code == smtpAuthFailed || smtpErr.Code/100 == 5) {
			return nil, fmt.Errorf("%w: the SMTP server rejected the username or password", mail.ErrReauthRequired)
		}

		return nil, unavailable("SMTP", account.SMTP, err)
	}

	_ = conn.SetDeadline(time.Time{})

	stop := context.AfterFunc(ctx, func() {
		_ = client.Close()
	})

	return &smtpSession{client: client, stop: stop}, nil
}
