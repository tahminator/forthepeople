import { ListMusicIcon, MusicIcon } from "lucide-react";

import { EmptyState } from "@forthepeople/ui/components/empty-state";
import { Button } from "@forthepeople/ui/components/ui/button";

import { NowPlaying } from "@/app/_components/player/now-playing";
import { QueueSheet } from "@/app/_components/player/queue-sheet";
import { DragSheet } from "@/components/drag-sheet";
import type { DragSheet as DragSheetState } from "@/lib/hooks/use-drag-sheet";
import { usePlayerValue } from "@/lib/hooks/use-player";
import { useQueueSheet } from "@/lib/hooks/use-queue-sheet";

export function PlayerSheet({ sheet }: { sheet: DragSheetState }) {
  const track = usePlayerValue((snapshot) => snapshot.track);
  const queue = useQueueSheet(sheet);

  return (
    <>
      <DragSheet
        sheet={sheet}
        label="Now playing"
        closeLabel="Close player"
        trailing={
          <Button
            variant="ghost"
            size="icon-lg"
            className="rounded-full glass-sm text-foreground"
            aria-label="Up next"
            onClick={queue.show}
          >
            <ListMusicIcon className="size-5.5" />
          </Button>
        }
      >
        {track === null ? (
          <EmptyState
            icon={<MusicIcon />}
            title="Nothing playing"
            description="Pick a song and it shows up here."
          />
        ) : (
          <NowPlaying track={track} />
        )}
      </DragSheet>
      <QueueSheet sheet={queue} />
    </>
  );
}
