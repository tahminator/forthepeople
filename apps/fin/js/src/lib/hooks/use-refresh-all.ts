import { toast } from "sonner";

import { errorMessage } from "@forthepeople/ui/lib/errors";

import { useSyncAll } from "@/lib/queries/connections";

export function useRefreshAll() {
  const syncAll = useSyncAll();

  return {
    refreshing: syncAll.isPending,
    refresh: async () => {
      try {
        const summary = await syncAll.mutateAsync({});

        if (summary.failed > 0) {
          toast.error(
            `${summary.failed} connection${summary.failed === 1 ? "" : "s"} failed to refresh`,
          );
        }
      } catch (error) {
        toast.error("Refresh failed", { description: errorMessage(error) });
      }
    },
  };
}
