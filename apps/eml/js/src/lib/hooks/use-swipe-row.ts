import { useEffect, useRef } from "react";
import type { MouseEvent, RefObject, TouchEvent } from "react";

import { isFull, moveDrag, startDrag } from "@/lib/swipe-drag";
import type { Drag, SwipeSide } from "@/lib/swipe-drag";
import {
  afterTransition,
  collapseRow,
  place,
  prefersReducedMotion,
  resist,
  restoreRow,
  rubberBand,
  settleTime,
  swallowNextClick,
} from "@/lib/swipe-motion";
import type { SwipeDirection, SwipeRowElements } from "@/lib/swipe-motion";

export type { SwipeDirection } from "@/lib/swipe-motion";
export type { SwipeSide } from "@/lib/swipe-drag";

const flickVelocity = 0.35;
const projection = 160;

export interface SwipeActions {
  right: SwipeSide | null;
  left: SwipeSide | null;
}

interface SwipeState extends SwipeRowElements {
  drag: Drag | null;
  resting: number;
  busy: boolean;
}

interface Move {
  direction: SwipeDirection;
  velocity: number;
}

let openRow: SwipeState | null = null;

function sideFor(actions: SwipeActions, direction: SwipeDirection): SwipeSide | null {
  return direction === "right" ? actions.right : actions.left;
}

function rowWidth(state: SwipeState): number {
  return state.row.current?.offsetWidth ?? 0;
}

function currentOffset(state: SwipeState): number {
  return state.drag?.offset ?? state.resting;
}

function closeOnOutsideTouch(event: globalThis.TouchEvent) {
  if (openRow === null) {
    return;
  }

  const frame = openRow.frame.current;
  const inside = event.target instanceof Node && frame !== null && frame.contains(event.target);

  if (!inside) {
    close(openRow, 0);
    swallowNextClick();
  }
}

function forget(state: SwipeState) {
  if (openRow === state) {
    openRow = null;
    document.removeEventListener("touchstart", closeOnOutsideTouch, true);
  }
}

function close(state: SwipeState, velocity: number) {
  place(state, 0, { duration: settleTime({ from: currentOffset(state), to: 0, velocity }) });
  state.resting = 0;
  forget(state);
}

function open(state: SwipeState, side: SwipeSide, { direction, velocity }: Move) {
  if (openRow !== null && openRow !== state) {
    close(openRow, 0);
  }

  const target = direction === "right" ? side.reveal : -side.reveal;

  place(state, target, {
    duration: settleTime({ from: currentOffset(state), to: target, velocity }),
  });
  state.resting = target;

  if (openRow !== state) {
    openRow = state;
    document.addEventListener("touchstart", closeOnOutsideTouch, true);
  }
}

function release(state: SwipeState) {
  state.busy = false;
  state.resting = 0;
  restoreRow(state);
}

function dismiss(state: SwipeState, action: () => void, { direction, velocity }: Move) {
  const row = state.row.current;
  const width = rowWidth(state);
  const target = direction === "right" ? width : -width;

  forget(state);
  state.busy = true;

  if (row === null || prefersReducedMotion()) {
    action();
    release(state);

    return;
  }

  const duration = settleTime({ from: currentOffset(state), to: target, velocity });

  place(state, target, { duration, full: true });
  state.resting = target;
  afterTransition({ element: row, property: "transform", ms: duration }, () => {
    collapseRow(state, action, () => {
      release(state);
    });
  });
}

function runFull(state: SwipeState, side: SwipeSide, move: Move) {
  const action = side.full;

  if (action === undefined) {
    return;
  }

  if (side.removes) {
    dismiss(state, action, move);
  } else {
    close(state, move.velocity);
    action();
  }
}

function follow(state: SwipeState, actions: SwipeActions, drag: Drag) {
  if (openRow !== null && openRow !== state) {
    close(openRow, 0);
  }

  const side = sideFor(actions, drag.offset > 0 ? "right" : "left");

  if (side === null) {
    place(state, resist(drag.offset), { duration: 0 });

    return;
  }

  const width = rowWidth(state);

  drag.full = isFull(drag, side, width);
  place(state, rubberBand(drag.offset, side.full === undefined ? side.reveal : width), {
    duration: 0,
    full: drag.full,
  });
}

function onTouchMove(state: SwipeState, actions: SwipeActions, event: TouchEvent<HTMLElement>) {
  const touch = event.touches.item(0);

  if (state.drag === null || touch === null) {
    return;
  }

  const next = moveDrag(state.drag, {
    clientX: touch.clientX,
    clientY: touch.clientY,
    time: event.timeStamp,
  });

  state.drag = next;

  if (next?.active === true) {
    follow(state, actions, next);
  }
}

function settle(state: SwipeState, actions: SwipeActions, current: Drag) {
  const { offset, velocity } = current;
  const move: Move = { direction: offset > 0 ? "right" : "left", velocity };
  const side = sideFor(actions, move.direction);
  const projected = Math.abs(offset + velocity * projection);
  const flickedBack =
    Math.sign(velocity) !== Math.sign(offset) && Math.abs(velocity) > flickVelocity;

  if (side === null || offset === 0) {
    close(state, velocity);
  } else if (current.full) {
    runFull(state, side, move);
  } else if (flickedBack || projected < side.reveal / 2) {
    close(state, velocity);
  } else {
    open(state, side, move);
  }
}

function onTouchEnd(state: SwipeState, actions: SwipeActions) {
  const current = state.drag;

  if (current?.active === true) {
    settle(state, actions, current);
  }

  state.drag = null;
}

export function useSwipeRow(actions: SwipeActions) {
  const rowRef: RefObject<HTMLDivElement | null> = useRef(null);
  const frameRef: RefObject<HTMLLIElement | null> = useRef(null);
  const stateRef = useRef<SwipeState>({
    row: rowRef,
    frame: frameRef,
    drag: null,
    resting: 0,
    busy: false,
  });

  useEffect(() => {
    const state = stateRef.current;
    const row = rowRef.current;
    const holdScroll = (event: globalThis.TouchEvent) => {
      if (state.drag?.active === true && event.cancelable) {
        event.preventDefault();
      }
    };

    row?.addEventListener("touchmove", holdScroll, { passive: false });

    return () => {
      row?.removeEventListener("touchmove", holdScroll);
      forget(state);
    };
  }, []);

  return {
    rowRef,
    frameRef,
    closeRow: () => {
      close(stateRef.current, 0);
    },
    closeThen: (action: () => void) => {
      close(stateRef.current, 0);
      action();
    },
    dismiss: (direction: SwipeDirection, action: () => void) => {
      dismiss(stateRef.current, action, { direction, velocity: 0 });
    },
    handlers: {
      onTouchStart: (event: TouchEvent<HTMLElement>) => {
        const state = stateRef.current;

        state.drag = state.busy ? null : startDrag(event, state.resting);
      },
      onTouchMove: (event: TouchEvent<HTMLElement>) => {
        onTouchMove(stateRef.current, actions, event);
      },
      onTouchEnd: () => {
        onTouchEnd(stateRef.current, actions);
      },
      onTouchCancel: () => {
        onTouchEnd(stateRef.current, actions);
      },
      onClickCapture: (event: MouseEvent<HTMLElement>) => {
        const state = stateRef.current;

        if (state.resting !== 0 || state.busy) {
          event.preventDefault();
          event.stopPropagation();

          if (!state.busy) {
            close(state, 0);
          }
        }
      },
    },
  };
}
