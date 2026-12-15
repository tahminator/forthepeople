import { useEffect, useRef, useState } from "react";

function contentBody(frame: HTMLIFrameElement | null): HTMLElement | undefined {
  return frame?.contentDocument?.body;
}

export function useFrameHeight() {
  const [height, setHeight] = useState<number | null>(null);
  const ref = useRef<HTMLIFrameElement>(null);
  const observer = useRef<ResizeObserver | null>(null);

  useEffect(
    () => () => {
      observer.current?.disconnect();
    },
    [],
  );

  const measure = () => {
    const body = contentBody(ref.current);

    if (body !== undefined) {
      setHeight(Math.ceil(body.getBoundingClientRect().height));
    }
  };

  return {
    ref,
    height,
    onLoad: () => {
      const body = contentBody(ref.current);

      measure();
      observer.current?.disconnect();

      if (body !== undefined) {
        observer.current = new ResizeObserver(measure);
        observer.current.observe(body);
      }
    },
  };
}
