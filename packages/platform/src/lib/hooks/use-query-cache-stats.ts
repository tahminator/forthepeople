import { useQueryClient } from "@tanstack/react-query";
import { useEffect, useState } from "react";

import { useMe } from "@forthepeople/platform/lib/queries/me";
import type { OfflineQueryCache, QueryCacheStats } from "@forthepeople/platform/lib/query-cache";

interface QueryCacheStatsState<Kind extends string> {
  stats: QueryCacheStats<Kind> | null;
  clearing: boolean;
}

export function useQueryCacheStats<Kind extends string>(cache: OfflineQueryCache<Kind>) {
  const queryClient = useQueryClient();
  const userId = useMe().data?.id;
  const [state, setState] = useState<QueryCacheStatsState<Kind>>({ stats: null, clearing: false });

  useEffect(() => {
    let active = true;

    if (userId === undefined || userId === "") {
      return () => {
        active = false;
      };
    }

    async function load(id: string) {
      const stats = await cache.stats(id);

      if (active) {
        setState({ stats, clearing: false });
      }
    }

    void load(userId);

    return () => {
      active = false;
    };
  }, [cache, userId]);

  const clear = async () => {
    if (userId === undefined || userId === "" || state.clearing) {
      return;
    }

    setState((current) => ({ ...current, clearing: true }));

    try {
      for (const kind of Object.values<{ path: string }>(cache.kinds)) {
        queryClient.removeQueries({ queryKey: ["get", kind.path] });
      }

      await cache.clear(userId);
      const stats = await cache.stats(userId);

      setState({ stats, clearing: false });
    } catch (error) {
      setState((current) => ({ ...current, clearing: false }));
      throw error;
    }
  };

  return {
    stats: state.stats,
    clearing: state.clearing,
    clear,
  };
}
