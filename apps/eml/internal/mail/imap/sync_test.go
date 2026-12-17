package imap

import (
	"context"
	"errors"
	"strconv"
	"testing"
	"time"

	imapv2 "github.com/emersion/go-imap/v2"

	"github.com/tahminator/forthepeople/apps/eml/internal/mail"
)

var base = time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)

func inboxCursor(t *testing.T, cursor mail.SyncCursor) mail.FolderCursor {
	t.Helper()

	for _, item := range cursor.Folders {
		if item.ExternalID == "INBOX" {
			return item
		}
	}

	t.Fatal("no inbox cursor")

	return mail.FolderCursor{}
}

func TestSyncWindowAndSnippet(t *testing.T) {
	h := newHarness(t)

	h.add(t, "INBOX", plainMessage("old@example.org", "Old", "ancient"), base.AddDate(0, -6, 0))

	for i := 1; i <= 3; i++ {
		id := "m" + strconv.Itoa(i) + "@example.org"
		h.add(t, "INBOX", plainMessage(id, "Subject "+strconv.Itoa(i), "Hello number "+strconv.Itoa(i)), base.Add(time.Duration(i)*time.Hour), imapv2.FlagSeen)
	}

	html := "Message-ID: <html@example.org>\r\nFrom: Bob <bob@example.org>\r\nSubject: Rich\r\nContent-Type: text/html; charset=utf-8\r\nContent-Transfer-Encoding: base64\r\n\r\nPHN0eWxlPnB7fTwvc3R5bGU+PHA+SGVsbG8gJmFtcDsgPGI+d29ybGQ8L2I+PC9wPg==\r\n"
	h.add(t, "INBOX", html, base.Add(10*time.Hour))
	h.add(t, "Sent", plainMessage("m2@example.org", "Subject 2", "Hello number 2"), base.Add(2*time.Hour))

	sink := &recordingSink{}

	request := mail.SyncRequest{Since: base, Max: 3}

	cursor, err := h.provider.Sync(context.Background(), h.account, request, sink)
	if err != nil {
		t.Fatal(err)
	}

	byID := map[string]mail.RemoteMessage{}

	for _, message := range sink.messages {
		byID[message.ExternalID] = message
	}

	if _, ok := byID["old@example.org"]; ok {
		t.Fatal("message before the window was synced")
	}

	if _, ok := byID["m1@example.org"]; ok {
		t.Fatal("max should keep only the newest messages")
	}

	m2 := byID["m2@example.org"]

	if len(m2.Folders) != 2 {
		t.Fatalf("shared Message-ID should be one row with two memberships, got %+v", m2.Folders)
	}

	if !m2.IsRead || m2.Snippet != "Hello number 2" || m2.Subject != "Subject 2" || m2.From.Email != "alice@example.org" {
		t.Fatalf("unexpected message %+v", m2)
	}

	if m2.MessageIDHeader == nil || *m2.MessageIDHeader != "m2@example.org" || m2.ThreadKey != nil {
		t.Fatalf("unexpected ids %+v", m2)
	}

	rich := byID["html@example.org"]

	if rich.Snippet != "Hello & world" {
		t.Fatalf("snippet %q", rich.Snippet)
	}

	inbox := inboxCursor(t, cursor)

	if inbox.UIDValidity == nil || inbox.LastUID == nil || *inbox.LastUID != "5" {
		t.Fatalf("cursor %+v", inbox)
	}

	roles := map[string]bool{}

	for _, folder := range sink.folders {
		roles[folder.ExternalID] = true
	}

	if !roles["INBOX"] || !roles["Sent"] {
		t.Fatalf("folders %+v", sink.folders)
	}
}

func TestSyncIncremental(t *testing.T) {
	h := newHarness(t)

	h.add(t, "INBOX", plainMessage("a@example.org", "A", "first"), base)
	h.add(t, "INBOX", plainMessage("b@example.org", "B", "second"), base.Add(time.Hour))

	request := mail.SyncRequest{Since: base.Add(-time.Hour), Max: 50}

	cursor, err := h.provider.Sync(context.Background(), h.account, request, &recordingSink{})
	if err != nil {
		t.Fatal(err)
	}

	h.add(t, "INBOX", plainMessage("c@example.org", "C", "third"), base.Add(2*time.Hour))

	if _, err := h.user.Append("INBOX", newLiteral("From: x@example.org\r\nSubject: No id\r\n\r\nbody\r\n"), &imapv2.AppendOptions{Time: base.Add(3 * time.Hour)}); err != nil {
		t.Fatal(err)
	}

	sink := &recordingSink{}
	request.Cursor = cursor

	next, err := h.provider.Sync(context.Background(), h.account, request, sink)
	if err != nil {
		t.Fatal(err)
	}

	if len(sink.messages) != 2 || sink.messages[0].ExternalID != "c@example.org" {
		t.Fatalf("got %+v", sink.messages)
	}

	validity := *inboxCursor(t, next).UIDValidity

	if want := "uid:INBOX:" + validity + ":4"; sink.messages[1].ExternalID != want || sink.messages[1].MessageIDHeader != nil {
		t.Fatalf("got %q want %q", sink.messages[1].ExternalID, want)
	}

	if *inboxCursor(t, next).LastUID != "4" {
		t.Fatalf("cursor %+v", next)
	}
}

func TestSyncFlagChangesWithoutCondstore(t *testing.T) {
	h := newHarness(t)

	h.add(t, "INBOX", plainMessage("a@example.org", "A", "first"), base)

	request := mail.SyncRequest{Since: base.Add(-time.Hour), Max: 50}

	cursor, err := h.provider.Sync(context.Background(), h.account, request, &recordingSink{})
	if err != nil {
		t.Fatal(err)
	}

	read := true

	modify := mail.ModifyRequest{
		Messages: []mail.MessageRef{{ExternalID: "a@example.org", Folders: []mail.FolderMembership{membership("INBOX", 1)}}},
		Read:     &read,
		Starred:  &read,
	}

	if err := h.provider.Modify(context.Background(), h.account, modify); err != nil {
		t.Fatal(err)
	}

	sink := &recordingSink{}
	request.Cursor = cursor

	if _, err := h.provider.Sync(context.Background(), h.account, request, sink); err != nil {
		t.Fatal(err)
	}

	if len(sink.messages) != 0 || len(sink.flags) != 1 {
		t.Fatalf("messages %+v flags %+v", sink.messages, sink.flags)
	}

	change := sink.flags[0]

	if change.ExternalID != "a@example.org" || !*change.IsRead || !*change.IsStarred ||
		len(change.Folders) != 1 || change.Folders[0].FolderExternalID != "INBOX" || *change.Folders[0].UID != "1" {
		t.Fatalf("change %+v", change)
	}
}

func TestSyncUIDValidityChangeRestartsWindow(t *testing.T) {
	h := newHarness(t)

	h.add(t, "INBOX", plainMessage("a@example.org", "A", "first"), base)

	request := mail.SyncRequest{Since: base.Add(-time.Hour), Max: 50}

	cursor, err := h.provider.Sync(context.Background(), h.account, request, &recordingSink{})
	if err != nil {
		t.Fatal(err)
	}

	if err := h.user.Delete("INBOX"); err != nil {
		t.Fatal(err)
	}

	if err := h.user.Create("INBOX", nil); err != nil {
		t.Fatal(err)
	}

	h.add(t, "INBOX", plainMessage("a@example.org", "A", "first"), base)
	h.add(t, "INBOX", plainMessage("z@example.org", "Z", "again"), base.Add(time.Hour))

	sink := &recordingSink{}
	request.Cursor = cursor

	next, err := h.provider.Sync(context.Background(), h.account, request, sink)
	if err != nil {
		t.Fatal(err)
	}

	if len(sink.messages) != 2 {
		t.Fatalf("expected the whole window again, got %+v", sink.messages)
	}

	if *inboxCursor(t, next).UIDValidity == *inboxCursor(t, cursor).UIDValidity {
		t.Fatal("uid validity should differ")
	}
}

func TestSyncFullIgnoresCursor(t *testing.T) {
	h := newHarness(t)

	h.add(t, "INBOX", plainMessage("a@example.org", "A", "first"), base)

	request := mail.SyncRequest{Since: base.Add(-time.Hour), Max: 50}

	cursor, err := h.provider.Sync(context.Background(), h.account, request, &recordingSink{})
	if err != nil {
		t.Fatal(err)
	}

	sink := &recordingSink{}
	request.Cursor = cursor
	request.Full = true

	if _, err := h.provider.Sync(context.Background(), h.account, request, sink); err != nil {
		t.Fatal(err)
	}

	if len(sink.messages) != 1 {
		t.Fatalf("got %+v", sink.messages)
	}
}

func TestSyncBadPassword(t *testing.T) {
	h := newHarness(t)
	h.account.Username = "nobody"

	_, err := h.provider.Sync(context.Background(), h.account, mail.SyncRequest{}, &recordingSink{})
	if !errors.Is(err, mail.ErrReauthRequired) {
		t.Fatalf("got %v", err)
	}
}
