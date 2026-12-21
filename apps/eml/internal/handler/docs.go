package handler

import (
	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/internal/oauth"
)

const TermsDescription = "Records that the user agrees the operator uses their mail data only to run eml for them. Every other endpoint answers 403 until the current terms are accepted."

func ScopeDescriptions() map[oauth.Scope]string {
	return map[oauth.Scope]string{
		domain.ScopeRead:     "Read your mailboxes, messages and unread counts. Assistants will read mail written by other people",
		domain.ScopeDraft:    "Create and edit drafts you can review in eml",
		domain.ScopeSend:     "Send new emails and drafts on your behalf",
		domain.ScopeOrganize: "Archive, trash, star and mark your mail read or unread",
	}
}
