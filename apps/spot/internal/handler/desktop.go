package handler

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/forthepeople/apps/spot/internal/service"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/session"
)

const (
	desktopCookie     = "spot_desktop_login"
	desktopCookiePath = "/auth/google/callback"
	desktopCookieSize = 6
	lowestPort        = 1024
	highestPort       = 65535
)

var randomValuePattern = regexp.MustCompile(`^[A-Za-z0-9_-]{43}$`)

type DesktopHandler struct {
	desktop *service.DesktopService
	web     *session.AuthHandler
	cookies session.CookieConfig
}

type desktopLogin struct {
	port      string
	challenge string
	state     string
}

type DesktopSessionInput struct {
	Body struct {
		Code     string `json:"code" minLength:"1" maxLength:"1024" doc:"From the redirect to the desktop app"`
		Verifier string `json:"verifier" minLength:"43" maxLength:"128" doc:"PKCE verifier the desktop app started with"`
	}
}

type DesktopSession struct {
	Session string `json:"session" doc:"Session for the desktop app, with the same access as the cookie"`
}

type DesktopSessionOutput struct {
	CacheControl string `header:"Cache-Control"`
	Body         DesktopSession
}

func NewDesktopHandler(desktop *service.DesktopService, web *session.AuthHandler, cookies session.CookieConfig) *DesktopHandler {
	return &DesktopHandler{desktop: desktop, web: web, cookies: cookies}
}

func (h *DesktopHandler) RegisterPublic(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "create-desktop-session",
		Method:      http.MethodPost,
		Path:        "/api/auth/desktop-session",
		Summary:     "Finish a Google sign-in started by the desktop app",
		Tags:        []string{"auth"},
	}, h.exchange)
}

func (h *DesktopHandler) Login(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	if !query.Has("desktop_port") {
		h.web.Login(w, r)

		return
	}

	login := desktopLogin{port: query.Get("desktop_port"), challenge: query.Get("desktop_challenge"), state: query.Get("desktop_state")}

	if !login.valid() {
		http.Error(w, "This sign-in link is not from the spot desktop app.", http.StatusBadRequest)

		return
	}

	start := h.desktop.Begin()
	value := strings.Join([]string{
		start.Pending.State, start.Pending.Nonce, start.Pending.Verifier, login.port, login.challenge, login.state,
	}, session.OAuthCookieDivider)

	http.SetCookie(w, laxCookie(h.cookies, desktopCookie, desktopCookiePath, value, session.OAuthCookieMaxAge))
	http.Redirect(w, r, start.URL, http.StatusFound)
}

func (h *DesktopHandler) Callback(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	pending, login, ok := pendingDesktopLogin(r)
	if !ok || pending.State != query.Get("state") {
		h.web.Callback(w, r)

		return
	}

	http.SetCookie(w, laxCookie(h.cookies, desktopCookie, desktopCookiePath, "", -1))
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")

	code, browserSession, err := h.desktop.Complete(r.Context(), session.LoginCallback{
		Code:    query.Get("code"),
		State:   query.Get("state"),
		Pending: pending,
	}, login.challenge)
	if err != nil {
		reason := "failed"
		if errors.Is(err, errs.ErrNotAllowed) {
			reason = "not_allowed"
		}

		slog.WarnContext(r.Context(), "desktop login failed", "reason", reason, "err", err)
		login.redirect(w, r, "error", reason)

		return
	}

	http.SetCookie(w, h.cookies.Cookie(browserSession, int(h.desktop.BrowserSessionTTL()/time.Second)))
	login.redirect(w, r, "code", code)
}

func (h *DesktopHandler) exchange(ctx context.Context, input *DesktopSessionInput) (*DesktopSessionOutput, error) {
	created, err := h.desktop.Exchange(ctx, input.Body.Code, input.Body.Verifier)
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &DesktopSessionOutput{CacheControl: "no-store", Body: DesktopSession{Session: created.Reveal()}}, nil
}

func pendingDesktopLogin(r *http.Request) (session.PendingLogin, desktopLogin, bool) {
	cookie, err := r.Cookie(desktopCookie)
	if err != nil {
		return session.PendingLogin{}, desktopLogin{}, false
	}

	parts := strings.Split(cookie.Value, session.OAuthCookieDivider)
	if len(parts) != desktopCookieSize {
		return session.PendingLogin{}, desktopLogin{}, false
	}

	login := desktopLogin{port: parts[3], challenge: parts[4], state: parts[5]}

	return session.PendingLogin{State: parts[0], Nonce: parts[1], Verifier: parts[2]}, login, parts[0] != "" && login.valid()
}

func (l desktopLogin) valid() bool {
	port, err := strconv.Atoi(l.port)

	return err == nil && port >= lowestPort && port <= highestPort &&
		randomValuePattern.MatchString(l.challenge) && randomValuePattern.MatchString(l.state)
}

func (l desktopLogin) redirect(w http.ResponseWriter, r *http.Request, key, value string) {
	port, _ := strconv.Atoi(l.port)
	query := url.Values{key: {value}, "state": {l.state}}

	http.Redirect(w, r, fmt.Sprintf("http://127.0.0.1:%d/callback?%s", port, query.Encode()), http.StatusSeeOther)
}
