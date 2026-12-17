import { EmptyState } from "@forthepeople/ui/components/empty-state";
import { QueryContent } from "@forthepeople/ui/components/query-content";

import { TransactionListSkeleton } from "@/components/skeletons";
import { TransactionList } from "@/components/transaction-list";
import { useAllCashAccounts } from "@/lib/queries/accounts";
import { useBudgetTransactions } from "@/lib/queries/budgets";
import type { Budget } from "@/lib/types/api";

function emptyTitle(budget: Budget, periodsAgo: number): string {
  const unit = budget.period === "weekly" ? "week" : "month";

  return periodsAgo === 0 ? `Nothing spent this ${unit}` : `Nothing spent that ${unit}`;
}

export function BudgetTransactions({ budget, periodsAgo }: { budget: Budget; periodsAgo: number }) {
  const transactions = useBudgetTransactions(budget.id, budget.periodStart);
  const accounts = useAllCashAccounts();
  const accountsById = new Map(accounts.data?.map((account) => [account.id, account] as const));

  return (
    <QueryContent
      query={transactions}
      skeleton={<TransactionListSkeleton />}
      isEmpty={(data) => data.length === 0}
      empty={
        <EmptyState
          title={emptyTitle(budget, periodsAgo)}
          description="Purchases that count toward this budget will show up here."
        />
      }
    >
      {(data) => (
        <TransactionList
          transactions={data}
          accountsById={accountsById}
          basePath={`/budgets/${budget.id}`}
          hasMore={transactions.hasNextPage}
          loadingMore={transactions.isFetchingNextPage}
          onLoadMore={transactions.fetchNextPage}
        />
      )}
    </QueryContent>
  );
}
