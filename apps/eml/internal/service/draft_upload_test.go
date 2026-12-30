package service

import (
	"errors"
	"testing"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/internal/encryption"
	"github.com/tahminator/forthepeople/internal/errs"
)

func newUploadHarness(t *testing.T) (*draftHarness, *DraftUploadService, *encryption.Cipher, *time.Time) {
	t.Helper()

	sealer, err := encryption.New([]byte("0123456789abcdef0123456789abcdef"))
	if err != nil {
		t.Fatal(err)
	}

	h := newDraftHarness()
	now := fixedClock()

	return h, NewDraftUploadService(h.service, sealer, func() time.Time { return now }), sealer, &now
}

func TestUploadTicketAttachesToItsDraft(t *testing.T) {
	h, uploads, _, now := newUploadHarness(t)
	draft := newSavable(t, h)

	ticket, err := uploads.StartUpload(t.Context(), h.user, draft.ID)
	if err != nil {
		t.Fatal(err)
	}

	if !ticket.ExpiresAt.Equal(now.Add(uploadTicketTTL).Truncate(time.Second)) {
		t.Errorf("expires at %v", ticket.ExpiresAt)
	}

	grant, err := uploads.Verify(ticket.Value)
	if err != nil || grant.UserID != h.user.ID || grant.DraftID != draft.ID {
		t.Fatalf("grant = %+v, %v", grant, err)
	}

	added, err := uploads.Upload(t.Context(), grant, NewAttachment{Filename: "/tmp/report.pdf", MIMEType: "application/pdf", Content: []byte("%PDF")})
	if err != nil || added.Filename != "report.pdf" || added.MIMEType != "application/pdf" {
		t.Fatalf("attachment = %+v, %v", added, err)
	}

	if len(h.drafts.attachments[draft.ID]) != 1 {
		t.Errorf("attachments = %v", h.drafts.attachments[draft.ID])
	}

	*now = ticket.ExpiresAt

	if _, err := uploads.Verify(ticket.Value); !errors.Is(err, ErrUploadTicket) {
		t.Errorf("expired ticket = %v, want %v", err, ErrUploadTicket)
	}
}

func TestStartUploadNeedsAnExistingDraft(t *testing.T) {
	h, uploads, _, _ := newUploadHarness(t)

	if _, err := uploads.StartUpload(t.Context(), h.user, uuid.New()); !errors.Is(err, errs.ErrNotFound) {
		t.Errorf("err = %v, want not found", err)
	}
}

func TestVerifyRejectsForeignTickets(t *testing.T) {
	_, uploads, sealer, _ := newUploadHarness(t)
	payload := uuid.New().String() + "|" + uuid.New().String() + "|99999999999"

	for name, ticket := range map[string]string{
		"empty":             "",
		"no prefix":         sealer.EncryptBound(payload, uploadTicketContext),
		"not sealed":        uploadTicketPrefix + "nonsense",
		"other context":     uploadTicketPrefix + sealer.EncryptBound(payload, "mailboxes/password"),
		"malformed payload": uploadTicketPrefix + sealer.EncryptBound("a|b", uploadTicketContext),
		"bad ids":           uploadTicketPrefix + sealer.EncryptBound("a|b|99999999999", uploadTicketContext),
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := uploads.Verify(ticket); !errors.Is(err, ErrUploadTicket) {
				t.Errorf("err = %v, want %v", err, ErrUploadTicket)
			}
		})
	}
}
