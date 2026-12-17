import { PlugIcon } from "lucide-react";

import { GrantList, GrantListSkeleton } from "@forthepeople/platform/components/apps/grant-list";
import { McpEndpoint } from "@forthepeople/platform/components/apps/mcp-endpoint";
import { useAppConfig } from "@forthepeople/platform/lib/app-config";
import { useGrants } from "@forthepeople/platform/lib/queries/oauth";
import { DetailPanel } from "@forthepeople/ui/components/detail-panel";
import { EmptyState } from "@forthepeople/ui/components/empty-state";
import { QueryContent } from "@forthepeople/ui/components/query-content";

export function AppsPage() {
  const { mcpReads } = useAppConfig().apps;
  const grants = useGrants();

  return (
    <DetailPanel title="MCP" backLabel="Settings" backTo="/settings">
      <McpEndpoint />
      <QueryContent
        query={grants}
        skeleton={<GrantListSkeleton />}
        errorTitle="Couldn’t load connected apps"
        isEmpty={(items) => items.length === 0}
        empty={
          <EmptyState
            icon={<PlugIcon />}
            title="No apps connected"
            description={`Add the URL above to an AI app such as Claude to let it read ${mcpReads}.`}
          />
        }
      >
        {(items) => (
          <GrantList
            grants={items}
            hasMore={grants.hasNextPage}
            loadingMore={grants.isFetchingNextPage}
            onLoadMore={grants.fetchNextPage}
          />
        )}
      </QueryContent>
    </DetailPanel>
  );
}
