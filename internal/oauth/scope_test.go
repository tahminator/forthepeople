package oauth

import (
	"slices"
	"testing"
)

var testScopes = Scopes{"x:read", "x:draft", "x:write"}

func TestParseScopesNormalizesOrderAndDuplicates(t *testing.T) {
	scopes, err := testScopes.Parse("x:write x:draft  x:read x:draft x:write")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}

	if !slices.Equal(scopes, []Scope{"x:read", "x:draft", "x:write"}) {
		t.Errorf("scopes = %v", scopes)
	}

	if testScopes.Format(scopes) != "x:read x:draft x:write" {
		t.Errorf("Format = %q", testScopes.Format(scopes))
	}
}

func TestParseScopesRejectsUnknown(t *testing.T) {
	if _, err := testScopes.Parse("x:read admin"); err == nil {
		t.Fatal("unknown scope accepted")
	}
}

func TestSubset(t *testing.T) {
	read := []Scope{"x:read"}
	readWrite := []Scope{"x:read", "x:write"}
	readDraft := []Scope{"x:read", "x:draft"}
	all := []Scope{"x:read", "x:draft", "x:write"}

	if !Subset(read, all) || !Subset(readWrite, all) || Subset(all, read) || Subset(readWrite, readDraft) {
		t.Error("Subset gave the wrong answer")
	}
}
