package imap

import (
	"slices"
	"strconv"
	"strings"

	imapv2 "github.com/emersion/go-imap/v2"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/mail"
)

func partPath(path []int) string {
	parts := make([]string, len(path))

	for i, number := range path {
		parts[i] = strconv.Itoa(number)
	}

	return strings.Join(parts, ".")
}

func parsePartPath(value string) ([]int, bool) {
	fields := strings.Split(value, ".")
	path := make([]int, 0, len(fields))

	for _, field := range fields {
		number, err := strconv.Atoi(field)
		if err != nil || number < 1 {
			return nil, false
		}

		path = append(path, number)
	}

	return path, true
}

func isAttachmentPart(mediaType, disposition, filename string) bool {
	if strings.EqualFold(disposition, "attachment") || filename != "" {
		return true
	}

	return mediaType != "text/plain" && mediaType != "text/html"
}

func trimAngle(value string) string {
	return strings.TrimSpace(strings.Trim(strings.TrimSpace(value), "<>"))
}

func structureParts(structure imapv2.BodyStructure) (attachments []mail.RemoteAttachment, texts []*textPart) {
	if structure == nil {
		return nil, nil
	}

	var plain, rich *textPart

	structure.Walk(func(path []int, part imapv2.BodyStructure) bool {
		single, ok := part.(*imapv2.BodyStructureSinglePart)
		if !ok {
			return true
		}

		disposition := ""

		if value := single.Disposition(); value != nil {
			disposition = value.Value
		}

		mediaType := single.MediaType()
		filename := single.Filename()

		if isAttachmentPart(mediaType, disposition, filename) {
			contentID := trimAngle(single.ID)
			attachment := mail.RemoteAttachment{
				ExternalID: partPath(path),
				Filename:   filename,
				MIMEType:   mediaType,
				SizeBytes:  int64(single.Size),
				IsInline:   strings.EqualFold(disposition, "inline") || contentID != "",
			}

			if contentID != "" {
				attachment.ContentID = &contentID
			}

			attachments = append(attachments, attachment)

			return true
		}

		candidate := &textPart{path: append([]int(nil), path...), structure: single}

		switch {
		case mediaType == "text/plain" && plain == nil:
			plain = candidate
		case mediaType == "text/html" && rich == nil:
			rich = candidate
		}

		return true
	})

	for _, text := range []*textPart{plain, rich} {
		if text != nil {
			texts = append(texts, text)
		}
	}

	return attachments, texts
}

type textPart struct {
	path      []int
	structure *imapv2.BodyStructureSinglePart
}

func flagState(flags []imapv2.Flag) (read, starred bool) {
	return slices.Contains(flags, imapv2.FlagSeen), slices.Contains(flags, imapv2.FlagFlagged)
}

func envelopeAddresses(addresses []imapv2.Address) []domain.Address {
	result := make([]domain.Address, 0, len(addresses))

	for _, address := range addresses {
		email := address.Addr()
		if email == "" {
			continue
		}

		result = append(result, domain.Address{Name: address.Name, Email: email})
	}

	return result
}
