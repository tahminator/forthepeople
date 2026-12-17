import type { RefObject } from "react";
import { useLayoutEffect, useRef } from "react";

export function useScrollIntoViewOnce(targetRef: RefObject<HTMLElement | null>, key: string) {
  const scrolledKey = useRef<string | null>(null);

  useLayoutEffect(() => {
    const node = targetRef.current;

    if (node === null || scrolledKey.current === key) {
      return;
    }

    scrolledKey.current = key;
    node.scrollIntoView({ block: "center" });
  }, [targetRef, key]);
}
