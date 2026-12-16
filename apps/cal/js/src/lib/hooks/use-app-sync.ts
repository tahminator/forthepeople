import { useEventCache } from "@/lib/hooks/use-event-cache";
import { usePullToRefresh } from "@/lib/hooks/use-pull-to-refresh";
import { usePushResync } from "@/lib/hooks/use-push-resync";
import { useSyncOnOpen } from "@/lib/hooks/use-sync-on-open";
import { useAccounts } from "@/lib/queries/accounts";
import { useMe } from "@/lib/queries/me";
import { useSyncAccounts } from "@/lib/queries/sync";

export function useAppSync() {
  const me = useMe();
  const termsAccepted = me.data?.termsAccepted === true;

  useEventCache(me.data?.id);
  usePushResync();

  const accounts = useAccounts();
  const sync = useSyncAccounts();
  const reauthAccount = accounts.data?.items.find((account) => account.status === "needs_reauth");

  useSyncOnOpen(termsAccepted && (accounts.data?.items.length ?? 0) > 0, () => {
    sync.mutate({});
  });

  const [pullRef, pull] = usePullToRefresh(() => sync.mutateAsync({}));

  return {
    pullRef,
    pull,
    syncing: sync.isPending,
    triggerSync: () => {
      sync.mutate({});
    },
    reauthAccount,
  };
}
