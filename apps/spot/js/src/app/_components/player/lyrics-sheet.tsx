import { LyricsView } from "@/app/_components/player/lyrics-view";
import { PlayPauseButton } from "@/app/_components/player/transport";
import { DragSheet } from "@/components/drag-sheet";
import type { DragSheet as DragSheetState } from "@/lib/hooks/use-drag-sheet";
import { artistNames } from "@/lib/spotify/models";
import type { Track } from "@/lib/spotify/models";

interface LyricsSheetProps {
  sheet: DragSheetState;
  track: Track;
}

export function LyricsSheet({ sheet, track }: LyricsSheetProps) {
  return (
    <DragSheet
      sheet={sheet}
      label="Lyrics"
      closeLabel="Close lyrics"
      className="z-41"
      headerClassName="bg-linear-to-b from-background from-60% to-transparent"
    >
      <LyricsView key={track.uri} track={track} scrollerRef={sheet.sheetRef} />
      <div className="sticky bottom-[max(env(safe-area-inset-bottom),1rem)] mt-auto flex items-center gap-2 rounded-[22px] glass py-1.5 pr-1.5 pl-4">
        <div className="min-w-0 flex-1">
          <p className="truncate type-subheadline font-semibold">{track.name}</p>
          <p className="truncate type-footnote text-muted-foreground">
            {artistNames(track.artists)}
          </p>
        </div>
        <PlayPauseButton className="[&_svg]:size-6" />
      </div>
    </DragSheet>
  );
}
