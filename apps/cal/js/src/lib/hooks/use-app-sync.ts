import { usePushResync } from "@forthepeople/platform/lib/hooks/use-push-resync";
import { useQueryCache } from "@forthepeople/platform/lib/hooks/use-query-cache";
import { useMe } from "@forthepeople/platform/lib/queries/me";
import { useSyncOnOpen } from "@forthepeople/ui/lib/hooks/use-sync-on-open";

import { eventCache } from "@/lib/event-cache";
import { useAccounts } from "@/lib/queries/accounts";
import { useSyncAccounts } from "@/lib/queries/sync";

export function useAppSync() {
  const me = useMe();
  const termsAccepted = me.data?.termsAccepted === true;

  useQueryCache(eventCache, me.data?.id);
  usePushResync();

  const accounts = useAccounts();
  const sync = useSyncAccounts();
  const reauthAccount = accounts.data?.items.find((account) => account.status === "needs_reauth");

  useSyncOnOpen(termsAccepted && (accounts.data?.items.length ?? 0) > 0, () => {
    sync.mutate({});
  });

  return {
    refresh: () => sync.mutateAsync({}),
    syncing: sync.isPending,
    triggerSync: () => {
      sync.mutate({});
    },
    reauthAccount,
  };
}
