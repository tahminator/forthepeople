import { useSyncExternalStore } from "react";

import { lineAt } from "@/lib/lyrics/lines";
import type { LyricLine } from "@/lib/lyrics/lines";
import { player } from "@/lib/player/player";
import { positionNow } from "@/lib/player/state";

const checkMs = 100;

function subscribe(onChange: () => void): () => void {
  const unsubscribe = player.subscribe(onChange);
  const timer = setInterval(onChange, checkMs);

  return () => {
    unsubscribe();
    clearInterval(timer);
  };
}

export function useCurrentLine(lines: LyricLine[]): number {
  return useSyncExternalStore(subscribe, () => lineAt(lines, positionNow(player.getSnapshot())));
}
