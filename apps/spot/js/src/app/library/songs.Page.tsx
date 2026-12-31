import { HeartIcon } from "lucide-react";

import { DetailPanel } from "@forthepeople/ui/components/detail-panel";
import { EmptyState } from "@forthepeople/ui/components/empty-state";
import { useBackLabel } from "@forthepeople/ui/lib/hooks/use-back-label";

import { SearchableSongs } from "@/app/_components/music/searchable-songs";
import { MiniPlayerSpace } from "@/app/_components/player/mini-player";
import { LikedSongsHeader } from "@/app/library/_components/liked-songs-header";
import { useLikedSongList } from "@/lib/queries/song-lists";
import { songOrders } from "@/lib/song-list";

export function LikedSongsPage() {
  const { songs, list } = useLikedSongList();

  return (
    <DetailPanel backLabel={useBackLabel("Library")} backTo="/library">
      <LikedSongsHeader songs={songs} list={list} />
      <SearchableSongs
        list={list}
        orders={songOrders.liked}
        searchLabel="Search Liked Songs"
        canSearch={songs.data?.total !== 0}
        fromLikedSongs
        empty={
          <EmptyState
            icon={<HeartIcon />}
            title="No liked songs yet"
            description="Tap the heart on a song to keep it here."
          />
        }
      />
      <MiniPlayerSpace />
    </DetailPanel>
  );
}
