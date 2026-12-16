import { useQueryClient } from "@tanstack/react-query";
import { useEffect, useState } from "react";

import { clearEventCache, getEventCacheStats } from "@/lib/event-cache";
import type { EventCacheStats } from "@/lib/event-cache";
import { useMe } from "@/lib/queries/me";

const cachedKeys = [
  ["get", "/api/events"],
  ["get", "/api/events/{eventId}"],
  ["get", "/api/calendars"],
] as const;

interface EventCacheStatsState {
  stats: EventCacheStats | null;
  clearing: boolean;
}

const initialState: EventCacheStatsState = {
  stats: null,
  clearing: false,
};

export function useEventCacheStats(userId?: string) {
  const queryClient = useQueryClient();
  const me = useMe();
  const activeUserId = userId ?? me.data?.id;
  const [state, setState] = useState<EventCacheStatsState>(initialState);

  useEffect(() => {
    let active = true;

    if (activeUserId === undefined || activeUserId === "") {
      return () => {
        active = false;
      };
    }

    async function load(id: string) {
      const stats = await getEventCacheStats(id);

      if (active) {
        setState({ stats, clearing: false });
      }
    }

    void load(activeUserId);

    return () => {
      active = false;
    };
  }, [activeUserId]);

  const clear = async () => {
    if (activeUserId === undefined || activeUserId === "" || state.clearing) {
      return;
    }

    setState((current) => ({ ...current, clearing: true }));

    try {
      for (const queryKey of cachedKeys) {
        queryClient.removeQueries({ queryKey });
      }

      await clearEventCache(activeUserId);
      const stats = await getEventCacheStats(activeUserId);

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
