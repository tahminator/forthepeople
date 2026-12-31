import { HeartIcon } from "lucide-react";

import { EmptyState } from "@forthepeople/ui/components/empty-state";
import { PanelPage } from "@forthepeople/ui/components/page";
import { useBackLabel } from "@forthepeople/ui/lib/hooks/use-back-label";

import { RowsSkeleton } from "@/app/_components/music/rows-skeleton";
import { ArtistSongs } from "@/app/artists/_components/artist-songs";
import { useRouteId } from "@/lib/hooks/use-route-id";
import { useArtist } from "@/lib/queries/catalog";
import { useLikedSongs } from "@/lib/queries/library";
import { likedSongsBy } from "@/lib/spotify/liked-songs";

export function ArtistSongsPage() {
  const id = useRouteId();
  const name = useArtist(id).data?.name;
  const songs = useLikedSongs((liked) => likedSongsBy(liked, id));

  return (
    <PanelPage
      title="Liked Songs"
      backLabel={useBackLabel("Artist")}
      backTo={`/artists/${id}`}
      query={{ ...songs, isError: songs.isLoadingError }}
      skeleton={<RowsSkeleton />}
      errorTitle="Couldn’t load your liked songs"
      isEmpty={(tracks) => tracks.length === 0}
      empty={
        <EmptyState
          icon={<HeartIcon />}
          title="No liked songs yet"
          description={`Tap the heart on a song by ${name ?? "this artist"} to keep it here.`}
        />
      }
    >
      {(tracks) => <ArtistSongs tracks={tracks} artist={name} />}
    </PanelPage>
  );
}
