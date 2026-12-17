package domain

import "github.com/tahminator/forthepeople/internal/ratelimit"

const (
	RateLimitScopeSync       ratelimit.Scope = "sync"
	RateLimitScopeEventWrite ratelimit.Scope = "event_write"
	RateLimitScopeEmbed      ratelimit.Scope = "embed"
)
