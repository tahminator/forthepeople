package handler

import (
	"math"
	"uuid"

	"github.com/tahminator/forthepeople/apps/cal/internal/service"
)

type SyncInput struct {
	Account string `query:"account" doc:"Account UUID or empty for all accounts"`
}

type SyncOutcome struct {
	AccountID         uuid.UUID `json:"accountId"`
	Outcome           string    `json:"outcome" enum:"synced,throttled,needs_reauth,failed"`
	RetryAfterSeconds *int      `json:"retryAfterSeconds,omitempty"`
}

type SyncResult struct {
	Results []SyncOutcome `json:"results" nullable:"false"`
}

type SyncOutput struct {
	Body SyncResult
}

func newSyncOutcome(result service.AccountSyncOutcome) SyncOutcome {
	out := SyncOutcome{
		AccountID: result.AccountID,
		Outcome:   string(result.Outcome),
	}

	if result.RetryAfter > 0 {
		seconds := max(int(math.Ceil(result.RetryAfter.Seconds())), 1)
		out.RetryAfterSeconds = &seconds
	}

	return out
}
