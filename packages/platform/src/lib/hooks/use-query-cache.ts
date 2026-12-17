import { useQueryClient } from "@tanstack/react-query";
import { useEffect } from "react";

import type { OfflineQueryCache } from "@forthepeople/platform/lib/query-cache";

export function useQueryCache<Kind extends string>(
  cache: OfflineQueryCache<Kind>,
  userId: string | undefined,
): void {
  const queryClient = useQueryClient();

  useEffect(() => {
    if (userId === undefined || userId === "") {
      return () => {};
    }

    const controller = new AbortController();
    const unsubscribe = cache.subscribe(queryClient, userId);

    void cache.hydrate(queryClient, userId, controller.signal);

    return () => {
      controller.abort();
      unsubscribe();
    };
  }, [cache, queryClient, userId]);
}
