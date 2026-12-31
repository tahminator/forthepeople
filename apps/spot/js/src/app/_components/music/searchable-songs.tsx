import type { ReactNode } from "react";

import { ListSearch } from "@/app/_components/music/list-search";
import { NoMatches } from "@/app/_components/music/no-matches";
import { PagedTracks } from "@/app/_components/music/paged-tracks";
import type { SongList } from "@/lib/queries/song-lists";
import type { SongOrderOption } from "@/lib/song-list";

interface SearchableSongsProps {
  list: SongList;
  orders: readonly SongOrderOption[];
  searchLabel: string;
  canSearch: boolean;
  empty: ReactNode;
  contextUri?: string;
  numbered?: boolean;
  fromLikedSongs?: boolean;
}

export function SearchableSongs({
  list,
  orders,
  searchLabel,
  canSearch,
  empty,
  contextUri,
  ...rows
}: SearchableSongsProps) {
  const songs = (
    <PagedTracks
      {...rows}
      query={list.query}
      label="Songs"
      empty={list.filter.text === "" ? empty : <NoMatches />}
      {...(contextUri === undefined || list.sorted ? {} : { contextUri })}
      {...(list.queue === undefined ? {} : { queue: list.queue })}
    />
  );

  return canSearch ? (
    <ListSearch filter={list.filter} label={searchLabel} orders={orders}>
      {songs}
    </ListSearch>
  ) : (
    songs
  );
}
