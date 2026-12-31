import { CollectionHeader } from "@/app/_components/music/collection-header";
import { ContextPlayButtons } from "@/app/_components/music/context-play-buttons";
import { LikeButton } from "@/app/_components/music/like-button";
import { countLabel } from "@/lib/format";
import type { SongList } from "@/lib/queries/song-lists";
import type { Playlist } from "@/lib/spotify/models";

export function PlaylistHeader({ playlist, list }: { playlist: Playlist; list: SongList }) {
  return (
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
      <ContextPlayButtons contextUri={playlist.uri} list={list} />
    </CollectionHeader>
  );
}
