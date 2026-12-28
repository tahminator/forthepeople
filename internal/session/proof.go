package session

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"

	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/identity"
)

const proofPrefix = "forthepeople-sso-proof:"

func Proof(raw string) string {
	sum := sha256.Sum256([]byte(proofPrefix + raw))

	return base64.RawURLEncoding.EncodeToString(sum[:])
}

type leaveProvider interface {
	Leave(ctx context.Context, sessionProof string) error
}

type AccessLeaver struct {
	provider leaveProvider
}

func NewAccessLeaver(provider leaveProvider) AccessLeaver {
	return AccessLeaver{provider: provider}
}

func (l AccessLeaver) Leave(ctx context.Context) error {
	raw := tokenFrom(ctx)
	if raw == "" {
		return errors.New("no session to give up access with")
	}

	err := l.provider.Leave(ctx, Proof(raw))
	if errors.Is(err, identity.ErrSSOInvalidGrant) {
		return fmt.Errorf("%w: sign out and sign in again, then delete your account: %w", errs.ErrConflict, err)
	}

	if err != nil {
		return fmt.Errorf("%w: give up access before deleting: %w", errs.ErrUnavailable, err)
	}

	return nil
}
