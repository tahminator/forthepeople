import { useEffectEvent, useLayoutEffect, useRef, useState } from "react";
import type { PointerEvent } from "react";

import { useScrollLock } from "@forthepeople/ui/lib/hooks/use-scroll-lock";

export type SheetSnap = "peek" | "full";

const dismissDistance = 90;
const tapSlop = 6;
const flickVelocity = 0.5;
const settle = "transform 320ms cubic-bezier(0.2, 0.9, 0.25, 1)";

interface DragSession {
  startY: number;
  base: number;
  lastY: number;
  lastTime: number;
  velocity: number;
  toggles: boolean;
}

function isInteractiveChild(target: EventTarget | null): boolean {
  return (
    target instanceof Element &&
    target.closest("button:not([data-sheet-handle]), input, textarea, a") !== null
  );
}

function computePeekOffset(sheet: HTMLElement | null, peek: HTMLDivElement | null): number {
  return sheet === null || peek === null ? 0 : Math.max(0, sheet.offsetHeight - peek.offsetHeight);
}

function applySheetOffset(sheet: HTMLElement | null, offset: number, animate: boolean) {
  if (sheet !== null) {
    sheet.style.transition = animate ? settle : "none";
    sheet.style.transform = `translateY(${offset}px)`;
  }
}

function resist(offset: number, peek: number): number {
  if (offset < 0) {
    return -Math.sqrt(-offset) * 4;
  }

  return offset > peek ? peek + (offset - peek) * 0.7 : offset;
}

function chooseSnap(session: DragSession, offset: number, peek: number): SheetSnap | "dismiss" {
  if (offset > peek + dismissDistance || (session.base >= peek && session.velocity > 1.2)) {
    return "dismiss";
  }

  if (session.velocity < -flickVelocity) {
    return "full";
  }

  if (session.velocity > flickVelocity) {
    return "peek";
  }

  return offset < peek / 2 ? "full" : "peek";
}

function isToggleArea(target: EventTarget | null): boolean {
  return target instanceof Element && target.closest("[data-sheet-toggle]") !== null;
}

function startSession(event: PointerEvent<HTMLElement>, base: number): DragSession {
  const { clientY, timeStamp, target } = event;

  event.currentTarget.setPointerCapture(event.pointerId);

  return {
    startY: clientY,
    base,
    lastY: clientY,
    lastTime: timeStamp,
    velocity: 0,
    toggles: isToggleArea(target),
  };
}

function track(current: DragSession, event: PointerEvent<HTMLElement>): number {
  const { clientY, timeStamp } = event;
  const elapsed = Math.max(1, timeStamp - current.lastTime);

  current.velocity = 0.6 * ((clientY - current.lastY) / elapsed) + 0.4 * current.velocity;
  current.lastY = clientY;
  current.lastTime = timeStamp;

  return current.base + clientY - current.startY;
}

function release(
  current: DragSession,
  clientY: number,
  { peek, snap }: { peek: number; snap: SheetSnap },
) {
  const moved = clientY - current.startY;

  if (Math.abs(moved) < tapSlop) {
    if (!current.toggles) {
      return snap;
    }

    return snap === "full" ? "peek" : "full";
  }

  return chooseSnap(current, current.base + moved, peek);
}

export function useSheetDrag(onDismiss: () => void) {
  const sheetRef = useRef<HTMLElement>(null);
  const peekRef = useRef<HTMLDivElement>(null);
  const session = useRef<DragSession | null>(null);
  const [snap, setSnap] = useState<SheetSnap>("peek");
  const snapRef = useRef<SheetSnap>("peek");

  useScrollLock(sheetRef, snap === "full");

  const peekOffset = () => computePeekOffset(sheetRef.current, peekRef.current);

  const place = (offset: number, animate: boolean) => {
    applySheetOffset(sheetRef.current, offset, animate);
  };

  const settleTo = (next: SheetSnap | "dismiss") => {
    if (next === "dismiss") {
      place(globalThis.innerHeight, true);
      onDismiss();

      return;
    }

    place(next === "full" ? 0 : peekOffset(), true);
    snapRef.current = next;
    setSnap(next);
  };

  const replace = useEffectEvent((animate: boolean) => {
    if (session.current === null) {
      place(snapRef.current === "full" ? 0 : peekOffset(), animate);
    }
  });

  useLayoutEffect(() => {
    replace(false);

    const peek = peekRef.current;
    const observer = new ResizeObserver(() => {
      replace(true);
    });

    for (const element of [peek, sheetRef.current]) {
      if (element !== null) {
        observer.observe(element);
      }
    }

    return () => {
      observer.disconnect();
    };
  }, []);

  return {
    sheetRef,
    peekRef,
    snap,
    expand: () => {
      if (snapRef.current !== "full") {
        settleTo("full");
      }
    },
    dragHandlers: {
      onPointerDown: (event: PointerEvent<HTMLElement>) => {
        if (event.button !== 0 || isInteractiveChild(event.target)) {
          return;
        }

        session.current = startSession(event, snapRef.current === "full" ? 0 : peekOffset());
      },
      onPointerMove: (event: PointerEvent<HTMLElement>) => {
        if (session.current !== null) {
          place(resist(track(session.current, event), peekOffset()), false);
        }
      },
      onPointerUp: (event: PointerEvent<HTMLElement>) => {
        const { current } = session;

        session.current = null;

        if (current !== null) {
          settleTo(release(current, event.clientY, { peek: peekOffset(), snap: snapRef.current }));
        }
      },
      onPointerCancel: () => {
        if (session.current !== null) {
          session.current = null;
          settleTo(snapRef.current);
        }
      },
    },
  };
}
