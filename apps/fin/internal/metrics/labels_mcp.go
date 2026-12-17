package metrics

type MCPTool int

const (
	ToolListConnections MCPTool = iota
	ToolListAccounts
	ToolGetBalances
	ToolSearchTransactions
	ToolGetTransaction
	ToolListFacets
	ToolAggregateTransactions
	ToolCashFlow
	ToolFindRecurring
	ToolListInvestmentHoldings
	ToolSearchInvestmentTransactions
	ToolGetInvestmentPerformance
	ToolRefreshData
	ToolListBudgets
	ToolSetTransactionCategory
	ToolCreateBudget
	ToolUpdateBudget
	ToolSetSubscription
)

func (t MCPTool) String() string {
	switch t {
	case ToolListConnections:
		return "list_connections"
	case ToolListAccounts:
		return "list_accounts"
	case ToolGetBalances:
		return "get_balances"
	case ToolSearchTransactions:
		return "search_transactions"
	case ToolGetTransaction:
		return "get_transaction"
	case ToolListFacets:
		return "list_facets"
	case ToolAggregateTransactions:
		return "aggregate_transactions"
	case ToolCashFlow:
		return "cash_flow"
	case ToolFindRecurring:
		return "find_recurring"
	case ToolListInvestmentHoldings:
		return "list_investment_holdings"
	case ToolSearchInvestmentTransactions:
		return "search_investment_transactions"
	case ToolGetInvestmentPerformance:
		return "get_investment_performance"
	case ToolRefreshData:
		return "refresh_data"
	case ToolListBudgets:
		return "list_budgets"
	case ToolSetTransactionCategory:
		return "set_transaction_category"
	case ToolCreateBudget:
		return "create_budget"
	case ToolUpdateBudget:
		return "update_budget"
	case ToolSetSubscription:
		return "set_subscription"
	}

	return "unknown"
}

func AllMCPTools() []MCPTool {
	return []MCPTool{
		ToolListConnections,
		ToolListAccounts,
		ToolGetBalances,
		ToolSearchTransactions,
		ToolGetTransaction,
		ToolListFacets,
		ToolAggregateTransactions,
		ToolCashFlow,
		ToolFindRecurring,
		ToolListInvestmentHoldings,
		ToolSearchInvestmentTransactions,
		ToolGetInvestmentPerformance,
		ToolRefreshData,
		ToolListBudgets,
		ToolSetTransactionCategory,
		ToolCreateBudget,
		ToolUpdateBudget,
		ToolSetSubscription,
	}
}
