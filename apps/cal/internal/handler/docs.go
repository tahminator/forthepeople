package handler

import (
	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
	"github.com/tahminator/forthepeople/internal/oauth"
)

const TermsDescription = "Records that the user agrees the operator uses their mail data only to run cal for them. Every other endpoint answers 403 until the current terms are accepted."

func ScopeDescriptions() map[oauth.Scope]string {
	return map[oauth.Scope]string{
		domain.ScopeRead:  "Read your calendars and events. Assistants will read events created by other people",
		domain.ScopeDraft: "Create and edit event drafts you can review in cal",
		domain.ScopeWrite: "Create and update events, and answer invitations on your behalf",
		domain.ScopeEmbed: "Mint short-lived calendar embed tokens for reading and RSVPing to single events",
	}
}
