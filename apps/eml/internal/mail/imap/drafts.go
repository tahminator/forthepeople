package imap

import (
	"context"

	imapv2 "github.com/emersion/go-imap/v2"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/mail"
	"github.com/tahminator/forthepeople/apps/eml/internal/mail/mime"
)

func (p *Provider) SaveDraft(ctx context.Context, account mail.Account, draft mail.DraftRequest) (string, error) {
	id, err := newMessageID(account.Email)
	if err != nil {
		return "", err
	}

	raw, err := p.build(draft.Message, mime.Options{BccHeader: true, MessageID: id})
	if err != nil {
		return "", err
	}

	s, err := p.connect(ctx, account)
	if err != nil {
		return "", err
	}

	defer s.close()

	folder, err := s.folderFor(domain.FolderRoleDrafts, draft.Message.Folders)
	if err != nil {
		return "", err
	}

	if err := s.appendMessage(folder, raw, []imapv2.Flag{imapv2.FlagDraft, imapv2.FlagSeen}); err != nil {
		return "", err
	}

	if draft.Previous != nil && draft.Previous.ProviderDraftID != "" {
		if err := s.deleteByMessageID(folder, draft.Previous.ProviderDraftID); err != nil {
			return "", err
		}
	}

	return id, nil
}

func (p *Provider) DeleteDraft(ctx context.Context, account mail.Account, draft mail.DraftRef) error {
	if draft.ProviderDraftID == "" {
		return nil
	}

	s, err := p.connect(ctx, account)
	if err != nil {
		return err
	}

	defer s.close()

	folder, err := s.folderFor(domain.FolderRoleDrafts, draft.Folders)
	if err != nil {
		return err
	}

	return s.deleteByMessageID(folder, draft.ProviderDraftID)
}

func (s *session) deleteByMessageID(folder, id string) error {
	if _, err := s.selectFolder(folder, false); err != nil {
		return err
	}

	criteria := &imapv2.SearchCriteria{Header: []imapv2.SearchCriteriaHeaderField{{Key: "Message-ID", Value: trimAngle(id)}}}

	found, err := s.client.UIDSearch(criteria, nil).Wait()
	if err != nil {
		return s.fail("search", err)
	}

	uids := found.AllUIDs()

	if len(uids) == 0 {
		return nil
	}

	set := imapv2.UIDSetNum(uids...)

	if err := s.client.Store(set, &imapv2.StoreFlags{Op: imapv2.StoreFlagsAdd, Silent: true, Flags: []imapv2.Flag{imapv2.FlagDeleted}}, nil).Close(); err != nil {
		return s.fail("store", err)
	}

	if s.client.Caps().Has(imapv2.CapUIDPlus) {
		err = s.client.UIDExpunge(set).Close()
	} else {
		err = s.client.Expunge().Close()
	}

	if err != nil {
		return s.fail("expunge", err)
	}

	return nil
}
