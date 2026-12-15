package main

import (
	"context"
	"errors"
	"testing"
	"uuid"

	"github.com/tahminator/eml/internal/domain"
	"github.com/tahminator/eml/internal/mcpserver"
	"github.com/tahminator/eml/internal/service"
)

var errFake = errors.New("fake service error")

type fakeServices struct {
	calls   []string
	request service.ThreadListRequest
	start   service.DraftStart
	version int
}

func (f *fakeServices) ListThreads(_ context.Context, _ domain.User, request service.ThreadListRequest) (service.ThreadPage, error) {
	f.calls = append(f.calls, "list")
	f.request = request

	return service.ThreadPage{}, errFake
}

func (f *fakeServices) Thread(context.Context, domain.User, uuid.UUID) (domain.ThreadDetail, error) {
	f.calls = append(f.calls, "thread")

	return domain.ThreadDetail{}, errFake
}

func (f *fakeServices) Body(context.Context, domain.User, uuid.UUID, bool) (domain.MessageBody, error) {
	f.calls = append(f.calls, "body")

	return domain.MessageBody{}, errFake
}

func (f *fakeServices) UnreadCounts(context.Context, domain.User) ([]domain.UnreadCount, error) {
	f.calls = append(f.calls, "unread")

	return nil, errFake
}

func (f *fakeServices) Create(_ context.Context, _ domain.User, start service.DraftStart) (domain.DraftDetail, error) {
	f.calls = append(f.calls, "create")
	f.start = start

	return domain.DraftDetail{}, errFake
}

func (f *fakeServices) Get(context.Context, domain.User, uuid.UUID) (domain.DraftDetail, error) {
	f.calls = append(f.calls, "get")

	return domain.DraftDetail{}, errFake
}

func (f *fakeServices) Save(_ context.Context, _ domain.User, _ uuid.UUID, version int, _ domain.DraftContent) (domain.DraftDetail, error) {
	f.calls = append(f.calls, "save")
	f.version = version

	return domain.DraftDetail{}, errFake
}

func TestMCPAdaptersForwardToTheServices(t *testing.T) {
	fake := &fakeServices{}
	messages := newMCPMessages(fake)
	drafts := newMCPDrafts(fake)
	user := domain.User{ID: uuid.New()}
	mailboxID := uuid.New()

	errs := []error{}

	_, err := messages.SearchThreads(t.Context(), user, mcpserver.SearchRequest{MailboxID: &mailboxID, Query: "from:\"a\"", Unread: true})
	errs = append(errs, err)
	_, err = messages.Thread(t.Context(), user, uuid.New())
	errs = append(errs, err)
	_, err = messages.Body(t.Context(), user, uuid.New(), false)
	errs = append(errs, err)
	_, err = messages.UnreadCounts(t.Context(), user)
	errs = append(errs, err)
	_, err = drafts.NewDraft(t.Context(), user, &mailboxID)
	errs = append(errs, err)
	_, err = drafts.GetDraft(t.Context(), user, uuid.New())
	errs = append(errs, err)
	_, err = drafts.SaveDraft(t.Context(), user, uuid.New(), 7, domain.DraftContent{})
	errs = append(errs, err)

	for i, err := range errs {
		if !errors.Is(err, errFake) {
			t.Errorf("call %d = %v, want the service's error", i, err)
		}
	}

	want := []string{"list", "thread", "body", "unread", "create", "get", "save"}
	if len(fake.calls) != len(want) {
		t.Fatalf("calls = %v, want %v", fake.calls, want)
	}

	for i := range want {
		if fake.calls[i] != want[i] {
			t.Errorf("calls = %v, want %v", fake.calls, want)
		}
	}

	if fake.request.MailboxID == nil || *fake.request.MailboxID != mailboxID || fake.request.Query != "from:\"a\"" || !fake.request.Unread {
		t.Errorf("list request = %+v", fake.request)
	}

	if fake.start.Mode != domain.DraftModeNew || fake.start.MailboxID == nil || *fake.start.MailboxID != mailboxID {
		t.Errorf("draft start = %+v", fake.start)
	}

	if fake.version != 7 {
		t.Errorf("save version = %d, want 7", fake.version)
	}
}
