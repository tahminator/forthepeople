import { useRef } from "react";

import { minutesToOffset } from "@/lib/calendar-layout";
import { useScrollIntoViewOnce } from "@/lib/hooks/use-scroll-into-view-once";

export function ScrollAnchor({ minutes, scope }: { minutes: number; scope: string }) {
  const anchorRef = useRef<HTMLDivElement>(null);

  useScrollIntoViewOnce(anchorRef, scope);

  return (
    <div
      ref={anchorRef}
      aria-hidden="true"
      className="pointer-events-none absolute h-px w-px"
      style={{ top: `calc(${minutesToOffset(minutes)} + 0.75rem)` }}
    />
  );
}
