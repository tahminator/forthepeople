import { useQueryClient } from "@tanstack/react-query";
import { useEffect } from "react";

import { hydrateEventCache, subscribeEventCache } from "@/lib/event-cache";

export function useEventCache(userId: string | undefined): void {
  const queryClient = useQueryClient();

  useEffect(() => {
    if (userId === undefined || userId === "") {
      return () => {};
    }

    const controller = new AbortController();
    const unsubscribe = subscribeEventCache(queryClient, userId);

    void hydrateEventCache(queryClient, userId, controller.signal);

    return () => {
      controller.abort();
      unsubscribe();
    };
  }, [queryClient, userId]);
}
