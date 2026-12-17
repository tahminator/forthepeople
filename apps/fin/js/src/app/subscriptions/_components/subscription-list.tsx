import { EmptyState } from "@forthepeople/ui/components/empty-state";
import { QueryContent } from "@forthepeople/ui/components/query-content";
import { ListSkeleton, LoadingRegion } from "@forthepeople/ui/components/skeletons";
import { Card, CardContent } from "@forthepeople/ui/components/ui/card";
import { Skeleton } from "@forthepeople/ui/components/ui/skeleton";

import { CurrencyList } from "@/app/subscriptions/_components/currency-list";
import { useAllCashAccounts } from "@/lib/queries/accounts";
import { useSubscriptions } from "@/lib/queries/subscriptions";

export function SubscriptionList({ hide }: { hide: string[] }) {
  const subscriptions = useSubscriptions(hide);
  const accounts = useAllCashAccounts();
  const accountsById = new Map(accounts.data?.map((account) => [account.id, account] as const));

  return (
    <QueryContent
      query={subscriptions}
      skeleton={
        <LoadingRegion label="Loading subscriptions">
          <Card>
            <CardContent>
              <Skeleton className="h-8 w-32" />
            </CardContent>
          </Card>
          <ListSkeleton rows={4} leading="badge" />
        </LoadingRegion>
      }
      isEmpty={(data) => data.currencies.length === 0}
      empty={<EmptyState title="No subscriptions" />}
    >
      {({ currencies }) =>
        currencies.map((currency) => (
          <CurrencyList
            key={currency.currency}
            subscriptions={currency}
            accountsById={accountsById}
            hide={hide}
            showCurrency={currencies.length > 1}
          />
        ))
      }
    </QueryContent>
  );
}
