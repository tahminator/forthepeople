import { MicVocalIcon, MusicIcon } from "lucide-react";
import type { RefObject } from "react";

import { EmptyState } from "@forthepeople/ui/components/empty-state";

import { TimedLyrics } from "@/app/_components/player/timed-lyrics";
import { useFollowLine } from "@/lib/hooks/use-follow-line";
import type { Lyrics } from "@/lib/lyrics/lrclib";

type ScrollerRef = RefObject<HTMLElement | null>;

function PlainLyrics({ text, scrollerRef }: { text: string; scrollerRef: ScrollerRef }) {
  useFollowLine(scrollerRef, -1);

  return <p className="type-title3 whitespace-pre-line">{text}</p>;
}

export function FoundLyrics({ lyrics, scrollerRef }: { lyrics: Lyrics; scrollerRef: ScrollerRef }) {
  if (lyrics.kind === "instrumental") {
    return (
      <EmptyState icon={<MusicIcon />} title="Instrumental" description="This song has no words." />
    );
  }

  if (lyrics.kind === "none") {
    return (
      <EmptyState
        icon={<MicVocalIcon />}
        title="No lyrics"
        description="LRCLIB doesn’t have lyrics for this song yet."
      />
    );
  }

  return (
    <>
      {lyrics.kind === "timed" ? (
        <TimedLyrics lines={lyrics.lines} scrollerRef={scrollerRef} />
      ) : (
        <PlainLyrics text={lyrics.text} scrollerRef={scrollerRef} />
      )}
      <p className="type-footnote text-muted-foreground">Lyrics from LRCLIB</p>
    </>
  );
}
