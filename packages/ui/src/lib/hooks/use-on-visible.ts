import { useEffect, useEffectEvent, useRef } from "react";

export function useOnVisible<Element extends HTMLElement>(onVisible: () => void, enabled: boolean) {
  const ref = useRef<Element>(null);
  const handle = useEffectEvent(onVisible);

  useEffect(() => {
    const element = ref.current;
    const observer = new IntersectionObserver(
      (entries) => {
        if (entries.some((entry) => entry.isIntersecting)) {
          handle();
        }
      },
      { root: element?.closest("[data-scroll-lock]") ?? null, rootMargin: "480px 0px" },
    );

    if (enabled && element !== null) {
      observer.observe(element);
    }

    return () => {
      observer.disconnect();
    };
  }, [enabled]);

  return ref;
}
