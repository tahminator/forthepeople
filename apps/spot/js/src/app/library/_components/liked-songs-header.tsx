import type { QueryState } from "@forthepeople/ui/components/query-content";

import { CollectionHeader, PlayButtons } from "@/app/_components/music/collection-header";
import { countLabel } from "@/lib/format";
import { playTracks, shuffleTracks } from "@/lib/player/play-tracks";
import { useLikedSongs } from "@/lib/queries/library";
import type { PagedList } from "@/lib/queries/paged";
import type { SongList } from "@/lib/queries/song-lists";
import { useSpotifyStatus } from "@/lib/queries/spotify";
import type { TrackEntry } from "@/lib/spotify/models";

const blankLine = "\u00A0";

interface LikedSongsHeaderProps {
  songs: QueryState<PagedList<TrackEntry>>;
  list: SongList;
}

export function LikedSongsHeader({ songs, list }: LikedSongsHeaderProps) {
  const owner = useSpotifyStatus().data?.account?.displayName;
  const everySong = useLikedSongs();
  const total = songs.data?.total;
  const tracks = everySong.data?.tracks ?? songs.data?.items.map(({ track }) => track) ?? [];
  const sorted = list.sorted ? list.queue?.map(({ track }) => track) : undefined;

  return (
    <CollectionHeader
      title="Liked Songs"
      subtitle={owner ?? blankLine}
      details={total === undefined ? blankLine : countLabel(total, "song")}
      artwork={null}
      kind="liked"
    >
      <PlayButtons
        canPlay={tracks.length > 0 && (!list.sorted || sorted !== undefined)}
        canShuffle={tracks.length > 0 && !everySong.isPending}
        onPlay={() => {
          playTracks(sorted ?? tracks, { fromLikedSongs: true });
        }}
        onShuffle={() => {
          shuffleTracks(tracks, { fromLikedSongs: true });
        }}
      />
    </CollectionHeader>
  );
}
