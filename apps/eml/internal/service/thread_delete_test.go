package service

import (
	"context"
	"errors"
	"testing"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/mail"
	"github.com/tahminator/forthepeople/internal/errs"
)

func trashThread(f *threadFixture) {
	for i := range f.threads.threadMsgs {
		f.threads.threadMsgs[i].Locations = []domain.MessageLocation{{FolderExternalID: "Trash", Role: domain.FolderRoleTrash}}
	}
}

func TestDeleteThreadRemovesFromProviderThenRows(t *testing.T) {
	f := newThreadFixture(t)
	trashThread(f)

	requireNoError(t, f.service.DeleteThread(context.Background(), f.user, f.threadID))

	if len(f.provider.deleted) != 1 || len(f.provider.deleted[0]) != 2 {
		t.Fatalf("provider deletes: %+v", f.provider.deleted)
	}

	if len(f.store.deleted) != 2 {
		t.Errorf("rows deleted: %v", f.store.deleted)
	}
}

func TestDeleteThreadOnlyFromTrashOrSpam(t *testing.T) {
	f := newThreadFixture(t)

	err := f.service.DeleteThread(context.Background(), f.user, f.threadID)
	if !errors.Is(err, errs.ErrInvalid) {
		t.Fatalf("got %v, want invalid", err)
	}

	if len(f.provider.deleted) != 0 || len(f.store.deleted) != 0 {
		t.Error("an inbox thread must not be deleted")
	}
}

func TestDeleteThreadMissingScopeKeepsTheMailboxHealthy(t *testing.T) {
	f := newThreadFixture(t)
	trashThread(f)

	f.provider.deleteErr = mail.ErrScopeMissing

	err := f.service.DeleteThread(context.Background(), f.user, f.threadID)
	if !errors.Is(err, ErrDeleteScope) {
		t.Fatalf("got %v, want delete scope", err)
	}

	if len(f.mailboxes.results) != 0 {
		t.Errorf("a missing scope must not mark the mailbox: %+v", f.mailboxes.results)
	}

	if len(f.store.deleted) != 0 {
		t.Error("rows must stay when the provider refuses")
	}
}
