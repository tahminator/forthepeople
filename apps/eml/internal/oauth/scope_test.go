package oauth

import (
	"slices"
	"testing"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
)

func TestParseScopesNormalizesOrderAndDuplicates(t *testing.T) {
	scopes, err := ParseScopes("eml:send eml:draft  eml:read eml:draft eml:send")
	if err != nil {
		t.Fatalf("ParseScopes: %v", err)
	}

	if !slices.Equal(scopes, []domain.Scope{domain.ScopeRead, domain.ScopeDraft, domain.ScopeSend}) {
		t.Errorf("scopes = %v", scopes)
	}

	if FormatScopes(scopes) != "eml:read eml:draft eml:send" {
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
	readSend := []domain.Scope{domain.ScopeRead, domain.ScopeSend}
	readDraft := []domain.Scope{domain.ScopeRead, domain.ScopeDraft}
	all := []domain.Scope{domain.ScopeRead, domain.ScopeDraft, domain.ScopeSend}

	if !Subset(read, all) || !Subset(readSend, all) || Subset(all, read) || Subset(readSend, readDraft) {
		t.Error("Subset gave the wrong answer")
	}
}
