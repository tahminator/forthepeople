import { PlugIcon } from "lucide-react";

import { EmptyState } from "@forthepeople/ui/components/empty-state";
import { QueryContent } from "@forthepeople/ui/components/query-content";

import { GrantList, GrantListSkeleton } from "@/app/apps/_components/grant-list";
import { McpEndpoints } from "@/app/apps/_components/mcp-endpoints";
import { Screen } from "@/components/screen";
import { useMe } from "@/lib/queries/me";
import { useGrants } from "@/lib/queries/oauth";
import type { AppAccess } from "@/lib/types/api";

function ConnectedApps({ apps }: { apps: AppAccess[] }) {
  const grants = useGrants();

  return (
    <QueryContent
      query={grants}
      skeleton={<GrantListSkeleton />}
      errorTitle="Couldn’t load connected apps"
      isEmpty={(items) => items.length === 0}
      empty={
        <EmptyState
          icon={<PlugIcon />}
          title="No apps connected"
          description="Add one of the URLs above to an AI app such as Claude to let it use that app for you."
        />
      }
    >
      {(items) => (
        <GrantList
          apps={apps}
          grants={items}
          hasMore={grants.hasNextPage}
          loadingMore={grants.isFetchingNextPage}
          onLoadMore={grants.fetchNextPage}
        />
      )}
    </QueryContent>
  );
}

export function AppsPage() {
  const me = useMe();
  const apps = me.data?.apps ?? [];

  return (
    <Screen title="Connected apps" back={{ to: "/", label: "Account" }}>
      <McpEndpoints apps={apps} />
      <ConnectedApps apps={apps} />
    </Screen>
  );
}
