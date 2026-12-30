import { useState } from "react";
import type { ReactNode } from "react";

import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@forthepeople/ui/components/ui/dialog";

import { PlaylistChoices } from "@/app/_components/music/playlist-choices";
import { AddToPlaylistContext } from "@/lib/hooks/use-add-to-playlist";
import type { Track } from "@/lib/spotify/models";

export function AddToPlaylistProvider({ children }: { children: ReactNode }) {
  const [track, setTrack] = useState<Track | null>(null);
  const close = () => {
    setTrack(null);
  };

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
        <DialogContent className="bg-background">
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
