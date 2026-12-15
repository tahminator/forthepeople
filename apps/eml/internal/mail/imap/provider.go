package imap

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"strconv"
	"time"

	imapv2 "github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
	"github.com/emersion/go-sasl"
	"github.com/emersion/go-smtp"

	"github.com/tahminator/eml/internal/domain"
	"github.com/tahminator/eml/internal/mail"
)

const smtpAuthFailed = 535

type Provider struct {
	dialer  *net.Dialer
	timeout time.Duration
	tls     *tls.Config
}

func NewProvider(policy mail.AddressPolicy, timeout time.Duration) *Provider {
	return &Provider{
		dialer:  mail.NewDialer(policy, timeout),
		timeout: timeout,
		tls:     &tls.Config{MinVersion: tls.VersionTLS12},
	}
}

func (p *Provider) Verify(ctx context.Context, account mail.Account) (mail.Identity, error) {
	if err := p.verifyIMAP(ctx, account); err != nil {
		return mail.Identity{}, err
	}

	if err := p.verifySMTP(ctx, account); err != nil {
		return mail.Identity{}, err
	}

	return mail.Identity{Email: account.Email}, nil
}

func (p *Provider) verifyIMAP(ctx context.Context, account mail.Account) error {
	conn, err := p.dial(ctx, account.IMAP)
	if err != nil {
		return unavailable("IMAP", account.IMAP, err)
	}

	defer func() {
		_ = conn.Close()
	}()

	config := p.tlsConfig(account.IMAP.Host)

	var client *imapclient.Client

	switch account.IMAP.Security {
	case domain.ConnectionSecurityTLS:
		client = imapclient.New(tls.Client(conn, config), nil)
	case domain.ConnectionSecurityStartTLS:
		client, err = imapclient.NewStartTLS(conn, &imapclient.Options{TLSConfig: config})
		if err != nil {
			return unavailable("IMAP", account.IMAP, err)
		}
	default:
		return fmt.Errorf("%w: unknown IMAP security %q", mail.ErrUnavailable, account.IMAP.Security)
	}

	defer func() {
		_ = client.Close()
	}()

	if err := client.WaitGreeting(); err != nil {
		return unavailable("IMAP", account.IMAP, err)
	}

	if err := client.Login(account.Username, account.Password.Reveal()).Wait(); err != nil {
		var imapErr *imapv2.Error

		if errors.As(err, &imapErr) {
			return fmt.Errorf("%w: the IMAP server rejected the username or password", mail.ErrReauthRequired)
		}

		return unavailable("IMAP", account.IMAP, err)
	}

	_ = client.Logout().Wait()

	return nil
}

func (p *Provider) verifySMTP(ctx context.Context, account mail.Account) error {
	conn, err := p.dial(ctx, account.SMTP)
	if err != nil {
		return unavailable("SMTP", account.SMTP, err)
	}

	defer func() {
		_ = conn.Close()
	}()

	config := p.tlsConfig(account.SMTP.Host)

	var client *smtp.Client

	switch account.SMTP.Security {
	case domain.ConnectionSecurityTLS:
		client = smtp.NewClient(tls.Client(conn, config))
	case domain.ConnectionSecurityStartTLS:
		client, err = smtp.NewClientStartTLS(conn, config)
		if err != nil {
			return unavailable("SMTP", account.SMTP, err)
		}
	default:
		return fmt.Errorf("%w: unknown SMTP security %q", mail.ErrUnavailable, account.SMTP.Security)
	}

	defer func() {
		_ = client.Close()
	}()

	if err := client.Hello("localhost"); err != nil {
		return unavailable("SMTP", account.SMTP, err)
	}

	auth := sasl.NewPlainClient("", account.Username, account.Password.Reveal())

	if !client.SupportsAuth(sasl.Plain) && client.SupportsAuth(sasl.Login) {
		auth = sasl.NewLoginClient(account.Username, account.Password.Reveal())
	}

	if err := client.Auth(auth); err != nil {
		var smtpErr *smtp.SMTPError

		if errors.As(err, &smtpErr) && (smtpErr.Code == smtpAuthFailed || smtpErr.Code/100 == 5) {
			return fmt.Errorf("%w: the SMTP server rejected the username or password", mail.ErrReauthRequired)
		}

		return unavailable("SMTP", account.SMTP, err)
	}

	_ = client.Quit()

	return nil
}

func (p *Provider) dial(ctx context.Context, server domain.ServerSettings) (net.Conn, error) {
	ctx, cancel := context.WithTimeout(ctx, p.timeout)
	defer cancel()

	conn, err := p.dialer.DialContext(ctx, "tcp", net.JoinHostPort(server.Host, strconv.Itoa(server.Port)))
	if err != nil {
		return nil, err
	}

	if err := conn.SetDeadline(time.Now().Add(p.timeout)); err != nil {
		_ = conn.Close()

		return nil, err
	}

	return conn, nil
}

func (p *Provider) tlsConfig(host string) *tls.Config {
	config := p.tls.Clone()
	config.ServerName = host

	return config
}

func unavailable(protocol string, server domain.ServerSettings, err error) error {
	reason := "could not connect"

	var tlsErr *tls.CertificateVerificationError

	switch {
	case errors.Is(err, mail.ErrAddressNotAllowed):
		reason = "the host is not on the public internet"
	case errors.As(err, &tlsErr):
		reason = "its TLS certificate is not valid"
	case errors.Is(err, context.DeadlineExceeded) || isTimeout(err):
		reason = "the connection timed out"
	}

	return fmt.Errorf("%w: %s server %s:%d: %s", mail.ErrUnavailable, protocol, server.Host, server.Port, reason)
}

func isTimeout(err error) bool {
	var netErr net.Error

	return errors.As(err, &netErr) && netErr.Timeout()
}
