import { useRef } from "react";
import type { RefObject } from "react";

import { cn } from "@forthepeople/ui/lib/utils";

import { Artwork } from "@/app/_components/music/artwork";
import { MiniProgress } from "@/app/_components/player/seek-bar";
import { PlayPauseButton, SkipButton } from "@/app/_components/player/transport";
import type { DragSheet } from "@/lib/hooks/use-drag-sheet";
import { usePan } from "@/lib/hooks/use-pan";
import { usePlayer } from "@/lib/hooks/use-player";
import { useSwipeSkip } from "@/lib/hooks/use-swipe-skip";
import { artistNames } from "@/lib/spotify/models";

interface MiniPlayerProps {
  dockRef: RefObject<HTMLElement | null>;
  sheet: DragSheet;
  aboveTabs: boolean;
}

export function MiniPlayer({ dockRef, sheet, aboveTabs }: MiniPlayerProps) {
  const { track, device } = usePlayer();

  const songRef = useRef<HTMLButtonElement>(null);
  const shown = track !== null;

  useSwipeSkip(songRef, shown);
  usePan(
    dockRef,
    {
      axis: "y",
      canLock: (delta) => delta < 0,
      onStart: sheet.grab,
      onMove: sheet.follow,
      onEnd: sheet.release,
    },
    shown,
  );

  if (track === null) {
    return null;
  }

  return (
    <div
      className={cn(
        "pointer-events-none fixed inset-x-0 z-30 flex justify-center px-4 transition-[bottom] duration-250 ease-out motion-reduce:transition-none",
        aboveTabs
          ? "bottom-[calc(max(calc(env(safe-area-inset-bottom)-0.5rem),1rem)+4.5rem)]"
          : "bottom-[max(calc(env(safe-area-inset-bottom)-0.5rem),1rem)]",
      )}
    >
      <section
        ref={dockRef}
        aria-label="Now playing"
        className="pointer-events-auto relative flex w-full max-w-md touch-none items-center gap-1 overflow-hidden rounded-[22px] glass py-1.5 pr-1.5 pl-2"
      >
        <button
          ref={songRef}
          type="button"
          aria-label={`Open player: ${track.name}`}
          onClick={sheet.show}
          className="flex min-w-0 flex-1 items-center gap-3 rounded-[16px] text-left outline-none focus-visible:ring-4 focus-visible:ring-ring/35"
        >
          <Artwork src={track.album?.artwork.small ?? null} kind="track" className="size-11" />
          <span className="min-w-0 flex-1">
            <span className="block truncate type-subheadline font-semibold">{track.name}</span>
            <span className="block truncate type-footnote text-muted-foreground">
              {device === null || device.local
                ? artistNames(track.artists)
                : `Playing on ${device.name}`}
            </span>
          </span>
        </button>
        <SkipButton direction="previous" className="hidden sm:inline-flex" />
        <PlayPauseButton className="[&_svg]:size-6" />
        <SkipButton direction="next" />
        <MiniProgress />
      </section>
    </div>
  );
}

export function MiniPlayerSpace() {
  const { track } = usePlayer();

  return track === null ? null : <div aria-hidden="true" className="order-last h-16 shrink-0" />;
}
