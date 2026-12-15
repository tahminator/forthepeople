package oauth

import (
	"slices"
	"testing"

	"github.com/tahminator/eml/internal/domain"
)

func TestParseScopesNormalizesOrderAndDuplicates(t *testing.T) {
	scopes, err := ParseScopes("eml:draft  eml:read eml:draft")
	if err != nil {
		t.Fatalf("ParseScopes: %v", err)
	}

	if !slices.Equal(scopes, []domain.Scope{domain.ScopeRead, domain.ScopeDraft}) {
		t.Errorf("scopes = %v", scopes)
	}

	if FormatScopes(scopes) != "eml:read eml:draft" {
		t.Errorf("FormatScopes = %q", FormatScopes(scopes))
	}
}

func TestParseScopesRejectsUnknown(t *testing.T) {
	if _, err := ParseScopes("eml:read admin"); err == nil {
		t.Fatal("unknown scope accepted")
	}
}

func TestSubset(t *testing.T) {
	read := []domain.Scope{domain.ScopeRead}
	both := []domain.Scope{domain.ScopeRead, domain.ScopeDraft}

	if !Subset(read, both) || Subset(both, read) {
		t.Error("Subset gave the wrong answer")
	}
}
