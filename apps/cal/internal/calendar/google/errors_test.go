package google

import (
	"errors"
	"fmt"
	"net/http"
	"testing"

	"golang.org/x/oauth2"
	"google.golang.org/api/googleapi"

	"github.com/tahminator/forthepeople/apps/cal/internal/calendar"
)

func apiError(code int, reason string) error {
	apiErr := &googleapi.Error{Code: code, Message: "fake"}
	if reason != "" {
		apiErr.Errors = []googleapi.ErrorItem{{Reason: reason}}
	}

	return fmt.Errorf("call: %w", apiErr)
}

func TestClassify(t *testing.T) {
	tests := []struct {
		name      string
		err       error
		wantRead  error
		wantWrite error
	}{
		{name: "invalid grant", err: fmt.Errorf("token: %w", &oauth2.RetrieveError{ErrorCode: "invalid_grant"}), wantRead: calendar.ErrReauthRequired, wantWrite: calendar.ErrReauthRequired},
		{name: "network", err: errors.New("connection refused"), wantRead: calendar.ErrUnavailable, wantWrite: calendar.ErrUnavailable},
		{name: "server error", err: apiError(http.StatusBadGateway, ""), wantRead: calendar.ErrUnavailable, wantWrite: calendar.ErrUnavailable},
		{name: "too many requests", err: apiError(http.StatusTooManyRequests, ""), wantRead: calendar.ErrUnavailable, wantWrite: calendar.ErrUnavailable},
		{name: "unauthorized", err: apiError(http.StatusUnauthorized, ""), wantRead: calendar.ErrReauthRequired, wantWrite: calendar.ErrReauthRequired},
		{name: "not found", err: apiError(http.StatusNotFound, "notFound"), wantRead: calendar.ErrNotFound, wantWrite: calendar.ErrNotFound},
		{name: "gone", err: apiError(http.StatusGone, "deleted"), wantRead: calendar.ErrNotFound, wantWrite: calendar.ErrNotFound},
		{name: "rate limited", err: apiError(http.StatusForbidden, "rateLimitExceeded"), wantRead: calendar.ErrUnavailable, wantWrite: calendar.ErrUnavailable},
		{name: "admin policy", err: apiError(http.StatusForbidden, "domainPolicy"), wantRead: calendar.ErrAdminPolicy, wantWrite: calendar.ErrAdminPolicy},
		{name: "missing scope", err: apiError(http.StatusForbidden, "insufficientPermissions"), wantRead: calendar.ErrReauthRequired, wantWrite: calendar.ErrReauthRequired},
		{name: "forbidden", err: apiError(http.StatusForbidden, "forbidden"), wantRead: calendar.ErrReauthRequired, wantWrite: calendar.ErrForbidden},
		{name: "bad request", err: apiError(http.StatusBadRequest, "invalid"), wantRead: calendar.ErrUnavailable, wantWrite: calendar.ErrUnavailable},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := classify(tt.err); !errors.Is(got, tt.wantRead) {
				t.Errorf("classify = %v, want %v", got, tt.wantRead)
			}

			if got := classifyWrite(tt.err); !errors.Is(got, tt.wantWrite) {
				t.Errorf("classifyWrite = %v, want %v", got, tt.wantWrite)
			}
		})
	}
}
