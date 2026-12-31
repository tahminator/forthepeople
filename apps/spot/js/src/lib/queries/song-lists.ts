import type { QueryState } from "@forthepeople/ui/components/query-content";

import { useListFilter } from "@/lib/hooks/use-list-filter";
import type { ListFilterControls } from "@/lib/hooks/use-list-filter";
import {
  useAlbumTracks,
  useEveryAlbumTrack,
  useEveryPlaylistTrack,
  usePlaylistTracks,
} from "@/lib/queries/catalog";
import { useLikedSongs, useSavedTracks } from "@/lib/queries/library";
import type { PagedList } from "@/lib/queries/paged";
import { arrangeSongs, isNarrowed } from "@/lib/song-list";
import { songEntries } from "@/lib/spotify/liked-songs";
import type { TrackEntry } from "@/lib/spotify/models";

interface SongsQuery<Data> extends QueryState<Data> {
  hasNextPage: boolean;
  isFetchingNextPage: boolean;
  fetchNextPage: () => Promise<unknown>;
}

export interface SongList {
  query: SongsQuery<{ items: TrackEntry[] }>;
  filter: ListFilterControls;
  queue: TrackEntry[] | undefined;
  sorted: boolean;
}

function songList(
  songs: SongsQuery<PagedList<TrackEntry>>,
  everySong: QueryState<TrackEntry[]>,
  filter: ListFilterControls,
): SongList {
  const sorted = filter.order !== "original";

  if (!isNarrowed(filter)) {
    return { query: songs, filter, queue: undefined, sorted };
  }

  const { isPending, isError, error, refetch } = songs.hasNextPage ? everySong : songs;
  const loaded = songs.hasNextPage ? everySong.data : songs.data?.items;
  const arranged = loaded === undefined ? undefined : arrangeSongs(loaded, filter);

  return {
    query: {
      isPending,
      isError,
      error,
      refetch,
      data: arranged === undefined ? undefined : { items: arranged.shown },
      hasNextPage: false,
      isFetchingNextPage: false,
      fetchNextPage: refetch,
    },
    filter,
    queue: arranged?.queue,
    sorted,
  };
}

export function usePlaylistSongs(id: string): SongList {
  const filter = useListFilter();
  const songs = usePlaylistTracks(id);
  const everySong = useEveryPlaylistTrack(id, isNarrowed(filter) && songs.hasNextPage);

  return songList(songs, everySong, filter);
}

export function useAlbumSongs(id: string): SongList {
  const filter = useListFilter();
  const songs = useAlbumTracks(id);
  const everySong = useEveryAlbumTrack(id, isNarrowed(filter) && songs.hasNextPage);

  return songList(songs, everySong, filter);
}

export function useLikedSongList() {
  const filter = useListFilter();
  const songs = useSavedTracks();
  const everySong = useLikedSongs(songEntries);

  return {
    songs,
    list: songList(songs, { ...everySong, isError: everySong.isLoadingError }, filter),
  };
}
