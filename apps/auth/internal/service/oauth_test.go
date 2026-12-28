package service

import (
	"errors"
	"testing"
	"uuid"

	"github.com/tahminator/forthepeople/internal/errs"
)

func TestOAuthMembers(t *testing.T) {
	ada := member("ada@example.com", false, allow("cal"))
	root := member("root@example.com", true)
	members := NewOAuthMembers(newFakeMembers(ada, root), testClients())

	tests := []struct {
		name     string
		userID   uuid.UUID
		resource string
		wantErr  error
	}{
		{name: "has access to the app", userID: ada.ID, resource: "https://cal.example.com/mcp"},
		{name: "the app's second resource", userID: ada.ID, resource: "https://cal.example.com/api/embeds"},
		{name: "no access to that app", userID: ada.ID, resource: "https://fin.example.com/mcp", wantErr: errs.ErrNotAllowed},
		{name: "a global admin still needs access to the app", userID: root.ID, resource: "https://cal.example.com/mcp", wantErr: errs.ErrNotAllowed},
		{name: "removed from auth", userID: uuid.New(), resource: "https://cal.example.com/mcp", wantErr: errs.ErrNotAllowed},
		{name: "not an app's resource", userID: ada.ID, resource: "https://evil.example.com/mcp", wantErr: errs.ErrNotAllowed},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := members.Member(t.Context(), tt.userID, tt.resource)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Member error = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr == nil && got.Email != ada.Email {
				t.Errorf("email = %q, want %q", got.Email, ada.Email)
			}
		})
	}
}
