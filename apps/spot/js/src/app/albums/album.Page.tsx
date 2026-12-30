import { Disc3Icon } from "lucide-react";

import { EmptyState } from "@forthepeople/ui/components/empty-state";
import { PanelPage } from "@forthepeople/ui/components/page";
import { useBackLabel } from "@forthepeople/ui/lib/hooks/use-back-label";

import { CollectionHeaderSkeleton } from "@/app/_components/music/collection-header";
import { PagedTracks } from "@/app/_components/music/paged-tracks";
import { MiniPlayerSpace } from "@/app/_components/player/mini-player";
import { AlbumHeader } from "@/app/albums/_components/album-header";
import { useRouteId } from "@/lib/hooks/use-route-id";
import { useAlbum, useAlbumTracks } from "@/lib/queries/catalog";

export function AlbumPage() {
  const id = useRouteId();
  const query = useAlbum(id);
  const songs = useAlbumTracks(id);

  return (
    <PanelPage
      backLabel={useBackLabel("Home")}
      backTo="/"
      query={query}
      skeleton={<CollectionHeaderSkeleton />}
      errorTitle="Couldn’t load this album"
    >
      {(album) => (
        <>
          <AlbumHeader album={album} />
          <PagedTracks
            query={songs}
            label="Songs"
            contextUri={album.uri}
            numbered
            empty={<EmptyState icon={<Disc3Icon />} title="No songs on this album" />}
          />
          <MiniPlayerSpace />
        </>
      )}
    </PanelPage>
  );
}
