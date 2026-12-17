package metrics

type SyncTrigger int

const (
	SyncTriggerLink SyncTrigger = iota
	SyncTriggerManual
	SyncTriggerScheduled
	SyncTriggerReauth
	SyncTriggerAccountSelection
	SyncTriggerMCP
)

func (t SyncTrigger) String() string {
	switch t {
	case SyncTriggerLink:
		return "link"
	case SyncTriggerManual:
		return "manual"
	case SyncTriggerScheduled:
		return "scheduled"
	case SyncTriggerReauth:
		return "reauth"
	case SyncTriggerAccountSelection:
		return "account_selection"
	case SyncTriggerMCP:
		return "mcp"
	}

	return "unknown"
}

func allSyncTriggers() []SyncTrigger {
	return []SyncTrigger{SyncTriggerLink, SyncTriggerManual, SyncTriggerScheduled, SyncTriggerReauth, SyncTriggerAccountSelection, SyncTriggerMCP}
}

type SyncOutcome int

const (
	SyncOutcomeSuccess SyncOutcome = iota
	SyncOutcomeReauthRequired
	SyncOutcomeError
	SyncOutcomeThrottled
)

func (o SyncOutcome) String() string {
	switch o {
	case SyncOutcomeSuccess:
		return "success"
	case SyncOutcomeReauthRequired:
		return "reauth_required"
	case SyncOutcomeError:
		return "error"
	case SyncOutcomeThrottled:
		return "throttled"
	}

	return "unknown"
}

func allSyncOutcomes() []SyncOutcome {
	return []SyncOutcome{SyncOutcomeSuccess, SyncOutcomeReauthRequired, SyncOutcomeError, SyncOutcomeThrottled}
}

type ScheduledRunOutcome int

const (
	ScheduledRunSuccess ScheduledRunOutcome = iota
	ScheduledRunPartialFailure
	ScheduledRunFailure
)

func (o ScheduledRunOutcome) String() string {
	switch o {
	case ScheduledRunSuccess:
		return "success"
	case ScheduledRunPartialFailure:
		return "partial_failure"
	case ScheduledRunFailure:
		return "failure"
	}

	return "unknown"
}

func allScheduledRunOutcomes() []ScheduledRunOutcome {
	return []ScheduledRunOutcome{ScheduledRunSuccess, ScheduledRunPartialFailure, ScheduledRunFailure}
}

type Provider int

const (
	ProviderPlaid Provider = iota
)

func (p Provider) String() string {
	if p == ProviderPlaid {
		return "plaid"
	}

	return "unknown"
}

func allProviders() []Provider {
	return []Provider{ProviderPlaid}
}

type ProviderOperation int

const (
	OperationCreateLinkToken ProviderOperation = iota
	OperationCreateUpdateLinkToken
	OperationExchange
	OperationAccounts
	OperationSyncTransactions
	OperationRemove
	OperationInstitution
	OperationInvestmentHoldings
	OperationInvestmentTransactions
	OperationRecurringTransactions
)

func (o ProviderOperation) String() string {
	switch o {
	case OperationCreateLinkToken:
		return "create_link_token"
	case OperationCreateUpdateLinkToken:
		return "create_update_link_token"
	case OperationExchange:
		return "exchange"
	case OperationAccounts:
		return "accounts"
	case OperationSyncTransactions:
		return "sync_transactions"
	case OperationRemove:
		return "remove"
	case OperationInstitution:
		return "institution"
	case OperationInvestmentHoldings:
		return "investment_holdings"
	case OperationInvestmentTransactions:
		return "investment_transactions"
	case OperationRecurringTransactions:
		return "recurring_transactions"
	}

	return "unknown"
}

func allProviderOperations() []ProviderOperation {
	return []ProviderOperation{OperationCreateLinkToken, OperationCreateUpdateLinkToken, OperationExchange, OperationAccounts, OperationSyncTransactions, OperationRemove, OperationInstitution, OperationInvestmentHoldings, OperationInvestmentTransactions, OperationRecurringTransactions}
}

type ConnectionStatus int

const (
	ConnectionStatusActive ConnectionStatus = iota
	ConnectionStatusNeedsReauth
	ConnectionStatusOther
)

func (s ConnectionStatus) String() string {
	switch s {
	case ConnectionStatusActive:
		return "active"
	case ConnectionStatusNeedsReauth:
		return "needs_reauth"
	case ConnectionStatusOther:
		return "other"
	}

	return "unknown"
}

func allConnectionStatuses() []ConnectionStatus {
	return []ConnectionStatus{ConnectionStatusActive, ConnectionStatusNeedsReauth, ConnectionStatusOther}
}
