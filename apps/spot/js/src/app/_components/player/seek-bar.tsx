import { useState } from "react";

import { Slider } from "@forthepeople/ui/components/ui/slider";

import { formatDuration } from "@/lib/format";
import { usePlaybackPosition, usePlayerValue } from "@/lib/hooks/use-player";
import { player } from "@/lib/player/player";

export function SeekBar() {
  const position = usePlaybackPosition();
  const duration = usePlayerValue((snapshot) => snapshot.durationMs);
  const [dragged, setDragged] = useState<number | null>(null);
  const shown = dragged ?? position;

  return (
    <div className="flex flex-col">
      <Slider
        min={0}
        max={Math.max(duration, 1)}
        step={1000}
        value={[shown]}
        disabled={duration === 0}
        thumbLabel="Position in song"
        thumbValueText={`${formatDuration(shown)} of ${formatDuration(duration)}`}
        className="[&_[data-slot=slider-range]]:bg-foreground [&_[data-slot=slider-thumb]]:size-4"
        onValueChange={([value = 0]) => {
          setDragged(value);
        }}
        onValueCommit={([value = 0]) => {
          setDragged(null);
          void player.seek(value);
        }}
      />
      <div className="flex justify-between type-caption1 text-muted-foreground tabular-nums">
        <span>{formatDuration(shown)}</span>
        <span>−{formatDuration(duration - shown)}</span>
      </div>
    </div>
  );
}

export function MiniProgress() {
  const position = usePlaybackPosition();
  const duration = usePlayerValue((snapshot) => snapshot.durationMs);
  const share = duration === 0 ? 0 : position / duration;

  return (
    <span
      aria-hidden="true"
      className="pointer-events-none absolute inset-x-5 bottom-px h-0.5 overflow-hidden rounded-full"
    >
      <span
        className="block h-full origin-left bg-primary transition-transform duration-500 ease-linear motion-reduce:transition-none"
        style={{ transform: `scaleX(${String(share)})` }}
      />
    </span>
  );
}
