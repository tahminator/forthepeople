import { ExternalLinkIcon, ListMusicIcon } from "lucide-react";

import { EmptyState } from "@forthepeople/ui/components/empty-state";
import { Button } from "@forthepeople/ui/components/ui/button";
import { problemStatus } from "@forthepeople/ui/lib/errors";

import type { PagedQuery } from "@/app/_components/music/paged-content";
import { PagedTracks } from "@/app/_components/music/paged-tracks";
import type { Playlist, TrackEntry } from "@/lib/spotify/models";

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
  songs: PagedQuery<TrackEntry>;
}

export function PlaylistSongs({ playlist, songs }: PlaylistSongsProps) {
  const status = problemStatus(songs.error);

  if (status === 403 || status === 404) {
    return <HiddenSongs playlist={playlist} />;
  }

  return (
    <PagedTracks
      query={songs}
      label="Songs"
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
