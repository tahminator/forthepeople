import { useEffect, useEffectEvent, useRef } from "react";
import { useLocation } from "react-router";

import { useDragSheet } from "@/lib/hooks/use-drag-sheet";
import type { DragSheet } from "@/lib/hooks/use-drag-sheet";
import { usePan } from "@/lib/hooks/use-pan";

function atEnd(element: HTMLElement | null): boolean {
  return element !== null && element.scrollTop + element.clientHeight >= element.scrollHeight - 1;
}

function useCloseOnNavigation(sheets: DragSheet[]): void {
  const { key } = useLocation();
  const shownFor = useRef(key);

  const closeAll = useEffectEvent(() => {
    for (const sheet of sheets) {
      if (sheet.open) {
        sheet.close();
      }
    }
  });

  useEffect(() => {
    if (shownFor.current !== key) {
      shownFor.current = key;
      closeAll();
    }
  }, [key]);
}

interface PlayerSheets {
  queue: DragSheet;
  lyrics: DragSheet;
}

export function usePlayerSheets(player: DragSheet): PlayerSheets {
  const queue = useDragSheet();
  const lyrics = useDragSheet();
  const { sheetRef, mounted } = player;

  useCloseOnNavigation([lyrics, queue, player]);
  usePan(
    sheetRef,
    {
      axis: "y",
      canStart: (target) =>
        atEnd(sheetRef.current) && target.closest("[data-slot='slider']") === null,
      canLock: (delta) => delta < 0,
      onStart: queue.grab,
      onMove: queue.follow,
      onEnd: queue.release,
    },
    mounted,
  );

  return { queue, lyrics };
}
