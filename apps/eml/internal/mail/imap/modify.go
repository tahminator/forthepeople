package imap

import (
	"context"
	"strconv"

	imapv2 "github.com/emersion/go-imap/v2"

	"github.com/tahminator/forthepeople/apps/eml/internal/mail"
)

func parseUint32(value string) (uint32, error) {
	parsed, err := strconv.ParseUint(value, 10, 32)

	return uint32(parsed), err
}

func uidsByFolder(messages []mail.MessageRef) (map[string]*imapv2.UIDSet, []string) {
	byFolder := map[string]*imapv2.UIDSet{}

	var order []string

	for _, ref := range messages {
		for _, location := range ref.Folders {
			uid, ok := parseUID(location)
			if !ok {
				continue
			}

			set, exists := byFolder[location.FolderExternalID]
			if !exists {
				set = &imapv2.UIDSet{}
				byFolder[location.FolderExternalID] = set
				order = append(order, location.FolderExternalID)
			}

			set.AddNum(uid)
		}
	}

	return byFolder, order
}

func (p *Provider) Modify(ctx context.Context, account mail.Account, request mail.ModifyRequest) error {
	byFolder, order := uidsByFolder(request.Messages)

	if len(order) == 0 {
		return nil
	}

	s, err := p.connect(ctx, account)
	if err != nil {
		return err
	}

	defer s.close()

	target := ""

	if request.MoveTo != nil {
		target, err = s.folderFor(*request.MoveTo, request.Folders)
		if err != nil {
			return err
		}
	}

	for _, folder := range order {
		if err := s.modifyFolder(folder, *byFolder[folder], request, target); err != nil {
			return err
		}
	}

	return nil
}

func (s *session) modifyFolder(folder string, set imapv2.UIDSet, request mail.ModifyRequest, target string) error {
	if _, err := s.selectFolder(folder, false); err != nil {
		return err
	}

	for _, change := range flagChanges(request) {
		if err := s.client.Store(set, change, nil).Close(); err != nil {
			return s.fail("store", err)
		}
	}

	if target == "" || target == folder {
		return nil
	}

	if _, err := s.client.Move(set, target).Wait(); err != nil {
		return s.fail("move", err)
	}

	return nil
}

func flagChanges(request mail.ModifyRequest) []*imapv2.StoreFlags {
	var changes []*imapv2.StoreFlags

	for _, item := range []struct {
		value *bool
		flag  imapv2.Flag
	}{{request.Read, imapv2.FlagSeen}, {request.Starred, imapv2.FlagFlagged}} {
		if item.value == nil {
			continue
		}

		op := imapv2.StoreFlagsDel

		if *item.value {
			op = imapv2.StoreFlagsAdd
		}

		changes = append(changes, &imapv2.StoreFlags{Op: op, Silent: true, Flags: []imapv2.Flag{item.flag}})
	}

	return changes
}
