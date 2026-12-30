import { HeartIcon } from "lucide-react";

import { DetailPanel } from "@forthepeople/ui/components/detail-panel";
import { EmptyState } from "@forthepeople/ui/components/empty-state";
import { useBackLabel } from "@forthepeople/ui/lib/hooks/use-back-label";

import { PagedTracks } from "@/app/_components/music/paged-tracks";
import { MiniPlayerSpace } from "@/app/_components/player/mini-player";
import { countLabel } from "@/lib/format";
import { useSavedTracks } from "@/lib/queries/library";

export function LikedSongsPage() {
  const songs = useSavedTracks();
  const total = songs.data?.total;

  return (
    <DetailPanel title="Liked Songs" backLabel={useBackLabel("Library")} backTo="/library">
      {total === undefined || total === 0 ? null : (
        <p className="-mt-5 px-1 type-body text-muted-foreground">{countLabel(total, "song")}</p>
      )}
      <PagedTracks
        query={songs}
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
