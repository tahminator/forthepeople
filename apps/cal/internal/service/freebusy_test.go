package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/users"
)

func TestNormalizeEmailsDedupesAndLowercases(t *testing.T) {
	got, err := normalizeEmails([]string{"Ada@Example.com", " ada@example.com ", "Grace <grace@example.com>"})
	if err != nil {
		t.Fatalf("normalizeEmails: %v", err)
	}

	if len(got) != 2 || got[0] != "ada@example.com" || got[1] != "grace@example.com" {
		t.Fatalf("normalizeEmails = %v", got)
	}
}

func TestNormalizeEmailsRejectsInvalidAndTooMany(t *testing.T) {
	if _, err := normalizeEmails([]string{"not an email"}); !errors.Is(err, errs.ErrInvalid) {
		t.Fatalf("invalid email error = %v", err)
	}

	many := make([]string, 0, maxFreeBusyEmails+1)
	for i := range maxFreeBusyEmails + 1 {
		many = append(many, string(rune('a'+i))+"@example.com")
	}

	if _, err := normalizeEmails(many); !errors.Is(err, errs.ErrInvalid) {
		t.Fatalf("too many emails error = %v", err)
	}
}

func TestFreeBusyLookupRejectsBadRanges(t *testing.T) {
	service := NewFreeBusyService(nil, nil, nil)
	from := time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC)

	for _, to := range []time.Time{from, from.Add(-time.Hour), from.Add(63 * 24 * time.Hour)} {
		if _, err := service.Lookup(context.Background(), users.User{}, []string{"ada@example.com"}, from, to); !errors.Is(err, errs.ErrInvalid) {
			t.Fatalf("Lookup(%v) error = %v", to, err)
		}
	}
}
