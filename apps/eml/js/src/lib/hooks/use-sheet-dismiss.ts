import { use, useRef } from "react";
import type { PointerEvent } from "react";

import { ComposeSheetContext } from "@/lib/compose-sheet";

const dismissDistance = 120;
const flickVelocity = 0.8;
const settle = "transform 300ms cubic-bezier(0.2, 0.9, 0.25, 1)";
const leave = "transform 240ms cubic-bezier(0.4, 0, 1, 1)";

interface Drag {
  startY: number;
  lastY: number;
  lastTime: number;
  velocity: number;
}

function isInteractive(target: EventTarget | null): boolean {
  return (
    target instanceof Element &&
    target.closest("button, a, input, textarea, [role='textbox']") !== null
  );
}

function resist(offset: number): number {
  return offset < 0 ? -Math.sqrt(-offset) * 3 : offset;
}

function prefersReducedMotion(): boolean {
  return globalThis.matchMedia("(prefers-reduced-motion: reduce)").matches;
}

export function useSheetDismiss(onDismiss: () => void) {
  const sheetRef = use(ComposeSheetContext);
  const drag = useRef<Drag | null>(null);

  const place = (offset: string, transition: string) => {
    const sheet = sheetRef.current;

    if (sheet !== null) {
      sheet.style.transition = transition;
      sheet.style.transform = offset === "0px" ? "" : `translateY(${offset})`;
    }
  };

  return {
    onPointerDown: (event: PointerEvent<HTMLElement>) => {
      if (event.button !== 0 || isInteractive(event.target)) {
        return;
      }

      event.currentTarget.setPointerCapture(event.pointerId);
      drag.current = {
        startY: event.clientY,
        lastY: event.clientY,
        lastTime: event.timeStamp,
        velocity: 0,
      };
    },
    onPointerMove: (event: PointerEvent<HTMLElement>) => {
      const { current } = drag;

      if (current === null) {
        return;
      }

      const elapsed = Math.max(1, event.timeStamp - current.lastTime);

      current.velocity = 0.6 * ((event.clientY - current.lastY) / elapsed) + 0.4 * current.velocity;
      current.lastY = event.clientY;
      current.lastTime = event.timeStamp;
      place(`${resist(event.clientY - current.startY)}px`, "none");
    },
    onPointerUp: (event: PointerEvent<HTMLElement>) => {
      const { current } = drag;

      drag.current = null;

      if (current === null) {
        return;
      }

      const moved = event.clientY - current.startY;

      if (moved > dismissDistance || (moved > 12 && current.velocity > flickVelocity)) {
        if (prefersReducedMotion()) {
          onDismiss();

          return;
        }

        place("100%", leave);
        globalThis.setTimeout(onDismiss, 220);

        return;
      }

      place("0px", settle);
    },
    onPointerCancel: () => {
      drag.current = null;
      place("0px", settle);
    },
  };
}
