package imap

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"io"
	"strings"

	imapv2 "github.com/emersion/go-imap/v2"
	"github.com/emersion/go-message"
	"github.com/emersion/go-message/textproto"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/mail"
)

const maxCalendarBytes = 512 * 1024

var _ mail.MailProvider = (*Provider)(nil)

type leaf struct {
	path        []int
	entity      *message.Entity
	mediaType   string
	disposition string
	filename    string
	contentID   string
}

func (p *Provider) Body(ctx context.Context, account mail.Account, ref mail.MessageRef) (mail.RemoteBody, error) {
	raw, err := p.fetchRaw(ctx, account, ref)
	if err != nil {
		return mail.RemoteBody{}, err
	}

	return parseBody(raw)
}

func (p *Provider) Attachment(ctx context.Context, account mail.Account, ref mail.MessageRef, attachmentExternalID string) ([]byte, error) {
	target, ok := parsePartPath(attachmentExternalID)
	if !ok {
		return nil, mail.ErrNotFound
	}

	raw, err := p.fetchRaw(ctx, account, ref)
	if err != nil {
		return nil, err
	}

	var content []byte

	found := false

	err = walkLeaves(raw, func(item leaf) error {
		if found || partPath(item.path) != partPath(target) {
			return nil
		}

		found = true

		data, err := io.ReadAll(io.LimitReader(item.entity.Body, domain.MaxMessageSizeBytes))
		if err != nil {
			return err
		}

		content = data

		return nil
	})
	if err != nil {
		return nil, err
	}

	if !found {
		return nil, mail.ErrNotFound
	}

	return content, nil
}

func (p *Provider) fetchRaw(ctx context.Context, account mail.Account, ref mail.MessageRef) ([]byte, error) {
	s, err := p.connect(ctx, account)
	if err != nil {
		return nil, err
	}

	defer s.close()

	for _, location := range ref.Folders {
		uid, ok := parseUID(location)
		if !ok {
			continue
		}

		raw, err := s.fetchFull(location.FolderExternalID, uid)
		if errors.Is(err, mail.ErrNotFound) {
			continue
		}

		return raw, err
	}

	return nil, mail.ErrNotFound
}

func (s *session) fetchFull(folder string, uid imapv2.UID) ([]byte, error) {
	if _, err := s.selectFolder(folder, true); err != nil {
		return nil, err
	}

	section := &imapv2.FetchItemBodySection{Peek: true, Partial: &imapv2.SectionPartial{Offset: 0, Size: domain.MaxMessageSizeBytes}}

	buffers, err := s.client.Fetch(imapv2.UIDSetNum(uid), &imapv2.FetchOptions{UID: true, BodySection: []*imapv2.FetchItemBodySection{section}}).Collect()
	if err != nil {
		return nil, s.fail("fetch body", err)
	}

	for _, buffer := range buffers {
		if buffer.UID == uid && len(buffer.BodySection) > 0 {
			return buffer.BodySection[0].Bytes, nil
		}
	}

	return nil, mail.ErrNotFound
}

func isCalendarLeaf(item leaf) bool {
	media := strings.ToLower(item.mediaType)
	if media == "text/calendar" || media == "application/ics" {
		return true
	}

	return strings.HasSuffix(strings.ToLower(item.filename), ".ics")
}

func readCalendarAttachment(item leaf) (int64, *string, error) {
	data, err := io.ReadAll(io.LimitReader(item.entity.Body, maxCalendarBytes+1))
	if err != nil {
		return 0, nil, err
	}

	size := int64(len(data))
	if size > maxCalendarBytes {
		rest, err := io.Copy(io.Discard, io.LimitReader(item.entity.Body, domain.MaxMessageSizeBytes-size))

		return size + rest, nil, err
	}

	text := string(data)

	return size, &text, nil
}

func attachmentSize(item leaf, captureCalendar bool) (int64, *string, error) {
	if captureCalendar {
		return readCalendarAttachment(item)
	}

	size, err := io.Copy(io.Discard, io.LimitReader(item.entity.Body, domain.MaxMessageSizeBytes))
	if err != nil {
		return 0, nil, err
	}

	return size, nil, nil
}

func parseBody(raw []byte) (mail.RemoteBody, error) {
	var body mail.RemoteBody

	body.Unsubscribe = listUnsubscribe(raw)

	err := walkLeaves(raw, func(item leaf) error {
		if isAttachmentPart(item.mediaType, item.disposition, item.filename) {
			size, ics, err := attachmentSize(item, body.CalendarICS == nil && isCalendarLeaf(item))
			if err != nil {
				return err
			}

			if ics != nil {
				body.CalendarICS = ics
			}

			attachment := mail.RemoteAttachment{
				ExternalID: partPath(item.path),
				Filename:   item.filename,
				MIMEType:   item.mediaType,
				SizeBytes:  size,
				IsInline:   item.disposition == "inline" || item.contentID != "",
			}

			if item.contentID != "" {
				contentID := item.contentID
				attachment.ContentID = &contentID
			}

			body.Attachments = append(body.Attachments, attachment)

			return nil
		}

		data, err := io.ReadAll(io.LimitReader(item.entity.Body, domain.MaxMessageSizeBytes))
		if err != nil {
			return err
		}

		text := string(data)

		switch {
		case item.mediaType == "text/html" && body.HTML == nil:
			body.HTML = &text
		case item.mediaType == "text/plain" && body.Text == nil:
			body.Text = &text
		}

		return nil
	})

	return body, err
}

func listUnsubscribe(raw []byte) *domain.ListUnsubscribe {
	header, err := textproto.ReadHeader(bufio.NewReader(bytes.NewReader(raw)))
	if err != nil {
		return nil
	}

	return mail.ParseListUnsubscribe(header.Get("List-Unsubscribe"), header.Get("List-Unsubscribe-Post"))
}

func walkLeaves(raw []byte, visit func(leaf) error) error {
	entity, err := message.Read(bytes.NewReader(raw))
	if err != nil && !readable(err) {
		return err
	}

	err = walkEntity(entity, nil, visit)
	if errors.Is(err, io.ErrUnexpectedEOF) {
		return nil
	}

	return err
}

func readable(err error) bool {
	return message.IsUnknownCharset(err) || message.IsUnknownEncoding(err)
}

func walkEntity(entity *message.Entity, path []int, visit func(leaf) error) error {
	reader := entity.MultipartReader()

	if reader == nil {
		if len(path) == 0 {
			path = []int{1}
		}

		return visit(newLeaf(entity, path))
	}

	for index := 1; ; index++ {
		part, err := reader.NextPart()
		if errors.Is(err, io.EOF) {
			return nil
		}

		if err != nil && !readable(err) {
			return err
		}

		child := append(append([]int(nil), path...), index)

		if err := walkEntity(part, child, visit); err != nil {
			return err
		}
	}
}

func newLeaf(entity *message.Entity, path []int) leaf {
	mediaType, params, _ := entity.Header.ContentType()
	disposition, dispositionParams, _ := entity.Header.ContentDisposition()

	filename := dispositionParams["filename"]

	if filename == "" {
		filename = params["name"]
	}

	return leaf{
		path:        path,
		entity:      entity,
		mediaType:   mediaType,
		disposition: disposition,
		filename:    filename,
		contentID:   trimAngle(entity.Header.Get("Content-Id")),
	}
}

func parseUID(location mail.FolderMembership) (imapv2.UID, bool) {
	if location.UID == nil {
		return 0, false
	}

	value, err := parseUint32(*location.UID)
	if err != nil || value == 0 {
		return 0, false
	}

	return imapv2.UID(value), true
}
