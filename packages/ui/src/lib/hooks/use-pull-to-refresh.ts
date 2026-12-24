import { useEffect, useEffectEvent, useRef, useState } from "react";

const threshold = 64;
const maxPull = 140;
const holdDistance = 56;

type Phase = "idle" | "pulling" | "refreshing";

interface PullState {
  phase: Phase;
  distance: number;
}

const idle: PullState = { phase: "idle", distance: 0 };

function prefersReducedMotion(): boolean {
  return globalThis.matchMedia("(prefers-reduced-motion: reduce)").matches;
}

function pulled(startY: number, currentY: number): number {
  const raw = Math.max(0, currentY - startY);

  return maxPull * (1 - 1 / ((raw * 0.6) / maxPull + 1));
}

export function usePullToRefresh(onRefresh: () => Promise<unknown>, enabled = true) {
  const ref = useRef<HTMLDivElement>(null);
  const [state, setState] = useState<PullState>(idle);
  const startY = useRef<number | null>(null);
  const distance = useRef(0);
  const refreshing = useRef(false);
  const refresh = useEffectEvent(onRefresh);
  const isEnabled = useEffectEvent(() => enabled);

  useEffect(() => {
    const element = ref.current;

    const begin = (event: TouchEvent) => {
      const atTop = isEnabled() && globalThis.scrollY <= 0 && event.touches.length === 1;

      startY.current =
        atTop && !refreshing.current ? (event.touches.item(0)?.clientY ?? null) : null;

      if (distance.current > 0) {
        distance.current = 0;
        setState(idle);
      }
    };

    const move = (event: TouchEvent) => {
      const from = startY.current;
      const touch = event.touches.item(0);

      if (from === null || touch === null) {
        return;
      }

      const next = pulled(from, touch.clientY);

      if (next <= 0) {
        distance.current = 0;
        setState(idle);

        return;
      }

      if (event.cancelable) {
        event.preventDefault();
      }

      distance.current = next;
      setState({ phase: "pulling", distance: next });
    };

    const end = () => {
      const wasPulling = startY.current !== null && distance.current > 0;
      const triggered = distance.current >= threshold;

      startY.current = null;
      distance.current = 0;

      if (!wasPulling) {
        return;
      }

      if (!triggered) {
        setState(idle);

        return;
      }

      refreshing.current = true;
      setState({ phase: "refreshing", distance: holdDistance });
      void refresh().finally(() => {
        refreshing.current = false;
        setState(idle);
      });
    };

    element?.addEventListener("touchstart", begin, { passive: true });
    element?.addEventListener("touchmove", move, { passive: false });
    element?.addEventListener("touchend", end);
    element?.addEventListener("touchcancel", end);

    return () => {
      element?.removeEventListener("touchstart", begin);
      element?.removeEventListener("touchmove", move);
      element?.removeEventListener("touchend", end);
      element?.removeEventListener("touchcancel", end);
    };
  }, []);

  const reduced = prefersReducedMotion();

  return [
    ref,
    {
      phase: state.phase,
      distance: reduced ? 0 : state.distance,
      progress: Math.min(1, state.distance / threshold),
      settling: state.phase !== "pulling",
    },
  ] as const;
}
