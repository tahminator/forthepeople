import { ListStartIcon } from "lucide-react";
import { useRef } from "react";

import { useSwipeToQueue } from "@/lib/hooks/use-swipe-to-queue";
import type { Track } from "@/lib/spotify/models";

export function SwipeToQueue({ track }: { track: Track }) {
  const ref = useRef<HTMLSpanElement>(null);

  useSwipeToQueue(ref, track);

  return (
    <span
      ref={ref}
      aria-hidden="true"
      className="pointer-events-none absolute inset-y-0 right-full hidden w-40 items-center justify-end bg-muted-foreground pr-6 text-white transition-colors group-data-[armed=true]/row:bg-primary group-data-[swiping=true]/row:flex"
    >
      <ListStartIcon className="size-6 transition-transform group-data-[armed=true]/row:scale-120" />
    </span>
  );
}
