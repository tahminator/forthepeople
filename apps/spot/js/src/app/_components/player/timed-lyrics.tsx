import type { RefObject } from "react";

import { cn } from "@forthepeople/ui/lib/utils";

import { useCurrentLine } from "@/lib/hooks/use-current-line";
import { useFollowLine } from "@/lib/hooks/use-follow-line";
import type { LyricLine } from "@/lib/lyrics/lines";
import { player } from "@/lib/player/player";

interface TimedLyricsProps {
  lines: LyricLine[];
  scrollerRef: RefObject<HTMLElement | null>;
}

export function TimedLyrics({ lines, scrollerRef }: TimedLyricsProps) {
  const current = useCurrentLine(lines);

  useFollowLine(scrollerRef, current);

  return (
    <ol className="flex flex-col gap-1">
      {lines.map(({ startMs, text }, index) => (
        <li key={`${String(startMs)}-${text}`} data-line={index} aria-current={index === current}>
          <button
            type="button"
            className={cn(
              "w-full rounded-xl py-2 text-left type-title2 font-bold transition-colors duration-250 outline-none focus-visible:ring-4 focus-visible:ring-ring/35 motion-reduce:transition-none",
              index === current ? "text-foreground" : "text-muted-foreground",
            )}
            onMouseDown={(event) => {
              event.preventDefault();
            }}
            onClick={() => {
              void player.seek(startMs);
            }}
          >
            {text === "" ? <span aria-label="Music">♪</span> : text}
          </button>
        </li>
      ))}
    </ol>
  );
}
