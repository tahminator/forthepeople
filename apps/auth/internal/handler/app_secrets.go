package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/tahminator/forthepeople/apps/auth/internal/service"
	"github.com/tahminator/forthepeople/internal/errs"
)

type AppSecretsHandler struct {
	keys *service.AppKeyService
}

func NewAppSecretsHandler(keys *service.AppKeyService) *AppSecretsHandler {
	return &AppSecretsHandler{keys: keys}
}

type googleClientBody struct {
	ClientID     string `json:"clientId"`
	ClientSecret string `json:"clientSecret"`
}

type appSecretsBody struct {
	App       string            `json:"app"`
	SecretKey string            `json:"secretKey"`
	Google    *googleClientBody `json:"google,omitempty"`
}

func (h *AppSecretsHandler) Get(w http.ResponseWriter, r *http.Request) {
	identity, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")

	secrets, err := h.keys.Secrets(r.Context(), identity)
	if errors.Is(err, errs.ErrNotAllowed) {
		slog.WarnContext(r.Context(), "app secrets refused", "err", err)
		http.Error(w, http.StatusText(http.StatusForbidden), http.StatusForbidden)

		return
	}

	if errors.Is(err, errs.ErrUnavailable) {
		slog.ErrorContext(r.Context(), "app secrets unavailable", "err", err)
		http.Error(w, err.Error(), http.StatusServiceUnavailable)

		return
	}

	if err != nil {
		slog.ErrorContext(r.Context(), "app secrets", "err", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)

		return
	}

	body := appSecretsBody{App: secrets.App, SecretKey: secrets.SecretKey.Reveal()}
	if secrets.Google != nil {
		body.Google = &googleClientBody{ClientID: secrets.Google.ClientID, ClientSecret: secrets.Google.ClientSecret.Reveal()}
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(body)
}
