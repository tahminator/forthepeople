import type { RefObject } from "react";

import { QueryContent } from "@forthepeople/ui/components/query-content";
import { LoadingRegion } from "@forthepeople/ui/components/skeletons";
import { Skeleton } from "@forthepeople/ui/components/ui/skeleton";
import { cn } from "@forthepeople/ui/lib/utils";

import { FoundLyrics } from "@/app/_components/player/found-lyrics";
import { useLyrics } from "@/lib/queries/lyrics";
import type { Track } from "@/lib/spotify/models";

const lineWidths = ["w-4/5", "w-3/5", "w-11/12", "w-2/3", "w-3/4", "w-1/2", "w-5/6", "w-2/5"];

function LyricsSkeleton() {
  return (
    <LoadingRegion label="Loading lyrics" className="flex flex-col gap-1">
      {lineWidths.map((width) => (
        <div key={width} className="py-2">
          <Skeleton className={cn("h-7", width)} />
        </div>
      ))}
    </LoadingRegion>
  );
}

interface LyricsViewProps {
  track: Track;
  scrollerRef: RefObject<HTMLElement | null>;
}

export function LyricsView({ track, scrollerRef }: LyricsViewProps) {
  const lyrics = useLyrics(track);

  return (
    <QueryContent
      query={lyrics}
      skeleton={<LyricsSkeleton />}
      errorTitle="Couldn’t load the lyrics"
    >
      {(found) => <FoundLyrics lyrics={found} scrollerRef={scrollerRef} />}
    </QueryContent>
  );
}
