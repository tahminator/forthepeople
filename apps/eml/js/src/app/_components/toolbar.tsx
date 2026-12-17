import { PencilIcon } from "lucide-react";
import { Link } from "react-router";

import {
  ShellToolbar,
  ToolbarButton,
  ToolbarRefreshButton,
} from "@forthepeople/ui/components/shell-toolbar";
import { useSyncOnOpen } from "@forthepeople/ui/lib/hooks/use-sync-on-open";

import { useMailboxScope } from "@/lib/hooks/use-mailbox-scope";
import { composePath } from "@/lib/mail-folders";
import { useIsSyncing, useSync } from "@/lib/queries/sync";

export function Toolbar() {
  const scope = useMailboxScope();
  const sync = useSync();
  const syncing = useIsSyncing();
  const empty = scope.mailboxes.length === 0;

  useSyncOnOpen(!empty, () => {
    sync.mutate({ mailboxId: null, quiet: true });
  });

  return (
    <ShellToolbar
      actions={
        <>
          <ToolbarRefreshButton
            desktopOnly
            refreshing={syncing}
            disabled={empty}
            onRefresh={() => {
              sync.mutate({ mailboxId: scope.mailboxId });
            }}
          />
          {empty ? (
            <ToolbarButton aria-label="Compose" disabled>
              <PencilIcon />
            </ToolbarButton>
          ) : (
            <ToolbarButton asChild>
              <Link to={composePath(scope.mailboxId)} aria-label="Compose">
                <PencilIcon />
              </Link>
            </ToolbarButton>
          )}
        </>
      }
    />
  );
}
