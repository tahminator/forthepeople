package gmail

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"testing"

	gmailapi "google.golang.org/api/gmail/v1"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/mail"
)

func TestModify(t *testing.T) {
	yes, no := true, false

	role := func(role domain.FolderRole) *domain.FolderRole {
		return &role
	}

	tests := []struct {
		name    string
		request mail.ModifyRequest
		add     []string
		remove  []string
		calls   int
		err     error
	}{
		{name: "read", request: mail.ModifyRequest{Read: &yes}, remove: []string{"UNREAD"}, calls: 1},
		{name: "unread", request: mail.ModifyRequest{Read: &no}, add: []string{"UNREAD"}, calls: 1},
		{name: "star", request: mail.ModifyRequest{Starred: &yes}, add: []string{"STARRED"}, calls: 1},
		{name: "unstar", request: mail.ModifyRequest{Starred: &no}, remove: []string{"STARRED"}, calls: 1},
		{name: "inbox", request: mail.ModifyRequest{MoveTo: role(domain.FolderRoleInbox)}, add: []string{"INBOX"}, remove: []string{"TRASH", "SPAM"}, calls: 1},
		{name: "archive", request: mail.ModifyRequest{MoveTo: role(domain.FolderRoleArchive)}, remove: []string{"INBOX", "TRASH", "SPAM"}, calls: 1},
		{name: "trash", request: mail.ModifyRequest{MoveTo: role(domain.FolderRoleTrash)}, add: []string{"TRASH"}, remove: []string{"INBOX", "SPAM"}, calls: 1},
		{name: "spam", request: mail.ModifyRequest{MoveTo: role(domain.FolderRoleSpam)}, add: []string{"SPAM"}, remove: []string{"INBOX", "TRASH"}, calls: 1},
		{name: "read and archive", request: mail.ModifyRequest{Read: &yes, MoveTo: role(domain.FolderRoleArchive)}, remove: []string{"UNREAD", "INBOX", "TRASH", "SPAM"}, calls: 1},
		{name: "nothing", request: mail.ModifyRequest{}},
		{name: "sent", request: mail.ModifyRequest{MoveTo: role(domain.FolderRoleSent)}, err: errUnsupportedMove},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			fake := newFakeGmail()

			fake.handle("POST /gmail/v1/users/me/messages/batchModify", func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusNoContent)
			})

			test.request.Messages = []mail.MessageRef{{ExternalID: "m1"}, {ExternalID: "m2"}}

			err := fake.provider(t).Modify(context.Background(), mail.Account{}, test.request)
			if !errors.Is(err, test.err) {
				t.Fatalf("err = %v, want %v", err, test.err)
			}

			calls := fake.find(http.MethodPost, "/gmail/v1/users/me/messages/batchModify")
			if len(calls) != test.calls {
				t.Fatalf("calls = %d, want %d", len(calls), test.calls)
			}

			if test.calls == 0 {
				return
			}

			var body gmailapi.BatchModifyMessagesRequest

			if err := json.Unmarshal(calls[0].body, &body); err != nil {
				t.Fatalf("decode: %v", err)
			}

			if !slices.Equal(body.Ids, []string{"m1", "m2"}) || !slices.Equal(body.AddLabelIds, test.add) || !slices.Equal(body.RemoveLabelIds, test.remove) {
				t.Fatalf("body = %+v, want add %v remove %v", body, test.add, test.remove)
			}
		})
	}
}
