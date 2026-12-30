import { MusicIcon, PauseIcon, PlayIcon } from "lucide-react";

import { Button } from "@forthepeople/ui/components/ui/button";
import { Card, CardContent } from "@forthepeople/ui/components/ui/card";
import { Progress } from "@forthepeople/ui/components/ui/progress";

import { formatPosition } from "@/lib/checks";
import type { Song } from "@/lib/playback-test";

function Artwork({ url }: { url: string | null }) {
  if (url === null) {
    return (
      <span className="flex size-16 shrink-0 items-center justify-center rounded-xl bg-fill">
        <MusicIcon className="size-6 text-muted-foreground" aria-hidden="true" />
      </span>
    );
  }

  return <img src={url} alt="" width={64} height={64} className="size-16 shrink-0 rounded-xl" />;
}

interface NowPlayingProps {
  song: Song;
  onToggle: () => void;
}

export function NowPlaying({ song, onToggle }: NowPlayingProps) {
  const percent = song.durationMs === 0 ? 0 : (song.positionMs / song.durationMs) * 100;

  return (
    <Card>
      <CardContent className="flex flex-col gap-4">
        <div className="flex items-center gap-3">
          <Artwork url={song.artwork} />
          <div className="min-w-0 flex-1">
            <div className="truncate type-headline">{song.title}</div>
            <div className="truncate type-subheadline text-muted-foreground">{song.artist}</div>
          </div>
          <Button size="icon-lg" aria-label={song.paused ? "Play" : "Pause"} onClick={onToggle}>
            {song.paused ? (
              <PlayIcon className="fill-current" />
            ) : (
              <PauseIcon className="fill-current" />
            )}
          </Button>
        </div>
        <div className="flex flex-col gap-1.5">
          <Progress value={percent} aria-label="Song position" />
          <div className="flex justify-between type-caption1 text-muted-foreground tabular-nums">
            <span>{formatPosition(song.positionMs)}</span>
            <span>{formatPosition(song.durationMs)}</span>
          </div>
        </div>
      </CardContent>
    </Card>
  );
}
