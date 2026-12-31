import { ErrorState } from "@forthepeople/ui/components/error-state";
import { QueryContent } from "@forthepeople/ui/components/query-content";

import { Shelf, ShelfItem, ShelfSkeleton } from "@/app/_components/music/shelf";
import { ShelfSong } from "@/app/_components/music/shelf-song";
import { useRecentlyPlayed } from "@/lib/hooks/use-recently-played";
import { useTopArtists } from "@/lib/queries/catalog";
import { usePlaylists } from "@/lib/queries/library";

const shelfLimit = 12;

export function RecentShelf() {
  const recent = useRecentlyPlayed();

  if (recent.isError && recent.data === undefined) {
    return (
      <ErrorState title="Couldn’t reach Spotify" error={recent.error} onRetry={recent.refetch} />
    );
  }

  return (
    <QueryContent
      query={{ ...recent, isError: false }}
      skeleton={<ShelfSkeleton header="Recently played" />}
      isEmpty={(items) => items.length === 0}
      empty={null}
    >
      {(items) => (
        <Shelf header="Recently played">
          {items
            .slice(0, shelfLimit)
            .map((item) =>
              item.kind === "track" ? (
                <ShelfSong key={item.key} track={item.track} />
              ) : (
                <ShelfItem
                  key={item.key}
                  to={item.key}
                  title={item.name}
                  subtitle={item.subtitle}
                  artwork={item.artwork}
                  kind={item.kind}
                />
              ),
            )}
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
