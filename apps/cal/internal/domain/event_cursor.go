package domain

import (
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/internal/errs"
)

type EventCursor struct {
	Start time.Time
	ID    uuid.UUID
}

func (c EventCursor) Encode() string {
	return encodeCursor(c.Start, c.ID)
}

func ParseEventCursor(value string) (*EventCursor, error) {
	if value == "" {
		return nil, nil
	}

	at, id, err := decodeCursor(value)
	if err != nil {
		return nil, err
	}

	return &EventCursor{Start: at, ID: id}, nil
}

type EventDraftCursor struct {
	UpdatedAt time.Time
	ID        uuid.UUID
}

func (c EventDraftCursor) Encode() string {
	return encodeCursor(c.UpdatedAt, c.ID)
}

func ParseEventDraftCursor(value string) (*EventDraftCursor, error) {
	if value == "" {
		return nil, nil
	}

	at, id, err := decodeCursor(value)
	if err != nil {
		return nil, err
	}

	return &EventDraftCursor{UpdatedAt: at, ID: id}, nil
}

func encodeCursor(at time.Time, id uuid.UUID) string {
	raw := strconv.FormatInt(at.UnixMicro(), 10) + "|" + id.String()

	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

func decodeCursor(value string) (time.Time, uuid.UUID, error) {
	invalid := fmt.Errorf("%w: the page cursor is not valid", errs.ErrInvalid)

	raw, err := base64.RawURLEncoding.DecodeString(value)
	if err != nil {
		return time.Time{}, uuid.UUID{}, invalid
	}

	micros, id, found := strings.Cut(string(raw), "|")
	if !found {
		return time.Time{}, uuid.UUID{}, invalid
	}

	parsedMicros, err := strconv.ParseInt(micros, 10, 64)
	if err != nil {
		return time.Time{}, uuid.UUID{}, invalid
	}

	parsedID, err := uuid.Parse(id)
	if err != nil {
		return time.Time{}, uuid.UUID{}, invalid
	}

	return time.UnixMicro(parsedMicros).UTC(), parsedID, nil
}
