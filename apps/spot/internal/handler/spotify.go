package handler

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/url"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/forthepeople/apps/spot/internal/domain"
	"github.com/tahminator/forthepeople/apps/spot/internal/service"
	"github.com/tahminator/forthepeople/apps/spot/internal/spotify"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/httpkit"
	"github.com/tahminator/forthepeople/internal/session"
	"github.com/tahminator/forthepeople/internal/users"
)

const (
	stateCookie       = "spot_spotify_oauth"
	handoffCookie     = "spot_spotify_session"
	connectCookiePath = "/spotify/"
	finishPath        = "/spotify/finish"
	connectPath       = "/connect"
)

type SessionResolver interface {
	ResolveSession(ctx context.Context, token string) (users.User, error)
}

type SpotifyHandler struct {
	spotify  *service.SpotifyService
	sessions SessionResolver
	cookies  session.CookieConfig
	clientID string
}

func NewSpotifyHandler(spotify *service.SpotifyService, sessions SessionResolver, cookies session.CookieConfig, clientID string) *SpotifyHandler {
	return &SpotifyHandler{spotify: spotify, sessions: sessions, cookies: cookies, clientID: clientID}
}

func (h *SpotifyHandler) Register(api huma.API) {
	tags := []string{"spotify"}

	huma.Register(api, huma.Operation{
		OperationID: "get-spotify",
		Method:      http.MethodGet,
		Path:        "/spotify",
		Summary:     "The connected Spotify account, if there is one",
		Tags:        tags,
		Security:    httpkit.CookieAuth,
	}, h.status)

	huma.Register(api, huma.Operation{
		OperationID:   "disconnect-spotify",
		Method:        http.MethodDelete,
		Path:          "/spotify",
		Summary:       "Forget the connected Spotify account",
		Tags:          tags,
		Security:      httpkit.CookieAuth,
		DefaultStatus: http.StatusNoContent,
	}, h.disconnect)

	huma.Register(api, huma.Operation{
		OperationID: "create-spotify-token",
		Method:      http.MethodPost,
		Path:        "/spotify/token",
		Summary:     "Get a short-lived Spotify access token for this browser",
		Tags:        tags,
		Security:    httpkit.CookieAuth,
	}, h.token)
}

func (h *SpotifyHandler) RegisterPublic(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "get-spotify-client",
		Method:      http.MethodGet,
		Path:        "/api/spotify/client",
		Summary:     "The Spotify app that the desktop app signs in with",
		Tags:        []string{"spotify"},
	}, h.client)
}

func (h *SpotifyHandler) client(context.Context, *struct{}) (*SpotifyClientOutput, error) {
	return &SpotifyClientOutput{Body: SpotifyClient{ClientID: h.clientID}}, nil
}

func (h *SpotifyHandler) status(ctx context.Context, _ *struct{}) (*SpotifyStatusOutput, error) {
	connection, err := h.spotify.Connection(ctx, users.Current(ctx).ID)
	if errors.Is(err, domain.ErrNotConnected) {
		return &SpotifyStatusOutput{}, nil
	}

	if err != nil {
		return nil, problem(ctx, err)
	}

	return &SpotifyStatusOutput{Body: SpotifyStatus{Account: newSpotifyAccount(connection)}}, nil
}

func (h *SpotifyHandler) disconnect(ctx context.Context, _ *struct{}) (*struct{}, error) {
	if err := h.spotify.Disconnect(ctx, users.Current(ctx).ID); err != nil {
		return nil, problem(ctx, err)
	}

	return nil, nil
}

func (h *SpotifyHandler) token(ctx context.Context, _ *struct{}) (*SpotifyTokenOutput, error) {
	token, err := h.spotify.AccessToken(ctx, users.Current(ctx).ID)
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &SpotifyTokenOutput{
		CacheControl: "no-store",
		Body:         SpotifyToken{AccessToken: token.Value.Reveal(), ExpiresAt: token.ExpiresAt},
	}, nil
}

func (h *SpotifyHandler) ConnectStart(w http.ResponseWriter, r *http.Request) {
	_, sessionToken, ok := h.browserUser(w, r, h.cookies.SessionName())
	if !ok {
		return
	}

	start := h.spotify.StartConnect()

	http.SetCookie(w, h.cookie(stateCookie, connectCookiePath, start.State, session.OAuthCookieMaxAge))
	http.SetCookie(w, h.cookie(handoffCookie, finishPath, sessionToken, session.OAuthCookieMaxAge))
	http.Redirect(w, r, start.URL, http.StatusFound)
}

func (h *SpotifyHandler) ConnectCallback(w http.ResponseWriter, r *http.Request) {
	forwardCallback(w, r, finishPath)
}

func (h *SpotifyHandler) ConnectFinish(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, h.cookie(stateCookie, connectCookiePath, "", -1))
	http.SetCookie(w, h.cookie(handoffCookie, finishPath, "", -1))

	user, _, ok := h.browserUser(w, r, h.cookies.SessionName(), handoffCookie)
	if !ok {
		return
	}

	query := r.URL.Query()

	if reason := query.Get("error"); reason != "" {
		if reason != "access_denied" {
			slog.WarnContext(r.Context(), "connect Spotify refused")
			redirectConnect(w, r, "failed")

			return
		}

		redirectConnect(w, r, "denied")

		return
	}

	pending := ""

	if cookie, err := r.Cookie(stateCookie); err == nil {
		pending = cookie.Value
	}

	err := h.spotify.FinishConnect(r.Context(), user.ID, service.ConnectCallback{
		Code:    query.Get("code"),
		State:   query.Get("state"),
		Pending: pending,
	})
	if err != nil {
		redirectConnect(w, r, connectFailure(r.Context(), err))

		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (h *SpotifyHandler) browserUser(w http.ResponseWriter, r *http.Request, cookieNames ...string) (users.User, string, bool) {
	token := ""

	for _, name := range cookieNames {
		if cookie, err := r.Cookie(name); err == nil {
			token = cookie.Value

			break
		}
	}

	if token == "" {
		http.Redirect(w, r, "/login", http.StatusSeeOther)

		return users.User{}, "", false
	}

	user, err := h.sessions.ResolveSession(r.Context(), token)
	if errors.Is(err, session.ErrUnauthenticated) {
		http.Redirect(w, r, "/login", http.StatusSeeOther)

		return users.User{}, "", false
	}

	if err != nil {
		slog.ErrorContext(r.Context(), "resolve session", "err", err)
		http.Error(w, "internal error", http.StatusInternalServerError)

		return users.User{}, "", false
	}

	if !user.AcceptedTermsSince(domain.TermsUpdatedAt) {
		http.Redirect(w, r, "/", http.StatusSeeOther)

		return users.User{}, "", false
	}

	return user, token, true
}

func (h *SpotifyHandler) cookie(name, path, value string, maxAge int) *http.Cookie {
	return &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     path,
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   h.cookies.Secure,
		SameSite: http.SameSiteLaxMode,
	}
}

func connectFailure(ctx context.Context, err error) string {
	reason := "failed"

	switch {
	case errors.Is(err, spotify.ErrAccountNotAllowed):
		reason = "not_allowed"
	case errors.Is(err, errs.ErrUnavailable), errors.Is(err, errs.ErrThrottled):
		reason = "unavailable"
	}

	slog.WarnContext(ctx, "connect Spotify failed", "reason", reason, "err", err)

	return reason
}

func redirectConnect(w http.ResponseWriter, r *http.Request, reason string) {
	http.Redirect(w, r, connectPath+"?"+url.Values{"error": {reason}}.Encode(), http.StatusSeeOther)
}
