package handler_test

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"testing"
	"uuid"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/humatest"

	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
	"github.com/tahminator/forthepeople/apps/cal/internal/handler"
	"github.com/tahminator/forthepeople/apps/cal/internal/repository"
)

const sessionToken = "token"

type registrar interface {
	Register(api huma.API)
}

func newAPI(t *testing.T, user domain.User, handlers ...registrar) humatest.TestAPI {
	t.Helper()

	_, api := humatest.New(t)

	grp := huma.NewGroup(api, "/api")
	grp.UseMiddleware(func(ctx huma.Context, next func(huma.Context)) {
		next(handler.WithSession(ctx, user, sessionToken))
	})

	for _, h := range handlers {
		h.Register(grp)
	}

	return api
}

func newUser() domain.User {
	return domain.User{ID: uuid.New(), Email: "ada@example.com"}
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()

	var out T

	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode %q: %v", rec.Body.String(), err)
	}

	return out
}

type fakeSessions struct {
	repository.SessionRepository
	delete func(ctx context.Context, tokenHash []byte) error
}

func (f *fakeSessions) Delete(ctx context.Context, tokenHash []byte) error {
	return f.delete(ctx, tokenHash)
}

type fakePinger struct {
	err error
}

func (f fakePinger) Ping(context.Context) error {
	return f.err
}

type noRevoker struct{}

func (noRevoker) RevokeAll(context.Context, uuid.UUID) error {
	return nil
}
