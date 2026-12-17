import { useRef } from "react";
import type { MouseEvent, RefObject, TouchEvent, TransitionEvent } from "react";

const lockDistance = 10;
const revealWidth = 88;
const fullSwipeRatio = 0.6;
const overscrollResistance = 6;
const settle = "transform 220ms cubic-bezier(0.2, 0.8, 0.2, 1)";

export type SwipeDirection = "right" | "left";

interface Drag {
  startX: number;
  startY: number;
  base: number;
  active: boolean;
  offset: number;
}

interface SwipeActions {
  onRight: (() => void) | undefined;
  onLeft: (() => void) | undefined;
  leftReveal: number;
}

interface SwipeState {
  row: RefObject<HTMLDivElement | null>;
  frame: RefObject<HTMLLIElement | null>;
  drag: Drag | null;
  resting: number;
  committed: SwipeDirection | null;
}

let openRow: SwipeState | null = null;

function prefersReducedMotion(): boolean {
  return globalThis.matchMedia("(prefers-reduced-motion: reduce)").matches;
}

function directionOf(offset: number): SwipeDirection | "" {
  if (offset === 0) {
    return "";
  }

  return offset > 0 ? "right" : "left";
}

function place(state: SwipeState, offset: number, animate: boolean) {
  const row = state.row.current;
  const frame = state.frame.current;

  if (row === null || frame === null) {
    return;
  }

  row.style.transition = animate ? settle : "none";
  row.style.transform = offset === 0 ? "" : `translateX(${offset}px)`;
  frame.dataset["swipe"] = directionOf(offset);
}

function close(state: SwipeState) {
  state.resting = 0;
  place(state, 0, true);

  if (openRow === state) {
    openRow = null;
  }
}

function revealFor(actions: SwipeActions, direction: SwipeDirection): number {
  return direction === "right" ? revealWidth : actions.leftReveal;
}

function canReveal(actions: SwipeActions, direction: SwipeDirection): boolean {
  return direction === "right" ? actions.onRight !== undefined : actions.leftReveal > 0;
}

function open(state: SwipeState, actions: SwipeActions, direction: SwipeDirection) {
  if (openRow !== null && openRow !== state) {
    close(openRow);
  }

  openRow = state;
  state.resting = direction === "right" ? revealWidth : -actions.leftReveal;
  place(state, state.resting, true);
}

function actionFor(actions: SwipeActions, direction: SwipeDirection) {
  return direction === "right" ? actions.onRight : actions.onLeft;
}

function finish(state: SwipeState, actions: SwipeActions, direction: SwipeDirection) {
  state.committed = null;
  state.resting = 0;
  place(state, 0, false);
  actionFor(actions, direction)?.();
}

function commit(state: SwipeState, actions: SwipeActions, direction: SwipeDirection) {
  const width = state.row.current?.offsetWidth ?? 0;

  if (openRow === state) {
    openRow = null;
  }

  if (prefersReducedMotion()) {
    finish(state, actions, direction);

    return;
  }

  state.committed = direction;
  place(state, direction === "right" ? width : -width, true);
}

function startDrag(event: TouchEvent<HTMLElement>, base: number): Drag | null {
  const touch = event.touches.item(0);

  return event.touches.length === 1 && touch !== null
    ? { startX: touch.clientX, startY: touch.clientY, base, active: false, offset: base }
    : null;
}

function moveDrag(current: Drag, touch: { clientX: number; clientY: number }): Drag | null {
  const dx = touch.clientX - current.startX;
  const dy = touch.clientY - current.startY;

  if (current.active) {
    return { ...current, offset: current.base + dx };
  }

  if (Math.abs(dy) > Math.abs(dx) && Math.abs(dy) > lockDistance) {
    return null;
  }

  return { ...current, active: Math.abs(dx) > lockDistance };
}

function onTouchMove(state: SwipeState, actions: SwipeActions, event: TouchEvent<HTMLElement>) {
  const touch = event.touches.item(0);

  if (state.drag === null || touch === null) {
    return;
  }

  const next = moveDrag(state.drag, touch);

  state.drag = next;

  if (next?.active === true) {
    const allowed = canReveal(actions, next.offset > 0 ? "right" : "left");

    place(state, allowed ? next.offset : next.offset / overscrollResistance, false);
  }
}

function onTouchEnd(state: SwipeState, actions: SwipeActions) {
  const current = state.drag;
  const width = state.row.current?.offsetWidth ?? 0;

  state.drag = null;

  if (current?.active !== true) {
    return;
  }

  const direction = current.offset > 0 ? "right" : "left";
  const distance = Math.abs(current.offset);

  if (!canReveal(actions, direction) || distance < revealFor(actions, direction) / 2) {
    close(state);
  } else if (distance > width * fullSwipeRatio && actionFor(actions, direction) !== undefined) {
    commit(state, actions, direction);
  } else {
    open(state, actions, direction);
  }
}

export function useSwipeRow(actions: SwipeActions) {
  const rowRef: RefObject<HTMLDivElement | null> = useRef(null);
  const frameRef: RefObject<HTMLLIElement | null> = useRef(null);
  const { current: state } = useRef<SwipeState>({
    row: rowRef,
    frame: frameRef,
    drag: null,
    resting: 0,
    committed: null,
  });

  return {
    rowRef,
    frameRef,
    closeRow: () => {
      close(state);
    },
    run: (direction: SwipeDirection) => {
      close(state);
      actionFor(actions, direction)?.();
    },
    handlers: {
      onTouchStart: (event: TouchEvent<HTMLElement>) => {
        state.drag = state.committed === null ? startDrag(event, state.resting) : null;
      },
      onTouchMove: (event: TouchEvent<HTMLElement>) => {
        onTouchMove(state, actions, event);
      },
      onTouchEnd: () => {
        onTouchEnd(state, actions);
      },
      onTouchCancel: () => {
        onTouchEnd(state, actions);
      },
      onClickCapture: (event: MouseEvent<HTMLElement>) => {
        if (state.resting !== 0) {
          event.preventDefault();
          event.stopPropagation();
          close(state);
        }
      },
      onTransitionEnd: (event: TransitionEvent<HTMLElement>) => {
        if (event.target === rowRef.current && state.committed !== null) {
          finish(state, actions, state.committed);
        }
      },
    },
  };
}
