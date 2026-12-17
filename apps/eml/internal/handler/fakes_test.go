package handler_test

import (
	"encoding/json"
	"net/http/httptest"
	"testing"
	"uuid"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/humatest"

	"github.com/tahminator/forthepeople/internal/session"
	"github.com/tahminator/forthepeople/internal/users"
)

const sessionToken = "token"

type registrar interface {
	Register(api huma.API)
}

func newAPI(t *testing.T, user users.User, handlers ...registrar) humatest.TestAPI {
	t.Helper()

	_, api := humatest.New(t)

	grp := huma.NewGroup(api, "/api")
	grp.UseMiddleware(func(ctx huma.Context, next func(huma.Context)) {
		next(session.WithSession(ctx, user, sessionToken))
	})

	for _, h := range handlers {
		h.Register(grp)
	}

	return api
}

func newUser() users.User {
	return users.User{ID: uuid.New(), Email: "ada@example.com"}
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()

	var out T

	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode %q: %v", rec.Body.String(), err)
	}

	return out
}
