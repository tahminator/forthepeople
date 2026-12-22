import type { ReactNode } from "react";

import { useSwipePager } from "@forthepeople/ui/lib/hooks/use-swipe-pager";
import { SwipeTouchContext } from "@forthepeople/ui/lib/swipe-touch";
import { cn } from "@forthepeople/ui/lib/utils";

interface SwipePagerProps {
  onNext: (() => void) | undefined;
  onPrev: (() => void) | undefined;
  prev: ReactNode;
  next: ReactNode;
  children: ReactNode;
  className?: string;
}

export function SwipePager({ onNext, onPrev, prev, next, children, className }: SwipePagerProps) {
  const { trackRef, neighbor, touchTarget, handlers } = useSwipePager(onNext, onPrev);

  return (
    <div className="flex flex-1 flex-col overflow-x-clip">
      <div
        ref={trackRef}
        {...handlers}
        className={cn("relative flex flex-1 touch-pan-y flex-col will-change-transform", className)}
      >
        {neighbor === -1 ? (
          <div
            aria-hidden="true"
            className="pointer-events-none absolute inset-y-0 right-full w-full"
          >
            {prev}
          </div>
        ) : null}
        <SwipeTouchContext value={touchTarget}>{children}</SwipeTouchContext>
        {neighbor === 1 ? (
          <div
            aria-hidden="true"
            className="pointer-events-none absolute inset-y-0 left-full w-full"
          >
            {next}
          </div>
        ) : null}
      </div>
    </div>
  );
}
