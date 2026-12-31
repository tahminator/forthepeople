import { ExternalLinkIcon, ListMusicIcon } from "lucide-react";

import { EmptyState } from "@forthepeople/ui/components/empty-state";
import { Button } from "@forthepeople/ui/components/ui/button";
import { problemStatus } from "@forthepeople/ui/lib/errors";

import { SearchableSongs } from "@/app/_components/music/searchable-songs";
import type { SongList } from "@/lib/queries/song-lists";
import { songOrders } from "@/lib/song-list";
import type { Playlist } from "@/lib/spotify/models";

function HiddenSongs({ playlist }: { playlist: Playlist }) {
  return (
    <EmptyState
      icon={<ListMusicIcon />}
      title="Spotify keeps this list private"
      description="You can still play or shuffle it here. Open it in Spotify to see the songs."
      action={
        <Button variant="outline" asChild>
          <a
            href={`https://open.spotify.com/playlist/${playlist.id}`}
            target="_blank"
            rel="noreferrer"
          >
            <ExternalLinkIcon />
            Open in Spotify
          </a>
        </Button>
      }
    />
  );
}

interface PlaylistSongsProps {
  playlist: Playlist;
  list: SongList;
}

export function PlaylistSongs({ playlist, list }: PlaylistSongsProps) {
  const status = problemStatus(list.query.error);

  if (status === 403 || status === 404) {
    return <HiddenSongs playlist={playlist} />;
  }

  return (
    <SearchableSongs
      list={list}
      orders={songOrders.playlist}
      searchLabel="Search this playlist"
      canSearch={playlist.totalTracks !== 0}
      contextUri={playlist.uri}
      empty={
        <EmptyState
          icon={<ListMusicIcon />}
          title="No songs yet"
          description="Add some from a song’s menu."
        />
      }
    />
  );
}
