package session

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/danielgtaylor/huma/v2/humatest"

	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/identity"
	"github.com/tahminator/forthepeople/internal/users"
)

type fakeLeave struct {
	proofs []string
	err    error
}

func (f *fakeLeave) Leave(_ context.Context, sessionProof string) error {
	f.proofs = append(f.proofs, sessionProof)

	return f.err
}

func TestAccessLeaver(t *testing.T) {
	req := httptest.NewRequestWithContext(t.Context(), http.MethodDelete, "/api/me", nil)
	ctx := WithSession(humatest.NewContext(nil, req, httptest.NewRecorder()), users.User{}, "cookie-token").Context()

	tests := []struct {
		name    string
		ctx     context.Context
		err     error
		wantErr error
	}{
		{name: "presents the proof of the caller's own session", ctx: ctx},
		{name: "a session auth doesn't know asks to sign in again", ctx: ctx, err: fmt.Errorf("%w: 400", identity.ErrSSOInvalidGrant), wantErr: errs.ErrConflict},
		{name: "auth unreachable keeps everything", ctx: ctx, err: errors.New("connection refused"), wantErr: errs.ErrUnavailable},
		{name: "auth failing keeps everything", ctx: ctx, err: fmt.Errorf("%w: 503", errs.ErrUnavailable), wantErr: errs.ErrUnavailable},
		{name: "auth throttling keeps everything", ctx: ctx, err: fmt.Errorf("%w: 429", errs.ErrUnavailable), wantErr: errs.ErrUnavailable},
		{name: "another refusal is not a reason to sign in again", ctx: ctx, err: fmt.Errorf("%w: 400 invalid_request", identity.ErrSSORejected), wantErr: errs.ErrUnavailable},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			provider := &fakeLeave{err: tt.err}

			err := NewAccessLeaver(provider).Leave(tt.ctx)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Leave error = %v, want %v", err, tt.wantErr)
			}

			if len(provider.proofs) != 1 || provider.proofs[0] != Proof("cookie-token") {
				t.Errorf("proofs = %v, want the proof of cookie-token", provider.proofs)
			}
		})
	}

	if err := NewAccessLeaver(&fakeLeave{}).Leave(t.Context()); err == nil {
		t.Error("Leave without a session succeeded")
	}
}
