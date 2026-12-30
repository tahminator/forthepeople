package settings

import (
	"path/filepath"
	"testing"
)

func TestStore(t *testing.T) {
	store := NewStore(filepath.Join(t.TempDir(), "spot", "settings.json"))

	empty, err := store.Load()
	if err != nil || empty != (Settings{}) {
		t.Fatalf("Load() before saving = %v, %v", empty, err)
	}

	want := Settings{ClientID: "abc"}

	if err := store.Save(want); err != nil {
		t.Fatal(err)
	}

	got, err := store.Load()
	if err != nil || got != want {
		t.Fatalf("Load() = %v, %v, want %v", got, err, want)
	}
}
