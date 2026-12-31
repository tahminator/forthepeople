import { PanelPage } from "@forthepeople/ui/components/page";
import { useBackLabel } from "@forthepeople/ui/lib/hooks/use-back-label";

import { CollectionHeaderSkeleton } from "@/app/_components/music/collection-header";
import { MiniPlayerSpace } from "@/app/_components/player/mini-player";
import { AlbumHeader } from "@/app/albums/_components/album-header";
import { AlbumSongs } from "@/app/albums/_components/album-songs";
import { useRouteId } from "@/lib/hooks/use-route-id";
import { useAlbum } from "@/lib/queries/catalog";
import { useAlbumSongs } from "@/lib/queries/song-lists";

export function AlbumPage() {
  const id = useRouteId();
  const query = useAlbum(id);
  const list = useAlbumSongs(id);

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
          <AlbumHeader album={album} list={list} />
          <AlbumSongs album={album} list={list} />
          <MiniPlayerSpace />
        </>
      )}
    </PanelPage>
  );
}
