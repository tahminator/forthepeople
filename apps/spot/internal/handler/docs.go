package handler

import (
	"github.com/tahminator/forthepeople/apps/spot/internal/domain"
	"github.com/tahminator/forthepeople/internal/oauth"
)

const TermsDescription = "Records that the user agrees the operator keeps access to their Spotify account only to run spot for them. Every other endpoint answers 403 until the current terms are accepted."

func ScopeDescriptions() map[oauth.Scope]string {
	return map[oauth.Scope]string{
		domain.ScopeRead:    "See what is playing on your Spotify account",
		domain.ScopeControl: "Search Spotify, see your devices, and change what plays and where",
	}
}
