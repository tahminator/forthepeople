package oauth

import (
	"slices"
	"testing"

	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
)

func TestParseScopesNormalizesOrderAndDuplicates(t *testing.T) {
	scopes, err := ParseScopes("cal:write cal:draft  cal:read cal:draft cal:write")
	if err != nil {
		t.Fatalf("ParseScopes: %v", err)
	}

	if !slices.Equal(scopes, []domain.Scope{domain.ScopeRead, domain.ScopeDraft, domain.ScopeWrite}) {
		t.Errorf("scopes = %v", scopes)
	}

	if FormatScopes(scopes) != "cal:read cal:draft cal:write" {
		t.Errorf("FormatScopes = %q", FormatScopes(scopes))
	}
}

func TestParseScopesRejectsUnknown(t *testing.T) {
	if _, err := ParseScopes("cal:read admin"); err == nil {
		t.Fatal("unknown scope accepted")
	}
}

func TestSubset(t *testing.T) {
	read := []domain.Scope{domain.ScopeRead}
	readWrite := []domain.Scope{domain.ScopeRead, domain.ScopeWrite}
	readDraft := []domain.Scope{domain.ScopeRead, domain.ScopeDraft}
	all := []domain.Scope{domain.ScopeRead, domain.ScopeDraft, domain.ScopeWrite}

	if !Subset(read, all) || !Subset(readWrite, all) || Subset(all, read) || Subset(readWrite, readDraft) {
		t.Error("Subset gave the wrong answer")
	}
}
