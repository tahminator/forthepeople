import { useEffect, useEffectEvent } from "react";
import type { RefObject } from "react";

import { attachPan } from "@/lib/gestures/pan";
import type { PanOptions } from "@/lib/gestures/pan";

export function usePan(ref: RefObject<HTMLElement | null>, options: PanOptions, enabled = true) {
  const { axis } = options;
  const canStart = useEffectEvent((target: Element) => options.canStart?.(target) !== false);
  const canLock = useEffectEvent((delta: number) => options.canLock?.(delta) !== false);
  const onStart = useEffectEvent(() => options.onStart?.());
  const onMove = useEffectEvent(options.onMove);
  const onEnd = useEffectEvent(options.onEnd);

  useEffect(() => {
    const { current } = ref;

    if (!enabled || current === null) {
      return () => {};
    }

    return attachPan(current, {
      axis,
      canStart: (target) => canStart(target),
      canLock: (delta) => canLock(delta),
      onStart: () => {
        onStart();
      },
      onMove: (delta) => {
        onMove(delta);
      },
      onEnd: (end) => {
        onEnd(end);
      },
    });
  }, [ref, axis, enabled]);
}
