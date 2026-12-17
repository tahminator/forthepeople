package handler

import (
	"github.com/tahminator/forthepeople/apps/fin/internal/domain"
	"github.com/tahminator/forthepeople/internal/oauth"
)

const TermsDescription = "Records that the user agrees the operator uses their provider keys and data only to run fin for them. Every other endpoint and the MCP server answer 403 until the current terms are accepted."

func ScopeDescriptions() map[oauth.Scope]string {
	return map[oauth.Scope]string{
		domain.ScopeRead:  "Read connections, accounts, balances and transactions",
		domain.ScopeSync:  "Refresh already-linked connections (subject to the sync cooldown)",
		domain.ScopeWrite: "Change transaction categories, create and edit budgets, and mark subscriptions",
	}
}
