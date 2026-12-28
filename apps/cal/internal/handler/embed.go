package handler

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
	"github.com/tahminator/forthepeople/apps/cal/internal/service"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/httpkit"
	"github.com/tahminator/forthepeople/internal/oauth"
	"github.com/tahminator/forthepeople/internal/ratelimit"
)

var embedRateLimit = ratelimit.Limit{Scope: domain.RateLimitScopeEmbed, Max: 120, Window: time.Minute}

type EmbedTokenVerifier interface {
	VerifyAccessToken(ctx context.Context, token string) (oauth.AccessGrant, error)
}

type EmbedRateLimiter interface {
	Allow(ctx context.Context, limit ratelimit.Limit, key string) (ratelimit.Decision, error)
}

type EmbedHandler struct {
	embeds  *service.EmbedService
	oauth   EmbedTokenVerifier
	limiter EmbedRateLimiter
}

func NewEmbedHandler(embeds *service.EmbedService, oauth EmbedTokenVerifier, limiter EmbedRateLimiter) *EmbedHandler {
	return &EmbedHandler{embeds: embeds, oauth: oauth, limiter: limiter}
}

type embedExpiredError struct {
	Status string `json:"status"`
}

func (e embedExpiredError) Error() string {
	return "embed token expired"
}

func (e embedExpiredError) GetStatus() int {
	return http.StatusUnauthorized
}

func (h *EmbedHandler) Register(api huma.API) {
	tags := []string{"embed"}

	huma.Register(api, huma.Operation{
		OperationID:   "mint-embed",
		Method:        http.MethodPost,
		Path:          "/api/embeds",
		Summary:       "Mint a short-lived embed URL for an event matched by iCalUID",
		Tags:          tags,
		DefaultStatus: http.StatusCreated,
	}, h.mint)

	huma.Register(api, huma.Operation{
		OperationID: "get-embed-event",
		Method:      http.MethodGet,
		Path:        "/api/embed/event",
		Summary:     "Live event details for the embed frame",
		Tags:        tags,
	}, h.getEvent)

	huma.Register(api, huma.Operation{
		OperationID: "respond-embed-event",
		Method:      http.MethodPost,
		Path:        "/api/embed/event/rsvp",
		Summary:     "Respond to an invitation from the embed frame",
		Tags:        tags,
	}, h.respond)
}

func (h *EmbedHandler) mint(ctx context.Context, input *MintEmbedInput) (*MintEmbedOutput, error) {
	if h.embeds == nil || !h.embeds.Enabled() {
		return nil, huma.Error404NotFound("embed is not enabled")
	}

	token, ok := bearerHeader(input.Authorization)
	if !ok {
		return nil, huma.Error401Unauthorized("authorization required")
	}

	grant, err := h.oauth.VerifyAccessToken(ctx, token)
	if errors.Is(err, oauth.ErrInvalidAccessToken) {
		return nil, huma.Error401Unauthorized("invalid or expired access token")
	}

	if errors.Is(err, oauth.ErrNoAccount) {
		return nil, huma.Error403Forbidden("sign in to cal once and accept its terms to continue")
	}

	if err != nil {
		return nil, problem(ctx, err)
	}

	if !grant.User.AcceptedTermsSince(domain.TermsUpdatedAt) {
		return nil, huma.Error403Forbidden("accept the terms in the cal app to continue")
	}

	if !grant.Has(domain.ScopeEmbed) {
		return nil, huma.Error403Forbidden("cal:embed scope is required")
	}

	if err := h.allowEmbed(ctx, grant.User.ID.String()); err != nil {
		return nil, err
	}

	minted, err := h.embeds.Mint(ctx, grant.User, input.Body.ICalUID, input.Body.AccountEmail, input.Body.Start, input.Body.Origin)
	if errors.Is(err, service.ErrEmbedDisabled) {
		return nil, huma.Error404NotFound("embed is not enabled")
	}

	if err != nil {
		return nil, problem(ctx, err)
	}

	return &MintEmbedOutput{Body: MintEmbedResponse{
		URL:       minted.URL,
		ExpiresAt: minted.ExpiresAt,
	}}, nil
}

func (h *EmbedHandler) getEvent(ctx context.Context, input *EmbedTokenInput) (*EmbedEventOutput, error) {
	claims, err := h.verifyEmbedToken(ctx, input.Authorization)
	if err != nil {
		return nil, err
	}

	view, err := h.embeds.Event(ctx, claims)
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &EmbedEventOutput{Body: newEmbedEvent(view)}, nil
}

func (h *EmbedHandler) respond(ctx context.Context, input *EmbedRSVPInput) (*EmbedEventOutput, error) {
	claims, err := h.verifyEmbedToken(ctx, input.Authorization)
	if err != nil {
		return nil, err
	}

	view, err := h.embeds.Respond(ctx, claims, domain.AttendeeStatus(input.Body.Status), input.Body.Comment)
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &EmbedEventOutput{Body: newEmbedEvent(view)}, nil
}

func (h *EmbedHandler) verifyEmbedToken(ctx context.Context, header string) (service.EmbedClaims, error) {
	if h.embeds == nil || !h.embeds.Enabled() {
		return service.EmbedClaims{}, huma.Error404NotFound("embed is not enabled")
	}

	token, ok := bearerHeader(header)
	if !ok {
		return service.EmbedClaims{}, huma.Error401Unauthorized("authorization required")
	}

	claims, err := h.embeds.Verify(token)
	switch {
	case errors.Is(err, service.ErrEmbedDisabled):
		return service.EmbedClaims{}, huma.Error404NotFound("embed is not enabled")
	case errors.Is(err, service.ErrEmbedExpired):
		return service.EmbedClaims{}, embedExpiredError{Status: "expired"}
	case err != nil:
		return service.EmbedClaims{}, huma.Error401Unauthorized("invalid embed token")
	}

	if err := h.allowEmbed(ctx, claims.UserID.String()); err != nil {
		return service.EmbedClaims{}, err
	}

	return claims, nil
}

func (h *EmbedHandler) allowEmbed(ctx context.Context, key string) error {
	if h.limiter == nil {
		return nil
	}

	decision, err := h.limiter.Allow(ctx, embedRateLimit, key)
	if err != nil {
		slog.ErrorContext(ctx, "embed rate limit", "err", err)

		return huma.Error500InternalServerError("internal error")
	}

	if !decision.Allowed {
		return httpkit.Throttled(&errs.ThrottledError{RetryAfter: decision.RetryAfter}, "Too many requests.")
	}

	return nil
}

func bearerHeader(header string) (string, bool) {
	scheme, token, found := strings.Cut(header, " ")
	if !found || !strings.EqualFold(scheme, "Bearer") || strings.TrimSpace(token) == "" {
		return "", false
	}

	return strings.TrimSpace(token), true
}
