package imap

import (
	"context"
	"strings"
	"testing"

	imapv2 "github.com/emersion/go-imap/v2"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/mail"
)

func TestModifyFlags(t *testing.T) {
	h := newHarness(t)

	h.add(t, "INBOX", plainMessage("a@example.org", "A", "x"), base, imapv2.FlagSeen)

	ref := mail.MessageRef{Folders: []mail.FolderMembership{membership("INBOX", 1)}}
	unread, starred := false, true

	if err := h.provider.Modify(context.Background(), h.account, mail.ModifyRequest{Messages: []mail.MessageRef{ref}, Read: &unread, Starred: &starred}); err != nil {
		t.Fatal(err)
	}

	flags := inboxFlags(t, h)

	if flags["\\Seen"] || !flags["\\Flagged"] {
		t.Fatalf("flags %v", flags)
	}
}

func inboxFlags(t *testing.T, h *harness) map[string]bool {
	t.Helper()

	s, err := h.provider.connect(context.Background(), h.account)
	if err != nil {
		t.Fatal(err)
	}

	defer s.close()

	if _, err := s.selectFolder("INBOX", true); err != nil {
		t.Fatal(err)
	}

	buffers, err := s.client.Fetch(imapv2.UIDSetNum(1), &imapv2.FetchOptions{UID: true, Flags: true}).Collect()
	if err != nil || len(buffers) != 1 {
		t.Fatalf("fetch %v %v", buffers, err)
	}

	flags := map[string]bool{}

	for _, flag := range buffers[0].Flags {
		flags[string(flag)] = true
	}

	return flags
}

func TestModifyMoveToRole(t *testing.T) {
	h := newHarness(t)

	h.add(t, "INBOX", plainMessage("a@example.org", "A", "x"), base)
	h.add(t, "INBOX", plainMessage("b@example.org", "B", "y"), base)

	role := domain.FolderRoleTrash
	ref := mail.MessageRef{Folders: []mail.FolderMembership{membership("INBOX", 1)}}

	request := mail.ModifyRequest{
		Messages: []mail.MessageRef{ref},
		Folders:  []mail.RemoteFolder{{ExternalID: "Trash", Name: "Trash", Role: domain.FolderRoleTrash}},
		MoveTo:   &role,
	}

	if err := h.provider.Modify(context.Background(), h.account, request); err != nil {
		t.Fatal(err)
	}

	trash := h.folderMessages(t, "Trash")
	inbox := h.folderMessages(t, "INBOX")

	if len(trash) != 1 || !strings.Contains(trash[0], "a@example.org") || len(inbox) != 1 || !strings.Contains(inbox[0], "b@example.org") {
		t.Fatalf("trash %q inbox %q", trash, inbox)
	}
}

func TestModifyMoveWithoutTargetFolder(t *testing.T) {
	h := newHarness(t)

	h.add(t, "INBOX", plainMessage("a@example.org", "A", "x"), base)

	role := domain.FolderRoleSpam
	ref := mail.MessageRef{Folders: []mail.FolderMembership{membership("INBOX", 1)}}

	err := h.provider.Modify(context.Background(), h.account, mail.ModifyRequest{Messages: []mail.MessageRef{ref}, MoveTo: &role})
	if err == nil {
		t.Fatal("expected an error")
	}
}
