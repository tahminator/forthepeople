import { useLayoutEffect } from "react";
import type { RefObject } from "react";

import { useScrollLock } from "@forthepeople/ui/lib/hooks/use-scroll-lock";

interface FrozenStyles {
  position: string;
  top: string;
  left: string;
  right: string;
}

function freeze(background: HTMLElement, scrollY: number): FrozenStyles {
  const saved = {
    position: background.style.position,
    top: background.style.top,
    left: background.style.left,
    right: background.style.right,
  };

  background.style.position = "fixed";
  background.style.top = `${-scrollY}px`;
  background.style.left = "0";
  background.style.right = "0";

  return saved;
}

function thaw(background: HTMLElement, saved: FrozenStyles) {
  background.style.position = saved.position;
  background.style.top = saved.top;
  background.style.left = saved.left;
  background.style.right = saved.right;
}

export function useDocumentScroll(enabled: boolean) {
  useLayoutEffect(() => {
    const background = globalThis.document.querySelector<HTMLElement>("[data-shell-background]");

    if (!enabled || background === null) {
      return () => {};
    }

    const { scrollY } = globalThis;
    const saved = freeze(background, scrollY);

    globalThis.scrollTo(0, 0);

    return () => {
      thaw(background, saved);
      globalThis.scrollTo(0, scrollY);
    };
  }, [enabled]);
}

export function usePanelScroll(panelRef: RefObject<HTMLElement | null>, documentScroll: boolean) {
  useScrollLock(panelRef, !documentScroll);
  useDocumentScroll(documentScroll);
}
