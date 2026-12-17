import { Link } from "react-router";

import { EmptyState } from "@forthepeople/ui/components/empty-state";
import { QueryContent } from "@forthepeople/ui/components/query-content";
import { Button } from "@forthepeople/ui/components/ui/button";

import { TransactionListSkeleton } from "@/components/skeletons";
import { TransactionList } from "@/components/transaction-list";
import { useAllCashAccounts } from "@/lib/queries/accounts";
import { useTransactions } from "@/lib/queries/transactions";
import { isSearching } from "@/lib/transaction-search";
import type { TransactionSearch } from "@/lib/transaction-search";

export function TransactionResults({
  accountId,
  excludeAccountId,
  search,
}: {
  accountId: string | undefined;
  excludeAccountId: string[];
  search: TransactionSearch;
}) {
  const transactions = useTransactions(accountId, excludeAccountId, search);
  const accounts = useAllCashAccounts();
  const accountsById = new Map(accounts.data?.map((account) => [account.id, account] as const));

  return (
    <QueryContent
      query={transactions}
      skeleton={<TransactionListSkeleton />}
      isEmpty={(data) => data.length === 0}
      empty={
        <NoTransactions searching={isSearching(search)} filtered={excludeAccountId.length > 0} />
      }
    >
      {(data) => (
        <TransactionList
          transactions={data}
          accountsById={accountsById}
          basePath="/transactions"
          hasMore={transactions.hasNextPage}
          loadingMore={transactions.isFetchingNextPage}
          onLoadMore={transactions.fetchNextPage}
        />
      )}
    </QueryContent>
  );
}

function NoTransactions({ searching, filtered }: { searching: boolean; filtered: boolean }) {
  if (searching) {
    return (
      <EmptyState
        title="No matching transactions"
        description="Try fewer words, a wider date range or a different amount."
      />
    );
  }

  return filtered ? (
    <EmptyState
      title="No transactions in the shown accounts"
      description="Some accounts are hidden by the filter."
      action={
        <Button variant="outline" asChild>
          <Link to="/transactions">Show all accounts</Link>
        </Button>
      }
    />
  ) : (
    <EmptyState title="No transactions yet" />
  );
}
