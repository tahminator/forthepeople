package domain

import "github.com/tahminator/forthepeople/internal/ratelimit"

const (
	RateLimitScopeSync        ratelimit.Scope = "sync"
	RateLimitScopeMailboxTest ratelimit.Scope = "mailbox_test"
	RateLimitScopeSend        ratelimit.Scope = "send"
	RateLimitScopePackage     ratelimit.Scope = "package"
)
