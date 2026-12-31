package update

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
)

type fakeSource struct {
	version    string
	checkErr   error
	installErr error
	installed  int
}

func (f *fakeSource) Check(context.Context) (string, error) {
	return f.version, f.checkErr
}

func (f *fakeSource) Install(context.Context) error {
	f.installed++

	return f.installErr
}

func TestCheck(t *testing.T) {
	tests := map[string]struct {
		source    fakeSource
		supported bool
		want      State
		wantErr   bool
	}{
		"newer version":     {source: fakeSource{version: "2.1.0"}, supported: true, want: State{Status: StatusAvailable, Version: "2.1.0"}},
		"nothing newer":     {supported: true, want: State{Status: StatusUpToDate}},
		"check fails":       {source: fakeSource{checkErr: errors.New("offline")}, supported: true, wantErr: true},
		"build without key": {source: fakeSource{version: "2.1.0"}, want: State{Status: StatusUnsupported}},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := New(t.Context(), &test.source, test.supported).Check()

			if got != test.want || (err != nil) != test.wantErr {
				t.Fatalf("got %+v and %v, want %+v", got, err, test.want)
			}
		})
	}
}

func TestInstallNeedsAnAvailableVersion(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		source := &fakeSource{version: "2.1.0"}
		updates := New(t.Context(), source, true)

		updates.Install()
		synctest.Wait()

		if source.installed != 0 {
			t.Fatal("installed before any check")
		}
	})
}

func TestFailedInstallCanBeTriedAgain(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		source := &fakeSource{version: "2.1.0", installErr: errors.New("read-only folder")}
		updates := New(t.Context(), source, true)

		if _, err := updates.Check(); err != nil {
			t.Fatal(err)
		}

		updates.Install()
		synctest.Wait()

		if got := updates.State(); got != (State{Status: StatusInstallFailed, Version: "2.1.0"}) {
			t.Fatalf("got %+v after a failed install", got)
		}

		source.installErr = nil

		updates.Install()
		synctest.Wait()

		if got := updates.State(); got.Status != StatusInstalling || source.installed != 2 {
			t.Fatalf("got %+v after %d installs, want it to stay installing until spot restarts", got, source.installed)
		}
	})
}
