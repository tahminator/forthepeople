import { useEffect, useEffectEvent, useRef } from "react";

const dwellMs = 600;

export function useOnDwell<Element extends HTMLElement>(onDwell: () => void) {
  const ref = useRef<Element>(null);
  const handle = useEffectEvent(onDwell);

  useEffect(() => {
    const element = ref.current;
    let timer = 0;

    const observer = new IntersectionObserver(
      ([entry]) => {
        clearTimeout(timer);

        if (entry?.isIntersecting === true) {
          timer = globalThis.setTimeout(() => {
            observer.disconnect();
            handle();
          }, dwellMs);
        }
      },
      { threshold: 0.6 },
    );

    if (element !== null) {
      observer.observe(element);
    }

    return () => {
      clearTimeout(timer);
      observer.disconnect();
    };
  }, []);

  return ref;
}
