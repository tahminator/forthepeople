import { ErrorState } from "@forthepeople/ui/components/error-state";
import { ListSection } from "@forthepeople/ui/components/list-section";

import { AlbumRow } from "@/app/_components/music/media-row";
import { NoMatches } from "@/app/_components/music/no-matches";
import { RowsSkeleton } from "@/app/_components/music/rows-skeleton";
import { TrackList } from "@/app/_components/music/track-list";
import { useArtistMatches } from "@/lib/queries/artist-search";
import type { Artist } from "@/lib/spotify/models";

export function ArtistResults({ artist, text }: { artist: Artist; text: string }) {
  const { songs, albums } = useArtistMatches(artist, text);
  const failed = [songs, albums].find(({ isError }) => isError);

  if (failed !== undefined) {
    return (
      <ErrorState
        title="Couldn’t search this artist"
        error={failed.error}
        onRetry={failed.refetch}
      />
    );
  }

  if (songs.items?.length === 0 && !songs.hasNextPage && albums.items?.length === 0) {
    return <NoMatches title={`Nothing by ${artist.name}`} />;
  }

  return (
    <>
      {songs.items === undefined ? <RowsSkeleton rows={5} header="Songs" /> : null}
      {songs.items === undefined || (songs.items.length === 0 && !songs.hasNextPage) ? null : (
        <TrackList
          label="Songs"
          header="Songs"
          entries={songs.items.map((track, position) => ({ position, track }))}
          hasMore={songs.hasNextPage}
          loadingMore={songs.isFetchingNextPage}
          onLoadMore={songs.fetchNextPage}
          autoLoad={false}
        />
      )}
      {albums.items === undefined ? (
        <RowsSkeleton rows={3} header="Albums and singles" leading="media" />
      ) : null}
      {albums.items === undefined || albums.items.length === 0 ? null : (
        <ListSection label="Albums" header="Albums and singles">
          {albums.items.map((album) => (
            <AlbumRow key={album.id} album={album} />
          ))}
        </ListSection>
      )}
    </>
  );
}
