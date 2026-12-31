import { Disc3Icon } from "lucide-react";

import { EmptyState } from "@forthepeople/ui/components/empty-state";

import { SearchableSongs } from "@/app/_components/music/searchable-songs";
import type { SongList } from "@/lib/queries/song-lists";
import { songOrders } from "@/lib/song-list";
import type { Album } from "@/lib/spotify/models";

export function AlbumSongs({ album, list }: { album: Album; list: SongList }) {
  return (
    <SearchableSongs
      list={list}
      orders={songOrders.album}
      searchLabel="Search this album"
      canSearch={album.totalTracks > 1}
      contextUri={album.uri}
      numbered
      empty={<EmptyState icon={<Disc3Icon />} title="No songs on this album" />}
    />
  );
}
