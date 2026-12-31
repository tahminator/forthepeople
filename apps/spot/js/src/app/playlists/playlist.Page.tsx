import { PanelPage } from "@forthepeople/ui/components/page";
import { useBackLabel } from "@forthepeople/ui/lib/hooks/use-back-label";

import { CollectionHeaderSkeleton } from "@/app/_components/music/collection-header";
import { MiniPlayerSpace } from "@/app/_components/player/mini-player";
import { PlaylistHeader } from "@/app/playlists/_components/playlist-header";
import { PlaylistSongs } from "@/app/playlists/_components/playlist-songs";
import { useRouteId } from "@/lib/hooks/use-route-id";
import { usePlaylist } from "@/lib/queries/catalog";
import { usePlaylistSongs } from "@/lib/queries/song-lists";

export function PlaylistPage() {
  const id = useRouteId();
  const query = usePlaylist(id);
  const list = usePlaylistSongs(id);

  return (
    <PanelPage
      backLabel={useBackLabel("Library")}
      backTo="/library"
      query={query}
      skeleton={<CollectionHeaderSkeleton />}
      errorTitle="Couldn’t load this playlist"
    >
      {(playlist) => (
        <>
          <PlaylistHeader playlist={playlist} list={list} />
          <PlaylistSongs playlist={playlist} list={list} />
          <MiniPlayerSpace />
        </>
      )}
    </PanelPage>
  );
}
