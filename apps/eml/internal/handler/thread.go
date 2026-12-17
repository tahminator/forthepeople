package handler

import (
	"context"
	"math"
	"net/http"
	"uuid"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/service"
	"github.com/tahminator/forthepeople/internal/httpkit"
	"github.com/tahminator/forthepeople/internal/users"
)

type ThreadHandler struct {
	messages *service.MessageService
	sync     *service.SyncService
}

func NewThreadHandler(messages *service.MessageService, sync *service.SyncService) *ThreadHandler {
	return &ThreadHandler{messages: messages, sync: sync}
}

func (h *ThreadHandler) Register(api huma.API) {
	tags := []string{"mail"}

	huma.Register(api, huma.Operation{
		OperationID: "list-threads",
		Method:      http.MethodGet,
		Path:        "/threads",
		Summary:     "Threads in a folder of one mailbox or all of them, newest first, optionally searched and filtered",
		Tags:        tags,
		Security:    httpkit.CookieAuth,
	}, h.list)

	huma.Register(api, huma.Operation{
		OperationID: "get-thread",
		Method:      http.MethodGet,
		Path:        "/threads/{threadId}",
		Summary:     "Every message in a thread, oldest first",
		Tags:        tags,
		Security:    httpkit.CookieAuth,
	}, h.get)

	huma.Register(api, huma.Operation{
		OperationID:   "update-thread",
		Method:        http.MethodPatch,
		Path:          "/threads/{threadId}",
		Summary:       "Mark a thread read or unread, starred or not",
		Tags:          tags,
		Security:      httpkit.CookieAuth,
		DefaultStatus: http.StatusNoContent,
	}, h.update)

	huma.Register(api, huma.Operation{
		OperationID:   "move-thread",
		Method:        http.MethodPost,
		Path:          "/threads/{threadId}/move",
		Summary:       "Archive, trash, mark as spam, or move a thread back to the inbox",
		Tags:          tags,
		Security:      httpkit.CookieAuth,
		DefaultStatus: http.StatusNoContent,
	}, h.move)

	huma.Register(api, huma.Operation{
		OperationID:   "delete-thread",
		Method:        http.MethodDelete,
		Path:          "/threads/{threadId}",
		Summary:       "Delete a thread in Trash or Spam forever",
		Tags:          tags,
		Security:      httpkit.CookieAuth,
		DefaultStatus: http.StatusNoContent,
	}, h.remove)

	huma.Register(api, huma.Operation{
		OperationID: "get-message-body",
		Method:      http.MethodGet,
		Path:        "/messages/{messageId}/body",
		Summary:     "A message's sanitized body and attachments, fetched from the mail server",
		Tags:        tags,
		Security:    httpkit.CookieAuth,
	}, h.body)

	huma.Register(api, huma.Operation{
		OperationID:   "allow-sender-images",
		Method:        http.MethodPost,
		Path:          "/image-senders",
		Summary:       "Always load remote images from this sender",
		Tags:          tags,
		Security:      httpkit.CookieAuth,
		DefaultStatus: http.StatusNoContent,
	}, h.allowImages)

	huma.Register(api, huma.Operation{
		OperationID: "sync-mail",
		Method:      http.MethodPost,
		Path:        "/sync",
		Summary:     "Fetch new mail now for one mailbox or all of them; each mailbox has a short cooldown",
		Tags:        tags,
		Security:    httpkit.CookieAuth,
	}, h.syncNow)

	huma.Register(api, huma.Operation{
		OperationID: "get-unread-counts",
		Method:      http.MethodGet,
		Path:        "/unread-counts",
		Summary:     "Unread inbox threads per mailbox and in total",
		Tags:        tags,
		Security:    httpkit.CookieAuth,
	}, h.unreadCounts)

	h.registerRaw(api, tags)
}

func (h *ThreadHandler) list(ctx context.Context, input *ListThreadsInput) (*CursorPageOutput[ThreadSummary], error) {
	mailboxID, err := parseScope(input.Mailbox)
	if err != nil {
		return nil, err
	}

	page, err := h.messages.ListThreads(ctx, users.Current(ctx), service.ThreadListRequest{
		MailboxID:   mailboxID,
		Role:        domain.FolderRole(input.Folder),
		Query:       input.Q,
		Unread:      input.Unread,
		Starred:     input.Starred,
		Important:   input.Important,
		Attachments: input.Attachments,
		Cursor:      input.Cursor,
	})
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &CursorPageOutput[ThreadSummary]{Body: CursorPage[ThreadSummary]{
		Items:      httpkit.MapItems(page.Items, newThreadSummary),
		NextCursor: page.NextCursor,
	}}, nil
}

func (h *ThreadHandler) get(ctx context.Context, input *ThreadPathInput) (*ThreadOutput, error) {
	id, err := httpkit.ParseID(input.ThreadID)
	if err != nil {
		return nil, err
	}

	thread, err := h.messages.Thread(ctx, users.Current(ctx), id)
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &ThreadOutput{Body: newThread(thread)}, nil
}

func (h *ThreadHandler) update(ctx context.Context, input *UpdateThreadInput) (*struct{}, error) {
	id, err := httpkit.ParseID(input.ThreadID)
	if err != nil {
		return nil, err
	}

	change := domain.ThreadChange{Read: input.Body.Read, Starred: input.Body.Starred}

	if err := h.messages.UpdateThread(ctx, users.Current(ctx), id, change); err != nil {
		return nil, problem(ctx, err)
	}

	return &struct{}{}, nil
}

func (h *ThreadHandler) move(ctx context.Context, input *MoveThreadInput) (*struct{}, error) {
	id, err := httpkit.ParseID(input.ThreadID)
	if err != nil {
		return nil, err
	}

	role := domain.FolderRole(input.Body.To)

	if err := h.messages.UpdateThread(ctx, users.Current(ctx), id, domain.ThreadChange{MoveTo: &role}); err != nil {
		return nil, problem(ctx, err)
	}

	return &struct{}{}, nil
}

func (h *ThreadHandler) remove(ctx context.Context, input *ThreadPathInput) (*struct{}, error) {
	id, err := httpkit.ParseID(input.ThreadID)
	if err != nil {
		return nil, err
	}

	if err := h.messages.DeleteThread(ctx, users.Current(ctx), id); err != nil {
		return nil, problem(ctx, err)
	}

	return &struct{}{}, nil
}

func (h *ThreadHandler) body(ctx context.Context, input *MessageBodyInput) (*MessageBodyOutput, error) {
	id, err := httpkit.ParseID(input.MessageID)
	if err != nil {
		return nil, err
	}

	body, err := h.messages.Body(ctx, users.Current(ctx), id, input.Images)
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &MessageBodyOutput{Body: newMessageBody(body)}, nil
}

func (h *ThreadHandler) allowImages(ctx context.Context, input *AllowImagesInput) (*struct{}, error) {
	if err := h.messages.AllowImages(ctx, users.Current(ctx), input.Body.Email); err != nil {
		return nil, problem(ctx, err)
	}

	return &struct{}{}, nil
}

func (h *ThreadHandler) syncNow(ctx context.Context, input *SyncInput) (*SyncOutput, error) {
	mailboxID, err := parseScope(input.Mailbox)
	if err != nil {
		return nil, err
	}

	results, err := h.sync.SyncNow(ctx, users.Current(ctx), mailboxID)
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &SyncOutput{Body: SyncResult{Mailboxes: httpkit.MapItems(results, newMailboxSync)}}, nil
}

func (h *ThreadHandler) unreadCounts(ctx context.Context, _ *struct{}) (*UnreadCountsOutput, error) {
	counts, err := h.messages.UnreadCounts(ctx, users.Current(ctx))
	if err != nil {
		return nil, problem(ctx, err)
	}

	total := 0

	for _, count := range counts {
		total += count.Threads
	}

	return &UnreadCountsOutput{Body: UnreadCounts{
		Total: total,
		Mailboxes: httpkit.MapItems(counts, func(count domain.UnreadCount) UnreadCount {
			return UnreadCount{MailboxID: count.MailboxID, Threads: count.Threads}
		}),
	}}, nil
}

func newMailboxSync(result service.MailboxSyncResult) MailboxSync {
	return MailboxSync{
		MailboxID:         result.MailboxID,
		Outcome:           string(result.Outcome),
		RetryAfterSeconds: int(math.Ceil(result.RetryAfter.Seconds())),
	}
}

func parseScope(raw string) (*uuid.UUID, error) {
	if raw == "" || raw == "all" {
		return nil, nil
	}

	id, err := uuid.Parse(raw)
	if err != nil {
		return nil, huma.Error422UnprocessableEntity("mailbox must be a mailbox ID or all")
	}

	return &id, nil
}

func deref[T any](value *T) T {
	if value == nil {
		var zero T

		return zero
	}

	return *value
}
