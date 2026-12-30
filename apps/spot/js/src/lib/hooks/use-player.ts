import { useEffect, useState, useSyncExternalStore } from "react";

import { player } from "@/lib/player/player";
import { initialSnapshot, positionNow } from "@/lib/player/state";
import type { PlayerSnapshot } from "@/lib/player/state";

const tickMs = 500;

export function usePlayerValue<Value>(select: (snapshot: PlayerSnapshot) => Value): Value {
  return useSyncExternalStore(
    player.subscribe,
    () => select(player.getSnapshot()),
    () => select(initialSnapshot),
  );
}

export function usePlayer(): PlayerSnapshot {
  return useSyncExternalStore(player.subscribe, player.getSnapshot);
}

export function usePlayerConnection(): void {
  useEffect(() => {
    player.connect();

    return () => {
      player.close();
    };
  }, []);
}

export function usePlaybackPosition(): number {
  const snapshot = usePlayer();
  const [tick, setTick] = useState(0);
  const { paused } = snapshot;

  useEffect(() => {
    if (paused) {
      return () => {};
    }

    const timer = setInterval(() => {
      setTick(performance.now());
    }, tickMs);

    return () => {
      clearInterval(timer);
    };
  }, [paused]);

  return tick >= 0 ? positionNow(snapshot) : 0;
}
