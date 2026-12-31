import { useEffect, useRef, useState } from "react";
import type { RefObject } from "react";
import { flushSync } from "react-dom";

import { useScrollLock } from "@forthepeople/ui/lib/hooks/use-scroll-lock";

import type { PanEnd } from "@/lib/gestures/pan";
import { SheetMotion } from "@/lib/gestures/sheet-motion";
import { usePan } from "@/lib/hooks/use-pan";

export interface DragSheet {
  sheetRef: RefObject<HTMLElement | null>;
  mounted: boolean;
  open: boolean;
  show: () => void;
  close: () => void;
  grab: () => void;
  follow: (delta: number) => void;
  release: (end: PanEnd) => void;
}

function startsOnControl(target: Element): boolean {
  return target.closest("[data-slot='slider']") !== null;
}

export function useDragSheet(dockTop: () => number | null = () => null): DragSheet {
  const sheetRef = useRef<HTMLElement>(null);
  const motion = useRef<SheetMotion | null>(null);
  const base = useRef(0);
  const [mounted, setMounted] = useState(false);
  const [open, setOpen] = useState(false);

  useScrollLock(sheetRef, mounted);

  const mount = (): SheetMotion | null => {
    if (motion.current === null) {
      flushSync(() => {
        setMounted(true);
      });

      if (sheetRef.current !== null) {
        motion.current = new SheetMotion(sheetRef.current, dockTop());
      }
    }

    return motion.current;
  };

  const settle = (opening: boolean, velocity: number) => {
    setOpen(opening);
    motion.current?.settle(opening, velocity, () => {
      if (!opening) {
        motion.current = null;
        setMounted(false);
      }
    });
  };

  const sheet: Omit<DragSheet, "mounted" | "open" | "sheetRef"> = {
    show: () => {
      mount();
      settle(true, 0);
    },
    close: () => {
      settle(false, 0);
    },
    grab: () => {
      base.current = mount()?.grab() ?? 0;
    },
    follow: (delta) => {
      motion.current?.place(base.current + delta);
    },
    release: ({ velocity }) => {
      settle(motion.current?.opensFrom(base.current, velocity) ?? false, velocity);
    },
  };

  usePan(
    sheetRef,
    {
      axis: "y",
      canStart: (target) =>
        target.closest("header") !== null ||
        ((sheetRef.current?.scrollTop ?? 0) <= 0 && !startsOnControl(target)),
      canLock: (delta) => delta > 0,
      onStart: sheet.grab,
      onMove: sheet.follow,
      onEnd: sheet.release,
    },
    mounted,
  );

  useEffect(
    () => () => {
      motion.current?.stop();
      motion.current = null;
    },
    [],
  );

  return { sheetRef, mounted, open, ...sheet };
}
