import { AudioLinesIcon } from "lucide-react";
import type { ReactNode } from "react";

import { ListButtonRow } from "@forthepeople/ui/components/list-section";
import { cn } from "@forthepeople/ui/lib/utils";

import { Artwork } from "@/app/_components/music/artwork";
import { SwipeToQueue } from "@/app/_components/music/swipe-to-queue";
import { TrackContextMenu, TrackMenuButton } from "@/app/_components/music/track-menu";
import { formatDuration } from "@/lib/format";
import { usePlayerValue } from "@/lib/hooks/use-player";
import { artistNames } from "@/lib/spotify/models";
import type { Track } from "@/lib/spotify/models";

function ExplicitBadge() {
  return (
    <abbr
      title="Explicit"
      className="mr-1.5 inline-block size-3.5 rounded-[3px] bg-fill text-center align-[-0.125em] text-[0.5625rem] leading-3.5 font-semibold no-underline"
    >
      E
    </abbr>
  );
}

function PlayingIcon({ paused }: { paused: boolean }) {
  return (
    <AudioLinesIcon
      aria-label={paused ? "Paused" : "Playing"}
      className={cn("size-5", !paused && "animate-pulse motion-reduce:animate-none")}
    />
  );
}

interface TrackRowProps {
  track: Track;
  leading?: ReactNode;
  onPlay: () => void;
}

function useTrackState(uri: string) {
  return usePlayerValue((snapshot) => {
    if (snapshot.track?.uri !== uri) {
      return "idle";
    }

    return snapshot.paused ? "paused" : "playing";
  });
}

export function TrackRow({ track, leading, onPlay }: TrackRowProps) {
  const state = useTrackState(track.uri);
  const current = state !== "idle";
  const playing = <PlayingIcon paused={state === "paused"} />;

  return (
    <TrackContextMenu track={track}>
      <ListButtonRow
        leading={
          leading === undefined ? (
            <Artwork src={track.album?.artwork.small ?? null} kind="track" className="size-11" />
          ) : (
            <span className="flex w-6 justify-center type-subheadline text-muted-foreground tabular-nums">
              {current ? playing : leading}
            </span>
          )
        }
        title={track.name}
        subtitle={
          <>
            {track.explicit ? <ExplicitBadge /> : null}
            {artistNames(track.artists)}
          </>
        }
        trailing={
          current && leading === undefined ? (
            playing
          ) : (
            <span className="hidden shrink-0 type-subheadline text-muted-foreground tabular-nums sm:inline">
              {formatDuration(track.durationMs)}
            </span>
          )
        }
        tone={current ? "primary" : "default"}
        disabled={!track.playable}
        accessory={
          track.id === null ? undefined : (
            <>
              <SwipeToQueue track={track} />
              <TrackMenuButton track={track} />
            </>
          )
        }
        onClick={onPlay}
      />
    </TrackContextMenu>
  );
}
