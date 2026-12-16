import type { RefObject } from "react";
import { useEffect, useRef } from "react";

export function useInitialScroll(containerRef: RefObject<HTMLElement | null>, targetTop: number) {
  const scrolled = useRef(false);

  useEffect(() => {
    const node = containerRef.current;

    if (scrolled.current || node === null) {
      return;
    }

    scrolled.current = true;
    node.scrollTop = Math.max(0, targetTop);
  }, [containerRef, targetTop]);
}
