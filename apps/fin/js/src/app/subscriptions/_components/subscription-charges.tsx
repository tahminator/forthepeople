import { QueryContent } from "@forthepeople/ui/components/query-content";

import { TransactionListSkeleton } from "@/components/skeletons";
import { TransactionList } from "@/components/transaction-list";
import { useAllCashAccounts } from "@/lib/queries/accounts";
import { useSubscriptionTransactions } from "@/lib/queries/transactions";

export function SubscriptionCharges({ subscriptionId }: { subscriptionId: string }) {
  const transactions = useSubscriptionTransactions(subscriptionId);
  const accounts = useAllCashAccounts();
  const accountsById = new Map(accounts.data?.map((account) => [account.id, account] as const));

  return (
    <QueryContent query={transactions} skeleton={<TransactionListSkeleton />}>
      {(data) => (
        <TransactionList
          transactions={data}
          accountsById={accountsById}
          basePath={`/subscriptions/${subscriptionId}`}
          hasMore={transactions.hasNextPage}
          loadingMore={transactions.isFetchingNextPage}
          onLoadMore={transactions.fetchNextPage}
        />
      )}
    </QueryContent>
  );
}
