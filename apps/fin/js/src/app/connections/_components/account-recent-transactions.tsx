import { ErrorState } from "@forthepeople/ui/components/error-state";
import { ListLinkRow, ListRow, ListSection } from "@forthepeople/ui/components/list-section";
import { Skeleton } from "@forthepeople/ui/components/ui/skeleton";
import { formatDate } from "@forthepeople/ui/lib/format";
import { cn } from "@forthepeople/ui/lib/utils";

import { accountTransactionPath } from "@/app/connections/_components/account-links";
import { formatMoney, isNegative } from "@/lib/format";
import { useTransactions } from "@/lib/queries/transactions";
import type { Transaction } from "@/lib/types/api";

const recentCount = 5;

function RecentTransactionRow({ transaction }: { transaction: Transaction }) {
  const date = formatDate(transaction.postedOn);

  return (
    <ListLinkRow
      to={accountTransactionPath(transaction.accountId, transaction.id)}
      state={{ title: transaction.merchantName ?? transaction.name }}
      preventScrollReset
      title={transaction.merchantName ?? transaction.name}
      subtitle={transaction.pending ? `Pending · ${date}` : date}
      trailing={
        <p
          className={cn(
            "shrink-0 type-body tabular-nums",
            isNegative(transaction.amount) ? null : "text-success",
          )}
        >
          {formatMoney(transaction.amount, transaction.currency)}
        </p>
      }
    />
  );
}

function RecentTransactionRows({ accountId }: { accountId: string }) {
  const transactions = useTransactions(accountId);

  if (transactions.isPending) {
    return (
      <ListRow>
        <div className="flex min-w-0 flex-1 flex-col gap-1.5">
          <Skeleton className="h-4 w-36" />
          <Skeleton className="h-3 w-20" />
        </div>
        <Skeleton className="h-4 w-16" />
      </ListRow>
    );
  }

  if (transactions.isError) {
    return (
      <ListRow>
        <ErrorState error={transactions.error} onRetry={transactions.refetch} />
      </ListRow>
    );
  }

  if (transactions.data.length === 0) {
    return (
      <ListRow className="type-subheadline text-muted-foreground">No transactions yet</ListRow>
    );
  }

  return (
    <>
      {transactions.data.slice(0, recentCount).map((transaction) => (
        <RecentTransactionRow key={transaction.id} transaction={transaction} />
      ))}
      <ListLinkRow
        to={{ pathname: "/transactions", search: new URLSearchParams({ accountId }).toString() }}
        title={<span className="text-primary">See all</span>}
        chevron
      />
    </>
  );
}

export function AccountRecentTransactions({ accountId }: { accountId: string }) {
  return (
    <ListSection header="Recent transactions">
      <RecentTransactionRows accountId={accountId} />
    </ListSection>
  );
}
