import { useQueryClient } from "@tanstack/react-query";
import { useEffect } from "react";

import { hydrateMailCache, subscribeMailCache } from "@/lib/mail-cache";

export function useMailCache(userId: string | undefined): void {
  const queryClient = useQueryClient();

  useEffect(() => {
    if (userId === undefined || userId === "") {
      return () => {};
    }

    const controller = new AbortController();
    const unsubscribe = subscribeMailCache(queryClient, userId);

    void hydrateMailCache(queryClient, userId, controller.signal);

    return () => {
      controller.abort();
      unsubscribe();
    };
  }, [queryClient, userId]);
}
