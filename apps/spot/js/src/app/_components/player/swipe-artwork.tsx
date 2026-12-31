import { useRef } from "react";

import { Artwork } from "@/app/_components/music/artwork";
import { useSwipeSkip } from "@/lib/hooks/use-swipe-skip";
import type { Track } from "@/lib/spotify/models";

export function SwipeArtwork({ track }: { track: Track }) {
  const ref = useRef<HTMLDivElement>(null);

  useSwipeSkip(ref);

  return (
    <div ref={ref}>
      <Artwork
        src={track.album?.artwork.large ?? null}
        kind="track"
        className="mx-auto aspect-square w-full max-w-[max(12rem,min(100%,calc(100dvh-env(safe-area-inset-top)-env(safe-area-inset-bottom)-25rem)))] rounded-[26px] shadow-[0_16px_48px_rgba(0,0,0,0.22)]"
      />
    </div>
  );
}
