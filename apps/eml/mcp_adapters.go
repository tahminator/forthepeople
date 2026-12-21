package main

import (
	"context"
	"uuid"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/mcpserver"
	"github.com/tahminator/forthepeople/apps/eml/internal/service"
	"github.com/tahminator/forthepeople/internal/users"
)

type messageAPI interface {
	ListThreads(ctx context.Context, user users.User, request service.ThreadListRequest) (service.ThreadPage, error)
	Thread(ctx context.Context, user users.User, threadID uuid.UUID) (domain.ThreadDetail, error)
	Body(ctx context.Context, user users.User, messageID uuid.UUID, loadImages bool) (domain.MessageBody, error)
	UnreadCounts(ctx context.Context, user users.User) ([]domain.UnreadCount, error)
	Attachment(ctx context.Context, user users.User, messageID, attachmentID uuid.UUID) (service.AttachmentContent, error)
	UpdateThread(ctx context.Context, user users.User, threadID uuid.UUID, change domain.ThreadChange) error
}

type draftAPI interface {
	Create(ctx context.Context, user users.User, start service.DraftStart) (domain.DraftDetail, error)
	Get(ctx context.Context, user users.User, draftID uuid.UUID) (domain.DraftDetail, error)
	Save(ctx context.Context, user users.User, draftID uuid.UUID, version int, content domain.DraftContent) (domain.DraftDetail, error)
	Send(ctx context.Context, user users.User, draftID uuid.UUID) (service.SendResult, error)
	Delete(ctx context.Context, user users.User, draftID uuid.UUID) error
	List(ctx context.Context, user users.User, mailboxID *uuid.UUID, cursor string) (service.DraftPage, error)
	AddAttachment(ctx context.Context, user users.User, draftID uuid.UUID, attachment service.NewAttachment) (domain.DraftAttachment, error)
	RemoveAttachment(ctx context.Context, user users.User, draftID, attachmentID uuid.UUID) error
}

type mcpMessages struct {
	messages messageAPI
}

func newMCPMessages(messages messageAPI) *mcpMessages {
	return &mcpMessages{messages: messages}
}

func (m *mcpMessages) SearchThreads(ctx context.Context, user users.User, request mcpserver.SearchRequest) (mcpserver.SearchPage, error) {
	page, err := m.messages.ListThreads(ctx, user, service.ThreadListRequest{
		MailboxID: request.MailboxID,
		Role:      request.Role,
		Query:     request.Query,
		Unread:    request.Unread,
		Cursor:    request.Cursor,
	})
	if err != nil {
		return mcpserver.SearchPage{}, err
	}

	return mcpserver.SearchPage{Items: page.Items, NextCursor: page.NextCursor}, nil
}

func (m *mcpMessages) Thread(ctx context.Context, user users.User, threadID uuid.UUID) (domain.ThreadDetail, error) {
	return m.messages.Thread(ctx, user, threadID)
}

func (m *mcpMessages) Body(ctx context.Context, user users.User, messageID uuid.UUID, loadImages bool) (domain.MessageBody, error) {
	return m.messages.Body(ctx, user, messageID, loadImages)
}

func (m *mcpMessages) UnreadCounts(ctx context.Context, user users.User) ([]domain.UnreadCount, error) {
	return m.messages.UnreadCounts(ctx, user)
}

func (m *mcpMessages) Attachment(ctx context.Context, user users.User, messageID, attachmentID uuid.UUID) (mcpserver.AttachmentContent, error) {
	content, err := m.messages.Attachment(ctx, user, messageID, attachmentID)
	if err != nil {
		return mcpserver.AttachmentContent{}, err
	}

	return mcpserver.AttachmentContent{Attachment: content.Attachment, Data: content.Data}, nil
}

func (m *mcpMessages) UpdateThread(ctx context.Context, user users.User, threadID uuid.UUID, change domain.ThreadChange) error {
	return m.messages.UpdateThread(ctx, user, threadID, change)
}

type mcpDrafts struct {
	drafts draftAPI
}

func newMCPDrafts(drafts draftAPI) *mcpDrafts {
	return &mcpDrafts{drafts: drafts}
}

func (d *mcpDrafts) StartDraft(ctx context.Context, user users.User, mailboxID *uuid.UUID, mode domain.DraftMode, messageID *uuid.UUID) (domain.DraftDetail, error) {
	return d.drafts.Create(ctx, user, service.DraftStart{MailboxID: mailboxID, Mode: mode, MessageID: messageID})
}

func (d *mcpDrafts) GetDraft(ctx context.Context, user users.User, draftID uuid.UUID) (domain.DraftDetail, error) {
	return d.drafts.Get(ctx, user, draftID)
}

func (d *mcpDrafts) SaveDraft(ctx context.Context, user users.User, draftID uuid.UUID, version int, content domain.DraftContent) (domain.DraftDetail, error) {
	return d.drafts.Save(ctx, user, draftID, version, content)
}

func (d *mcpDrafts) SendDraft(ctx context.Context, user users.User, draftID uuid.UUID) (mcpserver.SendResult, error) {
	result, err := d.drafts.Send(ctx, user, draftID)
	if err != nil {
		return mcpserver.SendResult{}, err
	}

	return mcpserver.SendResult{MailboxID: result.MailboxID, ThreadID: result.ThreadID}, nil
}

func (d *mcpDrafts) DeleteDraft(ctx context.Context, user users.User, draftID uuid.UUID) error {
	return d.drafts.Delete(ctx, user, draftID)
}

func (d *mcpDrafts) ListDrafts(ctx context.Context, user users.User, mailboxID *uuid.UUID, cursor string) (mcpserver.DraftPage, error) {
	page, err := d.drafts.List(ctx, user, mailboxID, cursor)
	if err != nil {
		return mcpserver.DraftPage{}, err
	}

	return mcpserver.DraftPage{Items: page.Items, NextCursor: page.NextCursor}, nil
}

func (d *mcpDrafts) AddAttachment(ctx context.Context, user users.User, draftID uuid.UUID, attachment mcpserver.NewAttachment) (domain.DraftAttachment, error) {
	return d.drafts.AddAttachment(ctx, user, draftID, service.NewAttachment{
		Filename: attachment.Filename,
		MIMEType: attachment.MIMEType,
		Content:  attachment.Content,
	})
}

func (d *mcpDrafts) RemoveAttachment(ctx context.Context, user users.User, draftID, attachmentID uuid.UUID) error {
	return d.drafts.RemoveAttachment(ctx, user, draftID, attachmentID)
}

var (
	_ mcpserver.ThreadSearcher   = (*mcpMessages)(nil)
	_ mcpserver.ThreadReader     = (*mcpMessages)(nil)
	_ mcpserver.BodyReader       = (*mcpMessages)(nil)
	_ mcpserver.UnreadCounter    = (*mcpMessages)(nil)
	_ mcpserver.AttachmentReader = (*mcpMessages)(nil)
	_ mcpserver.ThreadUpdater    = (*mcpMessages)(nil)
	_ mcpserver.DraftWriter      = (*mcpDrafts)(nil)
	_ mcpserver.MailSender       = (*mcpDrafts)(nil)
)
