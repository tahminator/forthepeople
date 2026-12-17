package imap

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	gomime "mime"
	"time"

	imapv2 "github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
	"github.com/emersion/go-message/charset"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/mail"
)

var wordDecoder = &gomime.WordDecoder{CharsetReader: charset.Reader}

type session struct {
	ctx    context.Context
	client *imapclient.Client
	server domain.ServerSettings
	stop   func() bool
	listed []listedFolder
}

func (p *Provider) connect(ctx context.Context, account mail.Account) (*session, error) {
	conn, err := p.dial(ctx, account.IMAP)
	if err != nil {
		return nil, unavailable("IMAP", account.IMAP, err)
	}

	config := p.tlsConfig(account.IMAP.Host)
	options := &imapclient.Options{TLSConfig: config, WordDecoder: wordDecoder}

	var client *imapclient.Client

	switch account.IMAP.Security {
	case domain.ConnectionSecurityTLS:
		client = imapclient.New(tls.Client(conn, config), options)
	case domain.ConnectionSecurityStartTLS:
		client, err = imapclient.NewStartTLS(conn, options)
		if err != nil {
			_ = conn.Close()

			return nil, unavailable("IMAP", account.IMAP, err)
		}
	default:
		_ = conn.Close()

		return nil, fmt.Errorf("%w: unknown IMAP security %q", mail.ErrUnavailable, account.IMAP.Security)
	}

	if err := client.WaitGreeting(); err != nil {
		_ = client.Close()

		return nil, unavailable("IMAP", account.IMAP, err)
	}

	if err := client.Login(account.Username, account.Password.Reveal()).Wait(); err != nil {
		_ = client.Close()

		var imapErr *imapv2.Error

		if errors.As(err, &imapErr) {
			return nil, fmt.Errorf("%w: the IMAP server rejected the username or password", mail.ErrReauthRequired)
		}

		return nil, unavailable("IMAP", account.IMAP, err)
	}

	_ = conn.SetDeadline(time.Time{})

	stop := context.AfterFunc(ctx, func() {
		_ = client.Close()
	})

	return &session{ctx: ctx, client: client, server: account.IMAP, stop: stop}, nil
}

func (s *session) close() {
	s.stop()

	_ = s.client.Logout().Wait()
	_ = s.client.Close()
}

func (s *session) fail(operation string, err error) error {
	if ctxErr := s.ctx.Err(); ctxErr != nil {
		return ctxErr
	}

	var imapErr *imapv2.Error

	if errors.As(err, &imapErr) {
		return fmt.Errorf("IMAP %s: %w", operation, err)
	}

	return unavailable("IMAP", s.server, err)
}

func (s *session) selectFolder(name string, readOnly bool) (*imapv2.SelectData, error) {
	options := &imapv2.SelectOptions{ReadOnly: readOnly, CondStore: s.client.Caps().Has(imapv2.CapCondStore)}

	selected, err := s.client.Select(name, options).Wait()
	if err != nil {
		return nil, s.fail("select", err)
	}

	return selected, nil
}
