import { useLayoutEffect, useRef } from "react";

export function useScrollReset(key: string, enabled: boolean) {
  const previous = useRef(key);

  useLayoutEffect(() => {
    if (previous.current === key) {
      return;
    }

    previous.current = key;

    if (enabled) {
      globalThis.scrollTo({ top: 0 });
    }
  }, [key, enabled]);
}
