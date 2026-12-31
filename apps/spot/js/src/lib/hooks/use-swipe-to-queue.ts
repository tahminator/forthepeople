import { useEffect } from "react";
import type { RefObject } from "react";

import { settleTime, slide } from "@/lib/gestures/motion";
import { attachPan } from "@/lib/gestures/pan";
import { queueTrack } from "@/lib/player/queue-track";
import type { Track } from "@/lib/spotify/models";

const queueDistance = 72;

function pull(delta: number): number {
  return delta <= queueDistance ? Math.max(0, delta) : queueDistance + (delta - queueDistance) / 4;
}

export function useSwipeToQueue(ref: RefObject<HTMLElement | null>, track: Track): void {
  useEffect(() => {
    const row = ref.current?.closest("li");

    if (row === null || row === undefined) {
      return () => {};
    }

    return attachPan(row, {
      axis: "x",
      canLock: (delta) => delta > 0,
      onMove: (delta) => {
        row.dataset["swiping"] = "true";
        row.dataset["armed"] = String(delta >= queueDistance);
        slide(row, { axis: "x", offset: pull(delta) });
      },
      onEnd: ({ delta, velocity }) => {
        slide(row, { axis: "x", offset: 0, ms: settleTime(delta, velocity) });

        if (delta >= queueDistance) {
          void queueTrack(track);
        }
      },
    });
  }, [ref, track]);
}
