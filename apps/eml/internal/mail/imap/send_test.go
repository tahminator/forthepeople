package imap

import (
	"context"
	"slices"
	"strings"
	"testing"

	imapv2 "github.com/emersion/go-imap/v2"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/mail"
)

func outgoing() mail.Outgoing {
	return mail.Outgoing{
		From:    domain.Address{Email: testUser},
		To:      []domain.Address{{Email: "to@example.org"}, {Email: "TO@example.org"}},
		Cc:      []domain.Address{{Email: "cc@example.org"}},
		Bcc:     []domain.Address{{Email: "secret@example.org"}, {Email: "cc@example.org"}},
		Subject: "Hello",
		Text:    "body",
	}
}

func TestSendDeliversToAllRecipientsAndSavesCopy(t *testing.T) {
	h := newHarness(t)

	sent, err := h.provider.Send(context.Background(), h.account, outgoing())
	if err != nil {
		t.Fatal(err)
	}

	messages := h.smtp.messages()

	if len(messages) != 1 || messages[0].from != testUser {
		t.Fatalf("smtp %+v", messages)
	}

	recipients := messages[0].recipients

	slices.Sort(recipients)

	want := []string{"cc@example.org", "secret@example.org", "to@example.org"}

	if !slices.Equal(recipients, want) {
		t.Fatalf("recipients %v", recipients)
	}

	if strings.Contains(messages[0].data, "secret@example.org") {
		t.Fatal("Bcc leaked into the delivered message")
	}

	if sent.ExternalID == nil || !strings.Contains(messages[0].data, "<"+*sent.ExternalID+">") {
		t.Fatalf("sent %+v", sent)
	}

	copies := h.folderMessages(t, "Sent")

	if len(copies) != 1 || !strings.Contains(copies[0], *sent.ExternalID) {
		t.Fatalf("sent folder %q", copies)
	}
}

func TestSendWithoutRecipients(t *testing.T) {
	h := newHarness(t)

	if _, err := h.provider.Send(context.Background(), h.account, mail.Outgoing{Subject: "x"}); err == nil {
		t.Fatal("expected an error")
	}
}

func TestAutoSaveHosts(t *testing.T) {
	tests := map[string]bool{
		"imap.gmail.com":        true,
		"IMAP.GMAIL.COM":        true,
		"outlook.office365.com": true,
		"imap-mail.outlook.com": true,
		"mail.example.org":      false,
	}

	for host, want := range tests {
		if got := autoSaves(host); got != want {
			t.Errorf("%s: got %v want %v", host, got, want)
		}
	}
}

func TestSaveDraftReplacesPrevious(t *testing.T) {
	h := newHarness(t)

	draft := outgoing()
	draft.Subject = "First"

	first, err := h.provider.SaveDraft(context.Background(), h.account, mail.DraftRequest{Message: draft})
	if err != nil {
		t.Fatal(err)
	}

	drafts := h.folderMessages(t, "Drafts")

	if len(drafts) != 1 || !strings.Contains(drafts[0], "Bcc: secret@example.org") || !strings.Contains(drafts[0], first) {
		t.Fatalf("drafts %q", drafts)
	}

	draft.Subject = "Second"

	second, err := h.provider.SaveDraft(context.Background(), h.account, mail.DraftRequest{Message: draft, Previous: &mail.DraftRef{ProviderDraftID: first}})
	if err != nil {
		t.Fatal(err)
	}

	drafts = h.folderMessages(t, "Drafts")

	if first == second || len(drafts) != 1 || !strings.Contains(drafts[0], "Second") || !strings.Contains(drafts[0], second) {
		t.Fatalf("drafts %q", drafts)
	}

	flags := draftFlags(t, h)

	if !flags["\\Draft"] || !flags["\\Seen"] {
		t.Fatalf("flags %v", flags)
	}
}

func draftFlags(t *testing.T, h *harness) map[string]bool {
	t.Helper()

	s, err := h.provider.connect(context.Background(), h.account)
	if err != nil {
		t.Fatal(err)
	}

	defer s.close()

	if _, err := s.selectFolder("Drafts", true); err != nil {
		t.Fatal(err)
	}

	buffers, err := s.client.Fetch(imapv2.UIDSetNum(2), &imapv2.FetchOptions{UID: true, Flags: true}).Collect()
	if err != nil || len(buffers) != 1 {
		t.Fatalf("fetch %v %v", buffers, err)
	}

	flags := map[string]bool{}

	for _, flag := range buffers[0].Flags {
		flags[string(flag)] = true
	}

	return flags
}

func TestDeleteDraft(t *testing.T) {
	h := newHarness(t)

	id, err := h.provider.SaveDraft(context.Background(), h.account, mail.DraftRequest{Message: outgoing()})
	if err != nil {
		t.Fatal(err)
	}

	if err := h.provider.DeleteDraft(context.Background(), h.account, mail.DraftRef{ProviderDraftID: id}); err != nil {
		t.Fatal(err)
	}

	if drafts := h.folderMessages(t, "Drafts"); len(drafts) != 0 {
		t.Fatalf("drafts %q", drafts)
	}

	if err := h.provider.DeleteDraft(context.Background(), h.account, mail.DraftRef{ProviderDraftID: id}); err != nil {
		t.Fatalf("missing draft should succeed: %v", err)
	}
}
