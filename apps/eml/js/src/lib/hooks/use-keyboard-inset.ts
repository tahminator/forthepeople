import { useSyncExternalStore } from "react";

function subscribe(onChange: () => void): () => void {
  const viewport = globalThis.visualViewport;

  viewport?.addEventListener("resize", onChange);
  viewport?.addEventListener("scroll", onChange);

  return () => {
    viewport?.removeEventListener("resize", onChange);
    viewport?.removeEventListener("scroll", onChange);
  };
}

function getInset(): number {
  const viewport = globalThis.visualViewport;

  if (viewport === null) {
    return 0;
  }

  return Math.max(0, Math.round(globalThis.innerHeight - viewport.height - viewport.offsetTop));
}

export function useKeyboardInset(): number {
  return useSyncExternalStore(subscribe, getInset);
}
