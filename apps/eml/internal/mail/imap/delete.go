package imap

import (
	"context"

	imapv2 "github.com/emersion/go-imap/v2"

	"github.com/tahminator/forthepeople/apps/eml/internal/mail"
)

func (p *Provider) Delete(ctx context.Context, account mail.Account, messages []mail.MessageRef) error {
	byFolder, order := uidsByFolder(messages)

	if len(order) == 0 {
		return nil
	}

	s, err := p.connect(ctx, account)
	if err != nil {
		return err
	}

	defer s.close()

	for _, folder := range order {
		if err := s.deleteFromFolder(folder, *byFolder[folder]); err != nil {
			return err
		}
	}

	return nil
}

func (s *session) deleteFromFolder(folder string, set imapv2.UIDSet) error {
	if _, err := s.selectFolder(folder, false); err != nil {
		return err
	}

	deleted := &imapv2.StoreFlags{Op: imapv2.StoreFlagsAdd, Silent: true, Flags: []imapv2.Flag{imapv2.FlagDeleted}}

	if err := s.client.Store(set, deleted, nil).Close(); err != nil {
		return s.fail("store", err)
	}

	if s.client.Caps().Has(imapv2.CapUIDPlus) {
		if err := s.client.UIDExpunge(set).Close(); err != nil {
			return s.fail("expunge", err)
		}

		return nil
	}

	if err := s.client.Expunge().Close(); err != nil {
		return s.fail("expunge", err)
	}

	return nil
}
