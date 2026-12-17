package imap

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"strconv"
	"time"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/mail"
	"github.com/tahminator/forthepeople/apps/eml/internal/mail/mime"
)

type builder func(message mail.Outgoing, options mime.Options) ([]byte, error)

type Provider struct {
	dialer  *net.Dialer
	timeout time.Duration
	tls     *tls.Config
	build   builder
}

func NewProvider(policy mail.AddressPolicy, timeout time.Duration) *Provider {
	return &Provider{
		dialer:  mail.NewDialer(policy, timeout),
		timeout: timeout,
		tls:     &tls.Config{MinVersion: tls.VersionTLS12},
		build:   mime.Build,
	}
}

func (p *Provider) Verify(ctx context.Context, account mail.Account) (mail.Identity, error) {
	session, err := p.connect(ctx, account)
	if err != nil {
		return mail.Identity{}, err
	}

	session.close()

	smtpSession, err := p.connectSMTP(ctx, account)
	if err != nil {
		return mail.Identity{}, err
	}

	smtpSession.close()

	return mail.Identity{Email: account.Email}, nil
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
