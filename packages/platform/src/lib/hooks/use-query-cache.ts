import { useQueryClient } from "@tanstack/react-query";
import { useEffect, useState } from "react";

import type { OfflineQueryCache } from "@forthepeople/platform/lib/query-cache";

const longestWaitMs = 500;

export function useQueryCache<Kind extends string>(
  cache: OfflineQueryCache<Kind>,
  userId: string | undefined,
): boolean {
  const queryClient = useQueryClient();
  const [readyFor, setReadyFor] = useState<string>();

  useEffect(() => {
    if (userId === undefined || userId === "") {
      return () => {};
    }

    const controller = new AbortController();
    const unsubscribe = cache.subscribe(queryClient, userId);

    const finish = () => {
      if (!controller.signal.aborted) {
        setReadyFor(userId);
      }
    };
    const timer = setTimeout(finish, longestWaitMs);

    void cache.hydrate(queryClient, userId, controller.signal).finally(finish);

    return () => {
      clearTimeout(timer);
      controller.abort();
      unsubscribe();
    };
  }, [cache, queryClient, userId]);

  return userId !== undefined && readyFor === userId;
}
