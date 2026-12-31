import { useEffect, useEffectEvent } from "react";

import type { DragSheet } from "@/lib/hooks/use-drag-sheet";

export function useSheetFocus({ sheetRef, open, close }: DragSheet): void {
  const onKeyDown = useEffectEvent((event: KeyboardEvent) => {
    if (event.key === "Escape" && !event.defaultPrevented) {
      event.preventDefault();
      close();
    }
  });

  useEffect(() => {
    const { current } = sheetRef;

    if (!open || current === null) {
      return () => {};
    }

    const opener = document.activeElement;
    const listener = (event: KeyboardEvent) => {
      onKeyDown(event);
    };

    current.focus({ preventScroll: true });
    current.addEventListener("keydown", listener);

    return () => {
      current.removeEventListener("keydown", listener);

      if (opener instanceof HTMLElement) {
        opener.focus({ preventScroll: true });
      }
    };
  }, [open, sheetRef]);
}
