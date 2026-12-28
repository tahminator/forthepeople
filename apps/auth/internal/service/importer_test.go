package service

import (
	"slices"
	"testing"

	"github.com/tahminator/forthepeople/apps/auth/internal/domain"
)

func imported(app, email string, sub *string, isAdmin bool) domain.ImportedUser {
	return domain.ImportedUser{App: app, Email: email, GoogleSub: sub, IsAdmin: isAdmin}
}

func TestImportMergesAppsByEmail(t *testing.T) {
	members := newFakeMembers()
	importer := NewImporter(members, false)

	report, err := importer.Import(t.Context(), []domain.ImportedUser{
		imported("cal", "Ada@Example.com", new("sub-ada"), true),
		imported("fin", "ada@example.com", nil, false),
		imported("eml", "grace@example.com", nil, false),
	})
	if err != nil {
		t.Fatalf("Import: %v", err)
	}

	want := []string{
		"create Ada@Example.com",
		"give Ada@Example.com access to cal as admin",
		"give Ada@Example.com access to fin",
		"create grace@example.com",
		"give grace@example.com access to eml",
		"2 people, 0 conflicts",
	}
	if !slices.Equal(report, want) {
		t.Errorf("report = %q, want %q", report, want)
	}

	ada, err := members.FindByEmail(t.Context(), "ada@example.com")
	if err != nil {
		t.Fatalf("find ada: %v", err)
	}

	if ada.GoogleSub == nil || *ada.GoogleSub != "sub-ada" || ada.IsAdmin {
		t.Errorf("ada = %+v, want sub-ada and no global admin", ada.User)
	}

	again, err := importer.Import(t.Context(), []domain.ImportedUser{imported("cal", "ada@example.com", new("sub-ada"), true)})
	if err != nil || !slices.Equal(again, []string{"1 people, 0 conflicts"}) {
		t.Errorf("second import = %q, %v; want nothing to do", again, err)
	}
}

func TestImportNeverChangesAccessAuthAlreadyHas(t *testing.T) {
	existing := member("ada@example.com", false, allow("cal"))
	members := newFakeMembers(existing)

	report, err := NewImporter(members, false).Import(t.Context(), []domain.ImportedUser{
		imported("cal", "ada@example.com", existing.GoogleSub, true),
		imported("fin", "ada@example.com", existing.GoogleSub, true),
	})
	if err != nil {
		t.Fatalf("Import: %v", err)
	}

	if want := []string{"give ada@example.com access to fin as admin", "1 people, 0 conflicts"}; !slices.Equal(report, want) {
		t.Errorf("report = %q, want %q", report, want)
	}

	if got := members.byID[existing.ID].Access; !slices.Equal(got, []domain.Access{allow("cal"), admin("fin")}) {
		t.Errorf("access = %v, want cal left as it was and fin added", got)
	}
}

func TestImportReportsConflictsAndSkipsThem(t *testing.T) {
	existing := member("taken@example.com", false)
	members := newFakeMembers(existing)

	report, err := NewImporter(members, false).Import(t.Context(), []domain.ImportedUser{
		imported("cal", "two@example.com", new("sub-a"), false),
		imported("fin", "two@example.com", new("sub-b"), false),
		imported("cal", "one@example.com", new("sub-shared"), false),
		imported("eml", "other@example.com", new("sub-shared"), false),
		imported("cal", "taken@example.com", new("sub-new"), false),
	})
	if err == nil {
		t.Fatal("Import succeeded, want an error naming the skipped people")
	}

	conflicts := 0
	for _, line := range report {
		if len(line) > 9 && line[:9] == "conflict:" {
			conflicts++
		}
	}

	if conflicts != 4 {
		t.Errorf("report = %q, want 4 conflicts", report)
	}

	if len(members.byID) != 1 {
		t.Errorf("members = %d, want only the existing one", len(members.byID))
	}
}

func TestImportDryRunWritesNothing(t *testing.T) {
	members := newFakeMembers()

	report, err := NewImporter(members, true).Import(t.Context(), []domain.ImportedUser{imported("cal", "ada@example.com", nil, false)})
	if err != nil {
		t.Fatalf("Import: %v", err)
	}

	if len(members.byID) != 0 {
		t.Errorf("members = %v, want none", members.byID)
	}

	if !slices.Equal(report, []string{"create ada@example.com", "give ada@example.com access to cal", "1 people, 0 conflicts"}) {
		t.Errorf("report = %q", report)
	}
}
