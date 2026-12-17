import { ListLinkRow } from "@forthepeople/ui/components/list-section";
import { PagedListSection } from "@forthepeople/ui/components/paged-list-section";
import { QueryContent } from "@forthepeople/ui/components/query-content";
import { ListSkeleton, LoadingRegion } from "@forthepeople/ui/components/skeletons";
import { formatDate } from "@forthepeople/ui/lib/format";
import { cn } from "@forthepeople/ui/lib/utils";

import { formatMoney, isNegative } from "@/lib/format";
import type { InvestmentScope } from "@/lib/queries/investments";
import { useInvestmentTransactions } from "@/lib/queries/investments";
import type { InvestmentTransaction } from "@/lib/types/api";

function activityTitle(transaction: InvestmentTransaction): string {
  return transaction.ticker !== null &&
    transaction.ticker !== "" &&
    !transaction.ticker.startsWith("CUR:")
    ? `${transaction.ticker} · ${transaction.name}`
    : transaction.name;
}

function ActivityRow({ transaction }: { transaction: InvestmentTransaction }) {
  return (
    <ListLinkRow
      to={`/investments/transactions/${transaction.id}`}
      state={{ title: transaction.name }}
      preventScrollReset
      title={activityTitle(transaction)}
      subtitle={
        <span className="capitalize">
          {`${formatDate(transaction.postedOn)} · ${transaction.subtype} · ${transaction.accountName}`}
        </span>
      }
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

export function InvestmentActivity({ scope }: { scope: InvestmentScope }) {
  const transactions = useInvestmentTransactions(scope);

  return (
    <QueryContent
      query={transactions}
      skeleton={
        <LoadingRegion label="Loading activity">
          <ListSkeleton header rows={3} leading="none" />
        </LoadingRegion>
      }
      isEmpty={(data) => data.length === 0}
      empty={null}
    >
      {(data) => (
        <PagedListSection
          header="Activity"
          hasMore={transactions.hasNextPage}
          loadingMore={transactions.isFetchingNextPage}
          onLoadMore={transactions.fetchNextPage}
        >
          {data.map((transaction) => (
            <ActivityRow key={transaction.id} transaction={transaction} />
          ))}
        </PagedListSection>
      )}
    </QueryContent>
  );
}
