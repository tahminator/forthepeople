import { Disc3Icon } from "lucide-react";

import { PanelPage } from "@forthepeople/ui/components/page";
import { useBackLabel } from "@forthepeople/ui/lib/hooks/use-back-label";

import { CollectionHeaderSkeleton } from "@/app/_components/music/collection-header";
import { AlbumRow } from "@/app/_components/music/media-row";
import { PagedContent } from "@/app/_components/music/paged-content";
import { MiniPlayerSpace } from "@/app/_components/player/mini-player";
import { ArtistHeader } from "@/app/artists/_components/artist-header";
import { useRouteId } from "@/lib/hooks/use-route-id";
import { useArtist, useArtistAlbums } from "@/lib/queries/catalog";

export function ArtistPage() {
  const id = useRouteId();
  const query = useArtist(id);
  const albums = useArtistAlbums(id);

  return (
    <PanelPage
      backLabel={useBackLabel("Home")}
      backTo="/"
      query={query}
      skeleton={<CollectionHeaderSkeleton />}
      errorTitle="Couldn’t load this artist"
    >
      {(artist) => (
        <>
          <ArtistHeader artist={artist} />
          <PagedContent
            label="Albums"
            header="Albums and singles"
            query={albums}
            icon={<Disc3Icon />}
            emptyTitle="No albums"
            emptyDescription="Spotify has nothing listed for this artist."
          >
            {(album) => <AlbumRow key={album.id} album={album} />}
          </PagedContent>
          <MiniPlayerSpace />
        </>
      )}
    </PanelPage>
  );
}
