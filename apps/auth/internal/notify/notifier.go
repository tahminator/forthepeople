package notify

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/apps/auth/internal/domain"
)

const (
	KeyIDHeader     = "SSO-Key-Id"
	SignatureHeader = "SSO-Signature"
)

type Notifier struct {
	client *http.Client
	key    ed25519.PrivateKey
	keyID  string
	issuer string
	now    func() time.Time
}

func New(client *http.Client, key ed25519.PrivateKey, issuer string) Notifier {
	public, _ := key.Public().(ed25519.PublicKey)

	return Notifier{client: client, key: key, keyID: domain.SigningKeyID(public), issuer: issuer, now: time.Now}
}

type eventBody struct {
	ID        uuid.UUID        `json:"id"`
	Issuer    string           `json:"iss"`
	App       string           `json:"app"`
	Kind      domain.EventKind `json:"kind"`
	SessionID *uuid.UUID       `json:"sessionId,omitempty"`
	Email     *string          `json:"email,omitempty"`
	IsAdmin   *bool            `json:"isAdmin,omitempty"`
	IssuedAt  int64            `json:"issuedAt"`
}

func (n Notifier) Notify(ctx context.Context, client domain.Client, event domain.Event) error {
	body, err := json.Marshal(eventBody{
		ID:        event.ID,
		Issuer:    n.issuer,
		App:       client.ID,
		Kind:      event.Kind,
		SessionID: event.SessionID,
		Email:     event.Email,
		IsAdmin:   event.IsAdmin,
		IssuedAt:  n.now().Unix(),
	})
	if err != nil {
		return fmt.Errorf("encode event: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, client.EventsURL(), bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("build event request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(KeyIDHeader, n.keyID)
	req.Header.Set(SignatureHeader, base64.RawURLEncoding.EncodeToString(ed25519.Sign(n.key, body)))

	resp, err := n.client.Do(req)
	if err != nil {
		return fmt.Errorf("send event to %s: %w", client.ID, err)
	}

	defer func() { _ = resp.Body.Close() }()

	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<10))

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("%s answered %d to a %s event", client.ID, resp.StatusCode, event.Kind)
	}

	return nil
}
