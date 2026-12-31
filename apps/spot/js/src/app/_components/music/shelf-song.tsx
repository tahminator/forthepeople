import { cn } from "@forthepeople/ui/lib/utils";

import { ShelfItemContent, shelfItemClass } from "@/app/_components/music/shelf";
import { TrackContextMenu } from "@/app/_components/music/track-menu";
import { playTracks } from "@/lib/player/play-tracks";
import { artistNames } from "@/lib/spotify/models";
import type { Track } from "@/lib/spotify/models";

export function ShelfSong({ track }: { track: Track }) {
  return (
    <TrackContextMenu track={track}>
      <li className="w-34 shrink-0 snap-start">
        <button
          type="button"
          aria-label={`Play ${track.name} by ${artistNames(track.artists)}`}
          disabled={!track.playable}
          className={cn(shelfItemClass, "text-left disabled:opacity-50")}
          onClick={() => {
            playTracks([track]);
          }}
        >
          <ShelfItemContent
            title={track.name}
            subtitle={`Song · ${artistNames(track.artists)}`}
            artwork={track.album?.artwork.small ?? null}
            kind="track"
          />
        </button>
      </li>
    </TrackContextMenu>
  );
}
