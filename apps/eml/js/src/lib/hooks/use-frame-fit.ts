import { useEffect, useRef, useState } from "react";

import { openExternalInSafari } from "@forthepeople/ui/lib/external-link";

function fit(frame: HTMLIFrameElement | null): number | undefined {
  const document = frame?.contentDocument;

  if (document === null || document === undefined) {
    return undefined;
  }

  const { documentElement: root, body } = document;

  body.style.zoom = "";

  const scale = root.clientWidth / root.scrollWidth;

  if (scale < 1) {
    body.style.zoom = String(scale);
  }

  return Math.ceil(body.getBoundingClientRect().height);
}

export function useFrameFit() {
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
    const fitted = fit(ref.current);

    if (fitted !== undefined) {
      setHeight(fitted);
    }
  };

  return {
    ref,
    height,
    onLoad: () => {
      const frame = ref.current;
      const document = frame?.contentDocument;

      measure();
      observer.current?.disconnect();

      if (frame !== null && document !== null && document !== undefined) {
        document.addEventListener("load", measure, true);
        document.addEventListener("click", openExternalInSafari);
        observer.current = new ResizeObserver(measure);
        observer.current.observe(frame);
        observer.current.observe(document.body);
      }
    },
  };
}
