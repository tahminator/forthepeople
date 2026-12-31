import {
  PauseIcon,
  PlayIcon,
  Repeat1Icon,
  RepeatIcon,
  ShuffleIcon,
  SkipBackIcon,
  SkipForwardIcon,
} from "lucide-react";

import { Button } from "@forthepeople/ui/components/ui/button";
import { cn } from "@forthepeople/ui/lib/utils";

import { usePlayerValue } from "@/lib/hooks/use-player";
import { player } from "@/lib/player/player";
import type { RepeatMode } from "@/lib/player/state";

const repeatLabels: Record<RepeatMode, string> = {
  off: "Repeat is off",
  context: "Repeating all",
  track: "Repeating this song",
};

export function PlayPauseButton({ className }: { className?: string }) {
  const paused = usePlayerValue((snapshot) => snapshot.paused);

  return (
    <Button
      variant="ghost"
      size="icon-lg"
      className={cn("rounded-full text-foreground [&_svg]:fill-current", className)}
      aria-label={paused ? "Play" : "Pause"}
      aria-keyshortcuts="Space"
      onClick={() => {
        void player.toggle();
      }}
    >
      {paused ? <PlayIcon /> : <PauseIcon />}
    </Button>
  );
}

interface SkipButtonProps {
  direction: "next" | "previous";
  className?: string;
}

export function SkipButton({ direction, className }: SkipButtonProps) {
  const next = direction === "next";

  return (
    <Button
      variant="ghost"
      size="icon-lg"
      className={cn("rounded-full text-foreground [&_svg]:fill-current", className)}
      aria-label={next ? "Next song" : "Previous song"}
      aria-keyshortcuts={next ? "Shift+ArrowRight" : "Shift+ArrowLeft"}
      onClick={() => {
        void player.skip(direction);
      }}
    >
      {next ? <SkipForwardIcon /> : <SkipBackIcon />}
    </Button>
  );
}

export function ShuffleButton() {
  const shuffle = usePlayerValue((snapshot) => snapshot.shuffle);

  return (
    <Button
      variant="ghost"
      size="icon-lg"
      className={cn("rounded-full", shuffle ? "text-primary" : "text-muted-foreground")}
      aria-label="Shuffle"
      aria-pressed={shuffle}
      onClick={() => {
        void player.toggleShuffle();
      }}
    >
      <ShuffleIcon className="size-5.5" />
    </Button>
  );
}

export function RepeatButton() {
  const repeat = usePlayerValue((snapshot) => snapshot.repeat);

  return (
    <Button
      variant="ghost"
      size="icon-lg"
      className={cn("rounded-full", repeat === "off" ? "text-muted-foreground" : "text-primary")}
      aria-label={repeatLabels[repeat]}
      onClick={() => {
        void player.cycleRepeat();
      }}
    >
      {repeat === "track" ? (
        <Repeat1Icon className="size-5.5" />
      ) : (
        <RepeatIcon className="size-5.5" />
      )}
    </Button>
  );
}
