package imap

import (
	"testing"

	imapv2 "github.com/emersion/go-imap/v2"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
)

func TestMapFoldersSpecialUse(t *testing.T) {
	data := []*imapv2.ListData{
		{Mailbox: "INBOX", Delim: '/'},
		{Mailbox: "Projects", Delim: '/'},
		{Mailbox: "Outbox/Sent Items", Delim: '/'},
		{Mailbox: "[Gmail]/Sent Mail", Delim: '/', Attrs: []imapv2.MailboxAttr{imapv2.MailboxAttrSent}},
		{Mailbox: "[Gmail]/Bin", Delim: '/', Attrs: []imapv2.MailboxAttr{imapv2.MailboxAttrTrash}},
		{Mailbox: "[Gmail]/Spam", Delim: '/', Attrs: []imapv2.MailboxAttr{imapv2.MailboxAttrJunk}},
		{Mailbox: "[Gmail]/Drafts", Delim: '/', Attrs: []imapv2.MailboxAttr{imapv2.MailboxAttrDrafts}},
		{Mailbox: "Old", Delim: '/', Attrs: []imapv2.MailboxAttr{imapv2.MailboxAttrArchive}},
	}

	roles := map[string]domain.FolderRole{}

	for _, folder := range remoteFolders(mapFolders(data)) {
		roles[folder.ExternalID] = folder.Role
	}

	want := map[string]domain.FolderRole{
		"INBOX":             domain.FolderRoleInbox,
		"Projects":          domain.FolderRoleOther,
		"Outbox/Sent Items": domain.FolderRoleOther,
		"[Gmail]/Sent Mail": domain.FolderRoleSent,
		"[Gmail]/Bin":       domain.FolderRoleTrash,
		"[Gmail]/Spam":      domain.FolderRoleSpam,
		"[Gmail]/Drafts":    domain.FolderRoleDrafts,
		"Old":               domain.FolderRoleArchive,
	}

	for name, role := range want {
		if roles[name] != role {
			t.Errorf("%s: got %q want %q", name, roles[name], role)
		}
	}
}

func TestMapFoldersNameFallbacks(t *testing.T) {
	tests := map[string]domain.FolderRole{
		"Sent":          domain.FolderRoleSent,
		"Sent Items":    domain.FolderRoleSent,
		"Drafts":        domain.FolderRoleDrafts,
		"Trash":         domain.FolderRoleTrash,
		"Deleted Items": domain.FolderRoleTrash,
		"Junk":          domain.FolderRoleSpam,
		"Spam":          domain.FolderRoleSpam,
		"Archive":       domain.FolderRoleArchive,
		"inbox":         domain.FolderRoleInbox,
	}

	for name, want := range tests {
		folders := mapFolders([]*imapv2.ListData{{Mailbox: name, Delim: '/'}})

		if len(folders) != 1 || folders[0].role != want {
			t.Errorf("%s: got %+v want %q", name, folders, want)
		}
	}
}

func TestMapFoldersSkipsVirtual(t *testing.T) {
	data := []*imapv2.ListData{
		{Mailbox: "INBOX", Delim: '/'},
		{Mailbox: "All", Delim: '/', Attrs: []imapv2.MailboxAttr{imapv2.MailboxAttrAll}},
		{Mailbox: "Flagged", Delim: '/', Attrs: []imapv2.MailboxAttr{imapv2.MailboxAttrFlagged}},
		{Mailbox: "Gone", Delim: '/', Attrs: []imapv2.MailboxAttr{imapv2.MailboxAttrNoSelect}},
	}

	folders := remoteFolders(mapFolders(data))

	if len(folders) != 1 || folders[0].ExternalID != "INBOX" {
		t.Fatalf("got %+v", folders)
	}
}
