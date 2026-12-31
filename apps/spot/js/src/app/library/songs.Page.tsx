import { HeartIcon } from "lucide-react";

import { DetailPanel } from "@forthepeople/ui/components/detail-panel";
import { EmptyState } from "@forthepeople/ui/components/empty-state";
import { useBackLabel } from "@forthepeople/ui/lib/hooks/use-back-label";

import { PagedTracks } from "@/app/_components/music/paged-tracks";
import { MiniPlayerSpace } from "@/app/_components/player/mini-player";
import { LikedSongsHeader } from "@/app/library/_components/liked-songs-header";
import { useSavedTracks } from "@/lib/queries/library";

export function LikedSongsPage() {
  const songs = useSavedTracks();

  return (
    <DetailPanel title="Liked Songs" backLabel={useBackLabel("Library")} backTo="/library">
      <LikedSongsHeader songs={songs} />
      <PagedTracks
        query={songs}
        fromLikedSongs
        label="Liked Songs"
        empty={
          <EmptyState
            icon={<HeartIcon />}
            title="No liked songs yet"
            description="Tap the heart on a song to keep it here."
          />
        }
      />
      <MiniPlayerSpace />
    </DetailPanel>
  );
}
