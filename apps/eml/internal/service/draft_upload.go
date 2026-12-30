package service

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/internal/users"
)

const (
	uploadTicketTTL     = 15 * time.Minute
	uploadTicketPrefix  = "eml_up_"
	uploadTicketContext = "draft_uploads/ticket"
)

var ErrUploadTicket = errors.New("upload link is invalid or has expired")

type DraftUploadService struct {
	drafts *DraftService
	sealer Sealer
	now    func() time.Time
}

func NewDraftUploadService(drafts *DraftService, sealer Sealer, now func() time.Time) *DraftUploadService {
	return &DraftUploadService{drafts: drafts, sealer: sealer, now: now}
}

func (s *DraftUploadService) StartUpload(ctx context.Context, user users.User, draftID uuid.UUID) (domain.DraftUploadTicket, error) {
	if _, err := s.drafts.Get(ctx, user, draftID); err != nil {
		return domain.DraftUploadTicket{}, err
	}

	expiresAt := s.now().Add(uploadTicketTTL).Truncate(time.Second)
	plaintext := strings.Join([]string{user.ID.String(), draftID.String(), strconv.FormatInt(expiresAt.Unix(), 10)}, "|")

	return domain.DraftUploadTicket{
		Value:     uploadTicketPrefix + s.sealer.EncryptBound(plaintext, uploadTicketContext),
		ExpiresAt: expiresAt,
	}, nil
}

func (s *DraftUploadService) Verify(ticket string) (domain.DraftUploadGrant, error) {
	sealed, found := strings.CutPrefix(ticket, uploadTicketPrefix)
	if !found {
		return domain.DraftUploadGrant{}, ErrUploadTicket
	}

	plaintext, err := s.sealer.DecryptBound(sealed, uploadTicketContext)
	if err != nil {
		return domain.DraftUploadGrant{}, ErrUploadTicket
	}

	parts := strings.Split(plaintext, "|")
	if len(parts) != 3 {
		return domain.DraftUploadGrant{}, ErrUploadTicket
	}

	userID, userErr := uuid.Parse(parts[0])
	draftID, draftErr := uuid.Parse(parts[1])
	expiresAt, expiryErr := strconv.ParseInt(parts[2], 10, 64)

	if errors.Join(userErr, draftErr, expiryErr) != nil || !s.now().Before(time.Unix(expiresAt, 0)) {
		return domain.DraftUploadGrant{}, ErrUploadTicket
	}

	return domain.DraftUploadGrant{UserID: userID, DraftID: draftID}, nil
}

func (s *DraftUploadService) Upload(ctx context.Context, grant domain.DraftUploadGrant, attachment NewAttachment) (domain.DraftAttachment, error) {
	return s.drafts.AddAttachment(ctx, users.User{ID: grant.UserID}, grant.DraftID, attachment)
}
