import { useQueryClient } from "@tanstack/react-query";
import { useEffect, useState } from "react";

import { clearMailCache, getMailCacheStats } from "@/lib/mail-cache";
import type { MailCacheStats } from "@/lib/mail-cache";
import { useMe } from "@/lib/queries/me";
import { bodyKey, threadsKey } from "@/lib/queries/thread-cache";

const threadDetailKey = ["get", "/api/threads/{threadId}"] as const;

interface MailCacheStatsState {
  stats: MailCacheStats | null;
  clearing: boolean;
}

const initialState: MailCacheStatsState = {
  stats: null,
  clearing: false,
};

export function useMailCacheStats(userId?: string) {
  const queryClient = useQueryClient();
  const me = useMe();
  const activeUserId = userId ?? me.data?.id;
  const [state, setState] = useState<MailCacheStatsState>(initialState);

  useEffect(() => {
    let active = true;

    if (activeUserId === undefined || activeUserId === "") {
      return () => {
        active = false;
      };
    }

    async function load(id: string) {
      const stats = await getMailCacheStats(id);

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
      queryClient.removeQueries({ queryKey: threadsKey });
      queryClient.removeQueries({ queryKey: threadDetailKey });
      queryClient.removeQueries({ queryKey: bodyKey });
      await clearMailCache(activeUserId);
      const stats = await getMailCacheStats(activeUserId);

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
