import { useRef, useState } from "react";
import type { RefObject, TransitionEvent } from "react";

import { useTouchForwarder } from "@forthepeople/ui/lib/hooks/use-touch-forwarder";
import { useWheelSwipe } from "@forthepeople/ui/lib/hooks/use-wheel-swipe";
import type { SwipeTouch } from "@forthepeople/ui/lib/swipe-touch";

const edgeWidth = 32;
const lockDistance = 8;
const minFlickDistance = 40;
const maxFlickMs = 260;
const commitRatio = 0.25;
const settleTransition = "transform 240ms cubic-bezier(0.22, 1, 0.36, 1)";

export type SwipeNeighbor = -1 | 0 | 1;

interface DragState {
  startX: number;
  startY: number;
  startTime: number;
  dx: number;
  active: boolean;
}

function prefersReducedMotion(): boolean {
  return globalThis.matchMedia("(prefers-reduced-motion: reduce)").matches;
}

function isInteractiveDragTarget(target: EventTarget | null): boolean {
  return target instanceof Element && target.closest("[data-drag-mode]") !== null;
}

function applyTrackOffset(track: HTMLDivElement | null, offset: number, animate: boolean) {
  if (track === null) {
    return;
  }

  track.style.transition = animate ? settleTransition : "none";
  track.style.transform = offset === 0 ? "" : `translate3d(${offset}px, 0, 0)`;
}

function lockHorizontalDrag(
  current: DragState,
  dx: number,
  dy: number,
): "pending" | "cancel" | "ok" {
  if (current.active) {
    return "ok";
  }

  if (Math.abs(dx) < lockDistance && Math.abs(dy) < lockDistance) {
    return "pending";
  }

  if (Math.abs(dy) > Math.abs(dx)) {
    return "cancel";
  }

  current.active = true;

  return "ok";
}

function resolveSwipeEnd(
  current: DragState,
  width: number,
  canSwipe: boolean,
): { commitDir: SwipeNeighbor; targetOffset: number } {
  const dir: -1 | 1 = current.dx < 0 ? 1 : -1;
  const elapsed = Date.now() - current.startTime;
  const passed =
    Math.abs(current.dx) > width * commitRatio ||
    (Math.abs(current.dx) > minFlickDistance && elapsed < maxFlickMs);

  if (!canSwipe || !passed) {
    return { commitDir: 0, targetOffset: 0 };
  }

  return { commitDir: dir, targetOffset: dir === 1 ? -width : width };
}

function createTouchStart(event: SwipeTouch, isSettling: boolean): DragState | null {
  if (isSettling || event.touches.length !== 1 || isInteractiveDragTarget(event.target)) {
    return null;
  }

  const touch = event.touches.item(0);

  return touch !== null && touch.clientX > edgeWidth
    ? { startX: touch.clientX, startY: touch.clientY, startTime: Date.now(), dx: 0, active: false }
    : null;
}

function invokeSwipe(
  dir: SwipeNeighbor,
  onNext: (() => void) | undefined,
  onPrev: (() => void) | undefined,
) {
  if (dir === 1) {
    onNext?.();
  } else if (dir === -1) {
    onPrev?.();
  }
}

function advanceSwipeDrag(
  current: DragState,
  touch: { clientX: number; clientY: number },
  bounds: { hasNext: boolean; hasPrev: boolean },
): { active: false; reset: boolean } | { active: true; neighbor: SwipeNeighbor } {
  const dx = touch.clientX - current.startX;
  const status = lockHorizontalDrag(current, dx, touch.clientY - current.startY);

  if (status !== "ok") {
    return { active: false, reset: status === "cancel" };
  }

  const dir: SwipeNeighbor = dx < 0 ? 1 : -1;
  const canSwipe = dir === 1 ? bounds.hasNext : bounds.hasPrev;

  current.dx = canSwipe ? dx : dx * 0.25;

  return { active: true, neighbor: canSwipe ? dir : 0 };
}

function newWheelDrag(): DragState {
  return { startX: 0, startY: 0, startTime: Date.now(), dx: 0, active: true };
}

interface PagerMotion {
  follow: (current: DragState, point: { clientX: number; clientY: number }) => boolean;
  settle: (current: DragState) => void;
}

function usePagerWheel(
  trackRef: RefObject<HTMLDivElement | null>,
  settling: RefObject<boolean>,
  { follow, settle }: PagerMotion,
) {
  const wheelDrag = useRef<DragState | null>(null);

  useWheelSwipe(trackRef, {
    isSettling: () => settling.current,
    move: (dx) => {
      wheelDrag.current ??= newWheelDrag();
      follow(wheelDrag.current, { clientX: dx, clientY: 0 });
    },
    release: (elapsedMs) => {
      const { current } = wheelDrag;

      wheelDrag.current = null;

      if (current !== null) {
        current.startTime = Date.now() - elapsedMs;
        settle(current);
      }
    },
  });
}

function usePagerTouch(settling: RefObject<boolean>, { follow, settle }: PagerMotion) {
  const drag = useRef<DragState | null>(null);

  function onTouchStart(event: SwipeTouch) {
    const { current } = drag;

    if (current?.active === true) {
      current.dx = 0;
      settle(current);
    }

    drag.current = createTouchStart(event, settling.current);
  }

  function onTouchMove(event: SwipeTouch) {
    const { current } = drag;
    const touch = event.touches.item(0);

    if (current === null || event.touches.length !== 1 || touch === null) {
      return;
    }

    if (follow(current, touch)) {
      drag.current = null;
    }
  }

  function onTouchEnd() {
    const { current } = drag;

    drag.current = null;

    if (current?.active === true) {
      settle(current);
    }
  }

  const handlers = { onTouchStart, onTouchMove, onTouchEnd };

  return { handlers, forwarder: useTouchForwarder(handlers) };
}

export function useSwipePager(onNext: (() => void) | undefined, onPrev: (() => void) | undefined) {
  const trackRef = useRef<HTMLDivElement>(null);
  const pending = useRef<SwipeNeighbor>(0);
  const settling = useRef(false);
  const [neighbor, setNeighbor] = useState<SwipeNeighbor>(0);
  const bounds = { hasNext: onNext !== undefined, hasPrev: onPrev !== undefined };

  function resetTrack() {
    applyTrackOffset(trackRef.current, 0, false);
    pending.current = 0;
    settling.current = false;
    setNeighbor(0);
  }

  function follow(current: DragState, point: { clientX: number; clientY: number }): boolean {
    const step = advanceSwipeDrag(current, point, bounds);

    if (!step.active) {
      return step.reset;
    }

    setNeighbor(step.neighbor);

    if (!prefersReducedMotion()) {
      applyTrackOffset(trackRef.current, current.dx, false);
    }

    return false;
  }

  function settle(current: DragState) {
    const { current: track } = trackRef;
    const canSwipe = current.dx < 0 ? bounds.hasNext : bounds.hasPrev;
    const { commitDir, targetOffset } = resolveSwipeEnd(
      current,
      track?.offsetWidth ?? 390,
      canSwipe,
    );

    if (prefersReducedMotion() || track === null) {
      invokeSwipe(commitDir, onNext, onPrev);
      resetTrack();

      return;
    }

    pending.current = commitDir;
    settling.current = true;
    applyTrackOffset(track, targetOffset, true);
  }

  usePagerWheel(trackRef, settling, { follow, settle });

  const touch = usePagerTouch(settling, { follow, settle });

  function onTransitionEnd(event: TransitionEvent<HTMLDivElement>) {
    if (
      event.target !== trackRef.current ||
      event.propertyName !== "transform" ||
      !settling.current
    ) {
      return;
    }

    const { current: dir } = pending;

    resetTrack();
    invokeSwipe(dir, onNext, onPrev);
  }

  return {
    trackRef,
    neighbor,
    touchTarget: touch.forwarder,
    handlers: { ...touch.handlers, onTouchCancel: touch.handlers.onTouchEnd, onTransitionEnd },
  };
}
