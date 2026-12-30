package mcpserver_test

import (
	"encoding/base64"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/mcpserver"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/oauth"
)

var draftScopes = []oauth.Scope{domain.ScopeRead, domain.ScopeDraft}

func TestGetThreadCanReturnHTMLAndAttachmentIDs(t *testing.T) {
	messageID, attachmentID := uuid.New(), uuid.New()
	bodyHTML := "<p>Hello <b>there</b></p>"
	data := &fakeData{
		thread: domain.ThreadDetail{ID: uuid.New(), MailboxID: uuid.New(), Messages: []domain.ThreadMessage{{
			Message:     domain.Message{ID: messageID, FromEmail: "a@example.test", ReceivedAt: time.Now()},
			Attachments: []domain.Attachment{{ID: attachmentID, Filename: "logo.png", MIMEType: "image/png", IsInline: true}},
		}}},
		bodies: map[uuid.UUID]domain.MessageBody{messageID: {HTML: &bodyHTML}},
	}
	server, _ := newServer(t, []oauth.Scope{domain.ScopeRead}, data, refusingLimiter{})

	message := structured(t, callTool(t, server, "get_thread", map[string]any{"thread_id": uuid.New().String(), "format": "html"}))["messages"].([]any)[0].(map[string]any)

	if message["body_html"] != bodyHTML || message["body"] != "Hello there" {
		t.Errorf("message = %v", message)
	}

	attachment := message["attachments"].([]any)[0].(map[string]any)
	if attachment["id"] != attachmentID.String() || attachment["inline"] != true {
		t.Errorf("attachment = %v", attachment)
	}

	if result := callTool(t, server, "get_thread", map[string]any{"thread_id": uuid.New().String(), "format": "pdf"}); result["isError"] != true {
		t.Errorf("accepted a bad format: %v", result)
	}
}

func TestGetAttachment(t *testing.T) {
	text, image, pdf, huge := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	data := &fakeData{files: map[uuid.UUID]mcpserver.AttachmentContent{
		text:  {Attachment: domain.Attachment{ID: text, Filename: "notes.csv", MIMEType: "text/csv; charset=utf-8"}, Data: []byte("a,b\n1,2")},
		image: {Attachment: domain.Attachment{ID: image, Filename: "photo.png", MIMEType: "image/png"}, Data: []byte("png-bytes")},
		pdf:   {Attachment: domain.Attachment{ID: pdf, Filename: "report.pdf", MIMEType: "application/pdf"}, Data: []byte("%PDF-1.7")},
		huge:  {Attachment: domain.Attachment{ID: huge, Filename: "big.zip", MIMEType: "application/zip"}, Data: make([]byte, 11<<20)},
	}}
	server, _ := newServer(t, []oauth.Scope{domain.ScopeRead}, data, refusingLimiter{})
	messageID := uuid.New().String()

	get := func(id uuid.UUID) map[string]any {
		return callTool(t, server, "get_attachment", map[string]any{"message_id": messageID, "attachment_id": id.String()})
	}

	if output := structured(t, get(text)); output["content"] != "text" || output["text"] != "a,b\n1,2" || output["type"] != "text/csv" || output["untrusted_content_notice"] == nil {
		t.Errorf("text = %v", output)
	}

	result := get(image)
	if output := structured(t, result); output["content"] != "image" {
		t.Errorf("image = %v", output)
	}

	content := result["content"].([]any)
	if len(content) != 2 || content[1].(map[string]any)["type"] != "image" || content[1].(map[string]any)["data"] != base64.StdEncoding.EncodeToString([]byte("png-bytes")) {
		t.Errorf("image content = %v", content)
	}

	result = get(pdf)
	resource := result["content"].([]any)[1].(map[string]any)
	inner := resource["resource"].(map[string]any)

	if resource["type"] != "resource" || inner["mimeType"] != "application/pdf" || inner["blob"] != base64.StdEncoding.EncodeToString([]byte("%PDF-1.7")) || !strings.HasPrefix(inner["uri"].(string), publicURL+"/api/messages/") {
		t.Errorf("pdf content = %v", resource)
	}

	result = get(huge)
	if output := structured(t, result); output["content"] != "too_large" || len(result["content"].([]any)) != 1 {
		t.Errorf("huge = %v", output)
	}

	if result := get(uuid.New()); result["isError"] != true {
		t.Errorf("missing attachment = %v", result)
	}
}

func TestCreateReplyDraftKeepsQuoteAndAcceptsHTML(t *testing.T) {
	messageID := uuid.New()
	data := &fakeData{draft: domain.DraftDetail{Draft: domain.Draft{
		ID: uuid.New(), MailboxID: uuid.New(), Version: 1, Mode: domain.DraftModeReply,
		To: []domain.Address{{Email: "ann@example.test"}}, Subject: "Re: Plans",
		BodyText: "\n\nAnn wrote: hi", BodyHTML: "<blockquote>hi</blockquote>",
	}}}
	server, _ := newServer(t, draftScopes, data, refusingLimiter{})

	output := structured(t, callTool(t, server, "create_draft", map[string]any{
		"reply_to_message_id": messageID.String(),
		"body_html":           "<p>Sounds <b>good</b></p>",
	}))

	if len(data.starts) != 1 || data.starts[0].mode != domain.DraftModeReply || *data.starts[0].messageID != messageID {
		t.Fatalf("starts = %v", data.starts)
	}

	content := data.drafts[0]

	if content.BodyHTML != "<p>Sounds <b>good</b></p><blockquote>hi</blockquote>" || content.BodyText != "Sounds good\n\nAnn wrote: hi" {
		t.Errorf("body = %q html = %q", content.BodyText, content.BodyHTML)
	}

	if content.To[0].Email != "ann@example.test" || content.Subject != "Re: Plans" || output["mode"] != "reply" {
		t.Errorf("content = %+v output = %v", content, output)
	}
}

func TestCreateForwardDraftWithAttachments(t *testing.T) {
	messageID, original := uuid.New(), uuid.New()
	data := &fakeData{files: map[uuid.UUID]mcpserver.AttachmentContent{
		original: {Attachment: domain.Attachment{ID: original, Filename: "invoice.pdf", MIMEType: "application/pdf"}, Data: []byte("pdf")},
	}}
	server, _ := newServer(t, draftScopes, data, refusingLimiter{})

	output := structured(t, callTool(t, server, "create_draft", map[string]any{
		"mode":                "forward",
		"reply_to_message_id": messageID.String(),
		"to":                  []string{"dan@example.test"},
		"body":                "FYI",
		"attachments": []map[string]any{
			{"message_id": messageID.String(), "attachment_id": original.String()},
			{"filename": "summary.csv", "content_text": "a,b"},
			{"filename": "data.bin", "mime_type": "application/octet-stream", "content_base64": base64.StdEncoding.EncodeToString([]byte{1, 2})},
		},
	}))

	if data.starts[0].mode != domain.DraftModeForward {
		t.Errorf("mode = %s", data.starts[0].mode)
	}

	want := []mcpserver.NewAttachment{
		{Filename: "invoice.pdf", MIMEType: "application/pdf", Content: []byte("pdf")},
		{Filename: "summary.csv", MIMEType: "text/plain", Content: []byte("a,b")},
		{Filename: "data.bin", MIMEType: "application/octet-stream", Content: []byte{1, 2}},
	}

	if len(data.uploads) != len(want) {
		t.Fatalf("uploads = %+v", data.uploads)
	}

	for i := range want {
		if data.uploads[i].Filename != want[i].Filename || data.uploads[i].MIMEType != want[i].MIMEType || string(data.uploads[i].Content) != string(want[i].Content) {
			t.Errorf("upload %d = %+v, want %+v", i, data.uploads[i], want[i])
		}
	}

	if attachments := output["attachments"].([]any); len(attachments) != 3 {
		t.Errorf("attachments = %v", attachments)
	}
}

func TestCreateDraftDiscardsItWhenAnAttachmentFails(t *testing.T) {
	data := &fakeData{}
	server, _ := newServer(t, draftScopes, data, refusingLimiter{})

	result := callTool(t, server, "create_draft", map[string]any{
		"to":          []string{"a@example.test"},
		"attachments": []map[string]any{{"message_id": uuid.New().String(), "attachment_id": uuid.New().String()}},
	})

	if result["isError"] != true || len(data.deleted) != 1 {
		t.Errorf("result = %v deleted = %v", result, data.deleted)
	}
}

func TestUpdateDraftChangesOnlyAttachments(t *testing.T) {
	draftID, attachmentID := uuid.New(), uuid.New()
	data := &fakeData{draft: domain.DraftDetail{
		Draft:       domain.Draft{ID: draftID, MailboxID: uuid.New(), Version: 3},
		Attachments: []domain.DraftAttachment{{ID: attachmentID, Filename: "old.txt"}},
	}}
	server, _ := newServer(t, draftScopes, data, refusingLimiter{})

	structured(t, callTool(t, server, "update_draft", map[string]any{
		"draft_id":              draftID.String(),
		"remove_attachment_ids": []string{attachmentID.String()},
		"add_attachments":       []map[string]any{{"filename": "new.txt", "content_text": "new"}},
	}))

	if len(data.drafts) != 0 {
		t.Errorf("saved content %v, want attachments only", data.drafts)
	}

	if !slices.Equal(data.removed, []uuid.UUID{attachmentID}) || len(data.uploads) != 1 || data.uploads[0].Filename != "new.txt" {
		t.Errorf("removed = %v uploads = %v", data.removed, data.uploads)
	}
}

func TestUpdateDraftHTMLBodyReplacesBoth(t *testing.T) {
	data := &fakeData{draft: domain.DraftDetail{Draft: domain.Draft{ID: uuid.New(), MailboxID: uuid.New(), Version: 2, BodyText: "old", BodyHTML: "<p>old</p>"}}}
	server, _ := newServer(t, draftScopes, data, refusingLimiter{})

	structured(t, callTool(t, server, "update_draft", map[string]any{"draft_id": data.draft.Draft.ID.String(), "body_html": "<ul><li>one</li></ul>"}))

	if content := data.drafts[0]; content.BodyHTML != "<ul><li>one</li></ul>" || content.BodyText != "one" {
		t.Errorf("content = %+v", content)
	}
}

func TestListGetAndDeleteDrafts(t *testing.T) {
	draftID, threadID := uuid.New(), uuid.New()
	next := "cursor-2"
	draft := domain.Draft{
		ID: draftID, MailboxID: uuid.New(), Mode: domain.DraftModeReply, ThreadID: &threadID, Version: 4,
		To: []domain.Address{{Name: "Ann", Email: "ann@example.test"}}, Subject: "Re: Plans",
		BodyText: "See   you\nthere", BodyHTML: "<p>See you</p>", UpdatedAt: time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC),
	}
	data := &fakeData{draftPage: mcpserver.DraftPage{Items: []domain.Draft{draft}, NextCursor: &next}, draft: domain.DraftDetail{Draft: draft}}
	server, _ := newServer(t, draftScopes, data, refusingLimiter{})

	listed := structured(t, callTool(t, server, "list_drafts", map[string]any{"cursor": "cursor-1"}))
	summary := listed["drafts"].([]any)[0].(map[string]any)

	if listed["next_cursor"] != next || summary["snippet"] != "See you there" || summary["to"].([]any)[0] != `"Ann" <ann@example.test>` || summary["link"] != publicURL+"/compose/"+draftID.String() || !slices.Equal(data.cursors, []string{"cursor-1"}) {
		t.Errorf("listed = %v", listed)
	}

	got := structured(t, callTool(t, server, "get_draft", map[string]any{"draft_id": draftID.String()}))
	if got["thread_id"] != threadID.String() || got["version"] != float64(4) || got["body"] != draft.BodyText || got["body_html"] != nil {
		t.Errorf("get = %v", got)
	}

	withHTML := structured(t, callTool(t, server, "get_draft", map[string]any{"draft_id": draftID.String(), "include_html": true}))
	if withHTML["body_html"] != "<p>See you</p>" {
		t.Errorf("get with html = %v", withHTML)
	}

	deleted := structured(t, callTool(t, server, "delete_draft", map[string]any{"draft_id": draftID.String()}))
	if deleted["deleted"] != true || !slices.Equal(data.deleted, []uuid.UUID{draftID}) {
		t.Errorf("deleted = %v %v", deleted, data.deleted)
	}
}

func TestSendEmailForwardsWithAttachments(t *testing.T) {
	data := &fakeData{}
	server, _ := newServer(t, []oauth.Scope{domain.ScopeRead, domain.ScopeSend}, data, refusingLimiter{})
	messageID := uuid.New()

	structured(t, callTool(t, server, "send_email", map[string]any{
		"mode":                "forward",
		"reply_to_message_id": messageID.String(),
		"to":                  []string{"dan@example.test"},
		"attachments":         []map[string]any{{"filename": "notes.md", "mime_type": "text/markdown", "content_text": "# hi"}},
	}))

	if data.starts[0].mode != domain.DraftModeForward || len(data.uploads) != 1 || len(data.sent) != 1 || len(data.deleted) != 0 {
		t.Errorf("starts = %v uploads = %v sent = %v deleted = %v", data.starts, data.uploads, data.sent, data.deleted)
	}
}

func TestUpdateThreads(t *testing.T) {
	ok, missing, stuck := uuid.New(), uuid.New(), uuid.New()
	data := &fakeData{updateErrs: map[uuid.UUID]error{
		missing: errs.ErrNotFound,
		stuck:   errors.New("boom"),
	}}
	server, _ := newServer(t, []oauth.Scope{domain.ScopeRead, domain.ScopeOrganize}, data, refusingLimiter{})

	output := structured(t, callTool(t, server, "update_threads", map[string]any{
		"thread_ids": []string{ok.String(), missing.String(), ok.String(), stuck.String()},
		"move_to":    "archive",
		"read":       true,
	}))

	if output["updated"] != float64(1) || output["failed"] != float64(2) {
		t.Errorf("output = %v", output)
	}

	threads := output["threads"].([]any)
	if len(threads) != 3 || threads[1].(map[string]any)["error"] != "not found" || threads[2].(map[string]any)["error"] != "could not update this thread" {
		t.Errorf("threads = %v", threads)
	}

	update := data.updates[0]
	if update.threadID != ok || update.change.MoveTo == nil || *update.change.MoveTo != domain.FolderRoleArchive || update.change.Read == nil || !*update.change.Read || update.change.Starred != nil {
		t.Errorf("update = %+v", update)
	}

	many := make([]string, 51)
	for i := range many {
		many[i] = uuid.New().String()
	}

	for name, args := range map[string]map[string]any{
		"no change":  {"thread_ids": []string{ok.String()}},
		"bad move":   {"thread_ids": []string{ok.String()}, "move_to": "sent"},
		"no threads": {"thread_ids": []string{}, "starred": true},
		"too many":   {"thread_ids": many, "starred": true},
		"bad id":     {"thread_ids": []string{"nope"}, "starred": true},
	} {
		t.Run(name, func(t *testing.T) {
			if result := callTool(t, server, "update_threads", args); result["isError"] != true {
				t.Errorf("accepted %v: %v", args, result)
			}
		})
	}
}

func TestCreateAttachmentUpload(t *testing.T) {
	data := &fakeData{draft: domain.DraftDetail{Draft: domain.Draft{ID: uuid.New()}}}
	server, _ := newServer(t, domain.Scopes(), data, refusingLimiter{})

	output := structured(t, callTool(t, server, "create_attachment_upload", map[string]any{"draft_id": data.draft.Draft.ID.String()}))

	if output["upload_url"] != publicURL+"/api/draft-uploads" || output["authorization_header"] != "Bearer eml_up_abc" || output["expires_at"] != "2026-01-02T03:04:05Z" {
		t.Errorf("output = %v", output)
	}

	want := `curl -sS --fail-with-body -H 'Authorization: Bearer eml_up_abc' -F 'file=@"/path/to/file"' '` + publicURL + `/api/draft-uploads'`
	if output["command"] != want {
		t.Errorf("command = %v, want %v", output["command"], want)
	}

	for _, id := range []string{"nope", uuid.New().String()} {
		if result := callTool(t, server, "create_attachment_upload", map[string]any{"draft_id": id}); result["isError"] != true {
			t.Errorf("draft %q = %v, want an error", id, result)
		}
	}
}
