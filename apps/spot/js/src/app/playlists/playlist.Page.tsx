import { PanelPage } from "@forthepeople/ui/components/page";
import { useBackLabel } from "@forthepeople/ui/lib/hooks/use-back-label";

import {
  CollectionHeader,
  CollectionHeaderSkeleton,
  PlayButtons,
} from "@/app/_components/music/collection-header";
import { LikeButton } from "@/app/_components/music/like-button";
import { MiniPlayerSpace } from "@/app/_components/player/mini-player";
import { PlaylistSongs } from "@/app/playlists/_components/playlist-songs";
import { countLabel } from "@/lib/format";
import { useRouteId } from "@/lib/hooks/use-route-id";
import { player } from "@/lib/player/player";
import { usePlaylist, usePlaylistTracks } from "@/lib/queries/catalog";

export function PlaylistPage() {
  const id = useRouteId();
  const query = usePlaylist(id);
  const songs = usePlaylistTracks(id);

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
          <CollectionHeader
            title={playlist.name}
            subtitle={playlist.ownerName}
            {...(playlist.totalTracks === null
              ? {}
              : { details: countLabel(playlist.totalTracks, "song") })}
            artwork={playlist.artwork.large}
            kind="playlist"
            action={<LikeButton uri={playlist.uri} noun="playlist" />}
          >
            <PlayButtons
              contextUri={playlist.uri}
              onPlay={() => {
                void player.play({ contextUri: playlist.uri });
              }}
            />
          </CollectionHeader>
          <PlaylistSongs playlist={playlist} songs={songs} />
          <MiniPlayerSpace />
        </>
      )}
    </PanelPage>
  );
}
