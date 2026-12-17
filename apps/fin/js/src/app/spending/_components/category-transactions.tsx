import { EmptyState } from "@forthepeople/ui/components/empty-state";
import { QueryContent } from "@forthepeople/ui/components/query-content";

import { TransactionListSkeleton } from "@/components/skeletons";
import { TransactionList } from "@/components/transaction-list";
import { useAllCashAccounts } from "@/lib/queries/accounts";
import { useCategoryTransactions } from "@/lib/queries/transactions";

export function CategoryTransactions({ category, hide }: { category: string; hide: string[] }) {
  const transactions = useCategoryTransactions(category, hide);
  const accounts = useAllCashAccounts();
  const accountsById = new Map(accounts.data?.map((account) => [account.id, account] as const));

  return (
    <QueryContent
      query={transactions}
      skeleton={<TransactionListSkeleton />}
      isEmpty={(data) => data.length === 0}
      empty={<EmptyState title="No transactions in this category" />}
    >
      {(data) => (
        <TransactionList
          transactions={data}
          accountsById={accountsById}
          basePath={`/spending/${category}`}
          hasMore={transactions.hasNextPage}
          loadingMore={transactions.isFetchingNextPage}
          onLoadMore={transactions.fetchNextPage}
        />
      )}
    </QueryContent>
  );
}
