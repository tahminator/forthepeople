package google

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"golang.org/x/oauth2"
	"google.golang.org/api/googleapi"

	"github.com/tahminator/forthepeople/apps/cal/internal/calendar"
)

func apiReasons(apiErr *googleapi.Error) []string {
	reasons := make([]string, 0, len(apiErr.Errors))

	for _, item := range apiErr.Errors {
		if item.Reason != "" {
			reasons = append(reasons, item.Reason)
		}
	}

	return reasons
}

func isTransientReason(reason string) bool {
	switch reason {
	case "rateLimitExceeded",
		"userRateLimitExceeded",
		"dailyLimitExceeded",
		"quotaExceeded",
		"sharingRateLimitExceeded",
		"concurrentLimitExceeded",
		"backendError",
		"accessNotConfigured":
		return true
	}

	return false
}

func isRetryableReason(reason string) bool {
	switch reason {
	case "rateLimitExceeded",
		"userRateLimitExceeded",
		"concurrentLimitExceeded",
		"backendError":
		return true
	}

	return false
}

func isRetryable(err error) bool {
	var apiErr *googleapi.Error
	if !errors.As(err, &apiErr) {
		return false
	}

	if apiErr.Code == http.StatusTooManyRequests || apiErr.Code >= http.StatusInternalServerError {
		return true
	}

	if apiErr.Code != http.StatusForbidden {
		return false
	}

	for _, reason := range apiReasons(apiErr) {
		if isRetryableReason(reason) {
			return true
		}
	}

	return false
}

func apiStatus(err error) int {
	var apiErr *googleapi.Error
	if errors.As(err, &apiErr) {
		return apiErr.Code
	}

	return 0
}

func isMissing(err error) bool {
	status := apiStatus(err)

	return status == http.StatusNotFound || status == http.StatusGone
}

func formatGoogleError(sentinel error, apiErr *googleapi.Error) error {
	reasons := apiReasons(apiErr)
	detail := strings.TrimSpace(apiErr.Message)

	switch {
	case len(reasons) > 0 && detail != "":
		return fmt.Errorf("%w: google calendar answered HTTP %d (%s): %s", sentinel, apiErr.Code, strings.Join(reasons, ","), detail)
	case len(reasons) > 0:
		return fmt.Errorf("%w: google calendar answered HTTP %d (%s)", sentinel, apiErr.Code, strings.Join(reasons, ","))
	case detail != "":
		return fmt.Errorf("%w: google calendar answered HTTP %d: %s", sentinel, apiErr.Code, detail)
	default:
		return fmt.Errorf("%w: google calendar answered HTTP %d", sentinel, apiErr.Code)
	}
}

func classify(err error) error {
	return classifyAs(err, calendar.ErrReauthRequired)
}

func classifyWrite(err error) error {
	return classifyAs(err, calendar.ErrForbidden)
}

func classifyAs(err, forbidden error) error {
	var retrieveErr *oauth2.RetrieveError

	if errors.As(err, &retrieveErr) && retrieveErr.ErrorCode == "invalid_grant" {
		return fmt.Errorf("%w: google revoked cal's access", calendar.ErrReauthRequired)
	}

	var apiErr *googleapi.Error

	if !errors.As(err, &apiErr) {
		return fmt.Errorf("%w: google calendar: %w", calendar.ErrUnavailable, err)
	}

	switch {
	case apiErr.Code == http.StatusTooManyRequests || apiErr.Code >= http.StatusInternalServerError:
		return formatGoogleError(calendar.ErrUnavailable, apiErr)
	case apiErr.Code == http.StatusUnauthorized:
		return formatGoogleError(calendar.ErrReauthRequired, apiErr)
	case apiErr.Code == http.StatusNotFound || apiErr.Code == http.StatusGone:
		return formatGoogleError(calendar.ErrNotFound, apiErr)
	case apiErr.Code == http.StatusForbidden:
		return formatGoogleError(forbiddenSentinel(apiReasons(apiErr), forbidden), apiErr)
	}

	return formatGoogleError(calendar.ErrUnavailable, apiErr)
}

func forbiddenSentinel(reasons []string, fallback error) error {
	for _, reason := range reasons {
		switch {
		case isTransientReason(reason):
			return calendar.ErrUnavailable
		case reason == "domainPolicy":
			return calendar.ErrAdminPolicy
		case reason == "insufficientPermissions":
			return calendar.ErrReauthRequired
		}
	}

	return fallback
}
