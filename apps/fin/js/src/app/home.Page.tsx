import { Link, Outlet } from "react-router";

import { EmptyState } from "@forthepeople/ui/components/empty-state";
import { Page } from "@forthepeople/ui/components/page";
import { QueryContent } from "@forthepeople/ui/components/query-content";
import { ListSkeleton, LoadingRegion } from "@forthepeople/ui/components/skeletons";
import { Button } from "@forthepeople/ui/components/ui/button";

import { AccountsOverview } from "@/app/_components/home/accounts-overview";
import { ActivityCardSkeleton } from "@/app/_components/home/activity-skeleton";
import { SummaryCardSkeleton } from "@/components/skeletons";
import { useCashAccounts } from "@/lib/queries/accounts";

function HomeContent() {
  const accounts = useCashAccounts();

  return (
    <QueryContent
      query={accounts}
      skeleton={
        <LoadingRegion label="Loading accounts">
          <SummaryCardSkeleton stats change chart="area" rangePicker />
          <ActivityCardSkeleton />
          <ListSkeleton header rows={4} />
        </LoadingRegion>
      }
      isEmpty={(data) => data.length === 0}
      empty={
        <EmptyState
          title="No accounts yet"
          description="Connect a bank to see your balances here."
          action={
            <Button asChild>
              <Link to="/connections">Connect a bank</Link>
            </Button>
          }
        />
      }
    >
      {(data) => (
        <AccountsOverview
          accounts={data}
          hasMore={accounts.hasNextPage}
          loadingMore={accounts.isFetchingNextPage}
          onLoadMore={accounts.fetchNextPage}
        />
      )}
    </QueryContent>
  );
}

export function HomePage() {
  return (
    <Page title="Home">
      <HomeContent />
      <Outlet />
    </Page>
  );
}
