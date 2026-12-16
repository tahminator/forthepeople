package gmail

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"testing"

	gmailapi "google.golang.org/api/gmail/v1"

	"github.com/tahminator/forthepeople/apps/eml/internal/mail"
	"github.com/tahminator/forthepeople/apps/eml/internal/mail/mime"
)

func decodeMessage(t *testing.T, body []byte) gmailapi.Message {
	t.Helper()

	var message gmailapi.Message

	if err := json.Unmarshal(body, &message); err != nil {
		t.Fatalf("decode: %v", err)
	}

	return message
}

func TestSend(t *testing.T) {
	fake := newFakeGmail()

	fake.handle("POST /gmail/v1/users/me/messages/send", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, gmailapi.Message{Id: "sent-1", ThreadId: "thread-1"})
	})

	provider := fake.provider(t)

	var options mime.Options

	provider.build = func(_ mail.Outgoing, given mime.Options) ([]byte, error) {
		options = given

		return []byte("built message"), nil
	}

	threadKey := "thread-1"

	sent, err := provider.Send(context.Background(), mail.Account{}, mail.Outgoing{Subject: "hi", ThreadKey: &threadKey})
	if err != nil {
		t.Fatalf("Send: %v", err)
	}

	if !options.BccHeader {
		t.Fatal("Bcc header must be kept for Gmail")
	}

	calls := fake.find(http.MethodPost, "/gmail/v1/users/me/messages/send")
	if len(calls) != 1 {
		t.Fatalf("calls = %d", len(calls))
	}

	message := decodeMessage(t, calls[0].body)

	raw, err := base64.URLEncoding.DecodeString(message.Raw)
	if err != nil || string(raw) != "built message" || message.ThreadId != "thread-1" {
		t.Fatalf("message = %+v (%v)", message, err)
	}

	if *sent.ExternalID != "sent-1" || *sent.ThreadKey != "thread-1" {
		t.Fatalf("sent = %+v", sent)
	}
}

var errBuild = errors.New("build failed")

func TestSendBuildError(t *testing.T) {
	fake := newFakeGmail()
	provider := fake.provider(t)

	provider.build = func(mail.Outgoing, mime.Options) ([]byte, error) {
		return nil, errBuild
	}

	_, err := provider.Send(context.Background(), mail.Account{}, mail.Outgoing{})
	if !errors.Is(err, errBuild) || len(fake.paths()) != 0 {
		t.Fatalf("err = %v, requests = %v", err, fake.paths())
	}
}

func TestSaveDraft(t *testing.T) {
	tests := []struct {
		name     string
		previous *mail.DraftRef
		update   int
		want     string
		creates  int
	}{
		{name: "create", want: "created", creates: 1},
		{name: "update", previous: &mail.DraftRef{ProviderDraftID: "d1"}, update: http.StatusOK, want: "d1"},
		{name: "update falls back to create", previous: &mail.DraftRef{ProviderDraftID: "d1"}, update: http.StatusNotFound, want: "created", creates: 1},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			fake := newFakeGmail()

			fake.handle("PUT /gmail/v1/users/me/drafts/{id}", func(w http.ResponseWriter, r *http.Request) {
				if test.update != http.StatusOK {
					writeStatus(test.update)(w, r)

					return
				}

				writeJSON(w, gmailapi.Draft{Id: r.PathValue("id")})
			})

			fake.handle("POST /gmail/v1/users/me/drafts", func(w http.ResponseWriter, _ *http.Request) {
				writeJSON(w, gmailapi.Draft{Id: "created"})
			})

			threadKey := "thread-9"

			id, err := fake.provider(t).SaveDraft(context.Background(), mail.Account{}, mail.DraftRequest{
				Message:  mail.Outgoing{ThreadKey: &threadKey},
				Previous: test.previous,
			})
			if err != nil {
				t.Fatalf("SaveDraft: %v", err)
			}

			if id != test.want {
				t.Fatalf("id = %q, want %q", id, test.want)
			}

			creates := fake.find(http.MethodPost, "/gmail/v1/users/me/drafts")
			if len(creates) != test.creates {
				t.Fatalf("creates = %d, want %d", len(creates), test.creates)
			}

			if len(creates) == 1 {
				var draft gmailapi.Draft

				if err := json.Unmarshal(creates[0].body, &draft); err != nil {
					t.Fatalf("decode: %v", err)
				}

				if draft.Message == nil || draft.Message.ThreadId != "thread-9" || draft.Message.Raw == "" {
					t.Fatalf("draft = %+v", draft.Message)
				}
			}
		})
	}
}

func TestDeleteDraft(t *testing.T) {
	tests := []struct {
		name   string
		status int
		want   error
	}{
		{name: "deleted", status: http.StatusNoContent},
		{name: "already gone", status: http.StatusNotFound},
		{name: "unauthorized", status: http.StatusUnauthorized, want: mail.ErrReauthRequired},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			fake := newFakeGmail()

			fake.handle("DELETE /gmail/v1/users/me/drafts/{id}", func(w http.ResponseWriter, r *http.Request) {
				if test.status == http.StatusNoContent {
					w.WriteHeader(http.StatusNoContent)

					return
				}

				writeStatus(test.status)(w, r)
			})

			err := fake.provider(t).DeleteDraft(context.Background(), mail.Account{}, mail.DraftRef{ProviderDraftID: "d1"})
			if !errors.Is(err, test.want) {
				t.Fatalf("err = %v, want %v", err, test.want)
			}
		})
	}
}
