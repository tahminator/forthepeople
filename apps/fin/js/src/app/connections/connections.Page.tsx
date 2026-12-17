import { Outlet } from "react-router";

import { EmptyState } from "@forthepeople/ui/components/empty-state";
import { Page } from "@forthepeople/ui/components/page";
import { QueryContent } from "@forthepeople/ui/components/query-content";

import { ConnectBankButton } from "@/app/connections/_components/connect-bank-button";
import {
  ConnectionList,
  ConnectionListSkeleton,
} from "@/app/connections/_components/connection-list";
import { ConnectionUsage } from "@/app/connections/_components/connection-usage";
import { useConnections } from "@/lib/queries/connections";

function ConnectionResults() {
  const connections = useConnections();

  return (
    <QueryContent
      query={connections}
      skeleton={<ConnectionListSkeleton />}
      isEmpty={(data) => data.length === 0}
      empty={
        <EmptyState
          title="No banks connected"
          description="Link your first bank or brokerage to start tracking."
          action={<ConnectBankButton labeled />}
        />
      }
    >
      {(data) => (
        <ConnectionList
          connections={data}
          hasMore={connections.hasNextPage}
          loadingMore={connections.isFetchingNextPage}
          onLoadMore={connections.fetchNextPage}
        />
      )}
    </QueryContent>
  );
}

export function ConnectionsPage() {
  return (
    <Page title="Connections" actions={<ConnectBankButton />}>
      <ConnectionUsage />
      <ConnectionResults />
      <Outlet />
    </Page>
  );
}
