package main

import (
	"context"
	"uuid"

	"github.com/tahminator/eml/internal/domain"
	"github.com/tahminator/eml/internal/mcpserver"
	"github.com/tahminator/eml/internal/service"
)

type messageAPI interface {
	ListThreads(ctx context.Context, user domain.User, request service.ThreadListRequest) (service.ThreadPage, error)
	Thread(ctx context.Context, user domain.User, threadID uuid.UUID) (domain.ThreadDetail, error)
	Body(ctx context.Context, user domain.User, messageID uuid.UUID, loadImages bool) (domain.MessageBody, error)
	UnreadCounts(ctx context.Context, user domain.User) ([]domain.UnreadCount, error)
}

type draftAPI interface {
	Create(ctx context.Context, user domain.User, start service.DraftStart) (domain.DraftDetail, error)
	Get(ctx context.Context, user domain.User, draftID uuid.UUID) (domain.DraftDetail, error)
	Save(ctx context.Context, user domain.User, draftID uuid.UUID, version int, content domain.DraftContent) (domain.DraftDetail, error)
}

type mcpMessages struct {
	messages messageAPI
}

func newMCPMessages(messages messageAPI) *mcpMessages {
	return &mcpMessages{messages: messages}
}

func (m *mcpMessages) SearchThreads(ctx context.Context, user domain.User, request mcpserver.SearchRequest) (mcpserver.SearchPage, error) {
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

func (m *mcpMessages) Thread(ctx context.Context, user domain.User, threadID uuid.UUID) (domain.ThreadDetail, error) {
	return m.messages.Thread(ctx, user, threadID)
}

func (m *mcpMessages) Body(ctx context.Context, user domain.User, messageID uuid.UUID, loadImages bool) (domain.MessageBody, error) {
	return m.messages.Body(ctx, user, messageID, loadImages)
}

func (m *mcpMessages) UnreadCounts(ctx context.Context, user domain.User) ([]domain.UnreadCount, error) {
	return m.messages.UnreadCounts(ctx, user)
}

type mcpDrafts struct {
	drafts draftAPI
}

func newMCPDrafts(drafts draftAPI) *mcpDrafts {
	return &mcpDrafts{drafts: drafts}
}

func (d *mcpDrafts) NewDraft(ctx context.Context, user domain.User, mailboxID *uuid.UUID) (domain.DraftDetail, error) {
	return d.drafts.Create(ctx, user, service.DraftStart{MailboxID: mailboxID, Mode: domain.DraftModeNew})
}

func (d *mcpDrafts) GetDraft(ctx context.Context, user domain.User, draftID uuid.UUID) (domain.DraftDetail, error) {
	return d.drafts.Get(ctx, user, draftID)
}

func (d *mcpDrafts) SaveDraft(ctx context.Context, user domain.User, draftID uuid.UUID, version int, content domain.DraftContent) (domain.DraftDetail, error) {
	return d.drafts.Save(ctx, user, draftID, version, content)
}

var (
	_ mcpserver.ThreadSearcher = (*mcpMessages)(nil)
	_ mcpserver.ThreadReader   = (*mcpMessages)(nil)
	_ mcpserver.BodyReader     = (*mcpMessages)(nil)
	_ mcpserver.UnreadCounter  = (*mcpMessages)(nil)
	_ mcpserver.DraftWriter    = (*mcpDrafts)(nil)
)
