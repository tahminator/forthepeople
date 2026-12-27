package handler

import (
	"github.com/tahminator/forthepeople/apps/sklcreds/internal/domain"
	"github.com/tahminator/forthepeople/internal/oauth"
)

const TermsDescription = "Records that the user agrees the operator keeps their school login only to run sklcreds for them. Every other endpoint answers 403 until the current terms are accepted."

func ScopeDescriptions() map[oauth.Scope]string {
	return map[oauth.Scope]string{
		domain.ScopeRead: "See your school email, password and current authenticator code",
	}
}
