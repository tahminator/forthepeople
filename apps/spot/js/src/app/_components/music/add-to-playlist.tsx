import { useCallback, useState } from "react";
import type { ReactNode } from "react";

import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@forthepeople/ui/components/ui/dialog";

import { PlaylistChoices } from "@/app/_components/music/playlist-choices";
import { SheetGrabber } from "@/components/sheet-grabber";
import { attachDragDismiss } from "@/lib/gestures/drag-dismiss";
import { AddToPlaylistContext } from "@/lib/hooks/use-add-to-playlist";
import type { Track } from "@/lib/spotify/models";

export function AddToPlaylistProvider({ children }: { children: ReactNode }) {
  const [track, setTrack] = useState<Track | null>(null);
  const close = () => {
    setTrack(null);
  };
  const sheetRef = useCallback(
    (sheet: HTMLDivElement | null) =>
      sheet === null
        ? undefined
        : attachDragDismiss(sheet, () => {
            setTrack(null);
          }),
    [],
  );

  return (
    <AddToPlaylistContext value={setTrack}>
      {children}
      <Dialog
        open={track !== null}
        onOpenChange={(open) => {
          if (!open) {
            close();
          }
        }}
      >
        <DialogContent
          ref={sheetRef}
          className="bg-background max-sm:top-auto max-sm:bottom-0 max-sm:max-w-none max-sm:translate-y-0 max-sm:rounded-b-none max-sm:pt-7 max-sm:pb-[calc(env(safe-area-inset-bottom)+1.25rem)] max-sm:data-open:zoom-in-100 max-sm:data-open:slide-in-from-bottom max-sm:data-closed:zoom-out-100 max-sm:data-closed:slide-out-to-bottom"
        >
          <SheetGrabber className="sm:hidden" />
          <DialogHeader>
            <DialogTitle>Add to playlist</DialogTitle>
            <DialogDescription className="truncate">{track?.name}</DialogDescription>
          </DialogHeader>
          {track === null ? null : <PlaylistChoices track={track} onDone={close} />}
        </DialogContent>
      </Dialog>
    </AddToPlaylistContext>
  );
}
