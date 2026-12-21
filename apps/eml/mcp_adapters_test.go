package main

import (
	"context"
	"errors"
	"slices"
	"testing"
	"uuid"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/mcpserver"
	"github.com/tahminator/forthepeople/apps/eml/internal/service"
	"github.com/tahminator/forthepeople/internal/users"
)

var errFake = errors.New("fake service error")

type fakeServices struct {
	calls   []string
	request service.ThreadListRequest
	start   service.DraftStart
	version int
	sent    service.SendResult
	change  domain.ThreadChange
	upload  service.NewAttachment
	cursor  string
}

func (f *fakeServices) ListThreads(_ context.Context, _ users.User, request service.ThreadListRequest) (service.ThreadPage, error) {
	f.calls = append(f.calls, "list")
	f.request = request

	return service.ThreadPage{}, errFake
}

func (f *fakeServices) Thread(context.Context, users.User, uuid.UUID) (domain.ThreadDetail, error) {
	f.calls = append(f.calls, "thread")

	return domain.ThreadDetail{}, errFake
}

func (f *fakeServices) Body(context.Context, users.User, uuid.UUID, bool) (domain.MessageBody, error) {
	f.calls = append(f.calls, "body")

	return domain.MessageBody{}, errFake
}

func (f *fakeServices) UnreadCounts(context.Context, users.User) ([]domain.UnreadCount, error) {
	f.calls = append(f.calls, "unread")

	return nil, errFake
}

func (f *fakeServices) Create(_ context.Context, _ users.User, start service.DraftStart) (domain.DraftDetail, error) {
	f.calls = append(f.calls, "create")
	f.start = start

	return domain.DraftDetail{}, errFake
}

func (f *fakeServices) Get(context.Context, users.User, uuid.UUID) (domain.DraftDetail, error) {
	f.calls = append(f.calls, "get")

	return domain.DraftDetail{}, errFake
}

func (f *fakeServices) Save(_ context.Context, _ users.User, _ uuid.UUID, version int, _ domain.DraftContent) (domain.DraftDetail, error) {
	f.calls = append(f.calls, "save")
	f.version = version

	return domain.DraftDetail{}, errFake
}

func (f *fakeServices) Send(context.Context, users.User, uuid.UUID) (service.SendResult, error) {
	f.calls = append(f.calls, "send")

	return f.sent, nil
}

func (f *fakeServices) Delete(context.Context, users.User, uuid.UUID) error {
	f.calls = append(f.calls, "delete")

	return errFake
}

func (f *fakeServices) Attachment(context.Context, users.User, uuid.UUID, uuid.UUID) (service.AttachmentContent, error) {
	f.calls = append(f.calls, "attachment")

	return service.AttachmentContent{Attachment: domain.Attachment{Filename: "a.pdf"}, Data: []byte("pdf")}, nil
}

func (f *fakeServices) UpdateThread(_ context.Context, _ users.User, _ uuid.UUID, change domain.ThreadChange) error {
	f.calls = append(f.calls, "update")
	f.change = change

	return errFake
}

func (f *fakeServices) List(_ context.Context, _ users.User, _ *uuid.UUID, cursor string) (service.DraftPage, error) {
	f.calls = append(f.calls, "drafts")
	f.cursor = cursor

	return service.DraftPage{}, errFake
}

func (f *fakeServices) AddAttachment(_ context.Context, _ users.User, _ uuid.UUID, attachment service.NewAttachment) (domain.DraftAttachment, error) {
	f.calls = append(f.calls, "attach")
	f.upload = attachment

	return domain.DraftAttachment{}, errFake
}

func (f *fakeServices) RemoveAttachment(context.Context, users.User, uuid.UUID, uuid.UUID) error {
	f.calls = append(f.calls, "detach")

	return errFake
}

func TestMCPSenderAdapterForwardsToTheDraftService(t *testing.T) {
	threadID := uuid.New()
	fake := &fakeServices{sent: service.SendResult{MailboxID: uuid.New(), ThreadID: &threadID}}
	drafts := newMCPDrafts(fake)
	user := users.User{ID: uuid.New()}
	messageID := uuid.New()

	if _, err := drafts.StartDraft(t.Context(), user, nil, domain.DraftModeReplyAll, &messageID); !errors.Is(err, errFake) {
		t.Errorf("start = %v, want the service's error", err)
	}

	if fake.start.Mode != domain.DraftModeReplyAll || fake.start.MailboxID != nil || fake.start.MessageID == nil || *fake.start.MessageID != messageID {
		t.Errorf("draft start = %+v", fake.start)
	}

	result, err := drafts.SendDraft(t.Context(), user, uuid.New())
	if err != nil || result.MailboxID != fake.sent.MailboxID || result.ThreadID == nil || *result.ThreadID != threadID {
		t.Errorf("send = %+v, %v", result, err)
	}

	if err := drafts.DeleteDraft(t.Context(), user, uuid.New()); !errors.Is(err, errFake) {
		t.Errorf("delete = %v, want the service's error", err)
	}

	if want := []string{"create", "send", "delete"}; !slices.Equal(fake.calls, want) {
		t.Errorf("calls = %v, want %v", fake.calls, want)
	}
}

func TestMCPAdaptersForwardToTheServices(t *testing.T) {
	fake := &fakeServices{}
	messages := newMCPMessages(fake)
	drafts := newMCPDrafts(fake)
	user := users.User{ID: uuid.New()}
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
	_, err = drafts.StartDraft(t.Context(), user, &mailboxID, domain.DraftModeNew, nil)
	errs = append(errs, err)
	_, err = drafts.GetDraft(t.Context(), user, uuid.New())
	errs = append(errs, err)
	_, err = drafts.SaveDraft(t.Context(), user, uuid.New(), 7, domain.DraftContent{})
	errs = append(errs, err)
	err = messages.UpdateThread(t.Context(), user, uuid.New(), domain.ThreadChange{Starred: new(true)})
	errs = append(errs, err)
	_, err = drafts.ListDrafts(t.Context(), user, nil, "next")
	errs = append(errs, err)
	_, err = drafts.AddAttachment(t.Context(), user, uuid.New(), mcpserver.NewAttachment{Filename: "notes.txt", MIMEType: "text/plain", Content: []byte("hi")})
	errs = append(errs, err)
	err = drafts.RemoveAttachment(t.Context(), user, uuid.New(), uuid.New())
	errs = append(errs, err)

	for i, err := range errs {
		if !errors.Is(err, errFake) {
			t.Errorf("call %d = %v, want the service's error", i, err)
		}
	}

	want := []string{"list", "thread", "body", "unread", "create", "get", "save", "update", "drafts", "attach", "detach"}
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

	if fake.change.Starred == nil || !*fake.change.Starred || fake.cursor != "next" {
		t.Errorf("change = %+v, cursor = %q", fake.change, fake.cursor)
	}

	if fake.upload.Filename != "notes.txt" || fake.upload.MIMEType != "text/plain" || string(fake.upload.Content) != "hi" {
		t.Errorf("upload = %+v", fake.upload)
	}

	content, err := messages.Attachment(t.Context(), user, uuid.New(), uuid.New())
	if err != nil || content.Attachment.Filename != "a.pdf" || string(content.Data) != "pdf" {
		t.Errorf("attachment = %+v, %v", content, err)
	}
}
