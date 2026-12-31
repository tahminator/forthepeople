import { useSyncExternalStore } from "react";

import { loggedPlays, subscribeToPlays } from "@/lib/player/play-log";
import { useRecentPlays } from "@/lib/queries/catalog";
import { recentItems } from "@/lib/recently-played";

export function useRecentlyPlayed() {
  const history = useRecentPlays();
  const log = useSyncExternalStore(subscribeToPlays, loggedPlays);

  return {
    ...history,
    data: history.data === undefined ? undefined : recentItems(history.data, log),
  };
}
