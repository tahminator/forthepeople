import { ErrorState } from "@forthepeople/ui/components/error-state";
import { QueryContent } from "@forthepeople/ui/components/query-content";

import { Shelf, ShelfItem, ShelfSkeleton } from "@/app/_components/music/shelf";
import { useRecentTracks, useTopArtists } from "@/lib/queries/catalog";
import { usePlaylists } from "@/lib/queries/library";
import { artistNames } from "@/lib/spotify/models";
import type { Track } from "@/lib/spotify/models";

const shelfLimit = 12;

function recentAlbums(tracks: Track[]) {
  const albums = new Map<
    string,
    { id: string; name: string; artist: string; art: string | null }
  >();

  for (const { album, artists } of tracks) {
    if (album !== null && album.id !== null && !albums.has(album.id)) {
      albums.set(album.id, {
        id: album.id,
        name: album.name,
        artist: artistNames(artists),
        art: album.artwork.small,
      });
    }
  }

  return [...albums.values()].slice(0, shelfLimit);
}

export function RecentShelf() {
  const recent = useRecentTracks();

  if (recent.isError && recent.data === undefined) {
    return (
      <ErrorState title="Couldn’t reach Spotify" error={recent.error} onRetry={recent.refetch} />
    );
  }

  return (
    <QueryContent
      query={{ ...recent, isError: false }}
      skeleton={<ShelfSkeleton header="Recently played" />}
      isEmpty={(tracks) => tracks.length === 0}
      empty={null}
    >
      {(tracks) => (
        <Shelf header="Recently played">
          {recentAlbums(tracks).map(({ id, name, artist, art }) => (
            <ShelfItem
              key={id}
              to={`/albums/${id}`}
              title={name}
              subtitle={artist}
              artwork={art}
              kind="album"
            />
          ))}
        </Shelf>
      )}
    </QueryContent>
  );
}

export function PlaylistShelf() {
  const { data, isPending } = usePlaylists();

  if (isPending) {
    return <ShelfSkeleton header="Your playlists" />;
  }

  if (data === undefined || data.items.length === 0) {
    return null;
  }

  return (
    <Shelf header="Your playlists">
      {data.items.slice(0, shelfLimit).map((playlist) => (
        <ShelfItem
          key={playlist.id}
          to={`/playlists/${playlist.id}`}
          title={playlist.name}
          subtitle={playlist.ownerName}
          artwork={playlist.artwork.small}
          kind="playlist"
        />
      ))}
    </Shelf>
  );
}

export function TopArtistShelf() {
  const { data, isPending } = useTopArtists();

  if (isPending) {
    return <ShelfSkeleton header="Your top artists" round />;
  }

  if (data === undefined || data.length === 0) {
    return null;
  }

  return (
    <Shelf header="Your top artists">
      {data.slice(0, shelfLimit).map((artist) => (
        <ShelfItem
          key={artist.id}
          to={`/artists/${artist.id}`}
          title={artist.name}
          artwork={artist.artwork.small}
          kind="artist"
        />
      ))}
    </Shelf>
  );
}
