import type { RefObject } from "react";
import { useRef } from "react";

import { delay } from "@/lib/delay";
import { settleTime, slide } from "@/lib/gestures/motion";
import type { PanEnd } from "@/lib/gestures/pan";
import { usePan } from "@/lib/hooks/use-pan";
import { player } from "@/lib/player/player";

const flickVelocity = 0.4;
const flickDistance = 24;
const longestWaitMs = 900;

function songChange(): Promise<void> {
  const before = player.getSnapshot().track?.uri;
  const { promise, resolve } = Promise.withResolvers<null>();
  const stop = player.subscribe(() => {
    if (player.getSnapshot().track?.uri !== before) {
      resolve(null);
    }
  });

  return Promise.race([promise, delay(longestWaitMs)]).then(stop);
}

function passes({ delta, velocity }: PanEnd, width: number): boolean {
  const flicked =
    Math.abs(delta) > flickDistance &&
    Math.abs(velocity) > flickVelocity &&
    Math.sign(velocity) === Math.sign(delta);

  return flicked || Math.abs(delta) > width * 0.3;
}

async function carryAway(element: HTMLElement, { delta, velocity }: PanEnd): Promise<void> {
  const width = element.offsetWidth;
  const away = Math.sign(delta) * width * 1.1;
  const ms = settleTime(away - delta, velocity);

  slide(element, { axis: "x", offset: away, ms });
  await delay(ms);

  const changed = songChange();

  void player.skip(delta < 0 ? "next" : "previous");
  await changed;

  slide(element, { axis: "x", offset: -away });
  element.getBoundingClientRect();
  slide(element, { axis: "x", offset: 0, ms: settleTime(away, 0) });
}

export function useSwipeSkip(ref: RefObject<HTMLElement | null>, enabled = true): void {
  const busy = useRef(false);

  usePan(
    ref,
    {
      axis: "x",
      canStart: () => !busy.current,
      onMove: (delta) => {
        if (ref.current !== null) {
          slide(ref.current, { axis: "x", offset: delta });
        }
      },
      onEnd: (end) => {
        const { current } = ref;

        if (current === null) {
          return;
        }

        if (!passes(end, current.offsetWidth)) {
          slide(current, { axis: "x", offset: 0, ms: settleTime(end.delta, end.velocity) });

          return;
        }

        busy.current = true;
        void carryAway(current, end).finally(() => {
          busy.current = false;
        });
      },
    },
    enabled,
  );
}
