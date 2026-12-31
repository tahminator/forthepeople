import { EmptyState } from "@forthepeople/ui/components/empty-state";
import { ListButtonRow } from "@forthepeople/ui/components/list-section";
import { PagedListSection } from "@forthepeople/ui/components/paged-list-section";
import { QueryContent } from "@forthepeople/ui/components/query-content";

import { Artwork } from "@/app/_components/music/artwork";
import { RowsSkeleton } from "@/app/_components/music/rows-skeleton";
import { useAddToPlaylist, usePlaylists } from "@/lib/queries/library";
import { useSpotifyStatus } from "@/lib/queries/spotify";
import type { Track } from "@/lib/spotify/models";

export function PlaylistChoices({ track, onDone }: { track: Track; onDone: () => void }) {
  const playlists = usePlaylists();
  const add = useAddToPlaylist();
  const userId = useSpotifyStatus().data?.account?.id;

  return (
    <QueryContent
      query={playlists}
      skeleton={<RowsSkeleton rows={5} />}
      errorTitle="Couldn’t load your playlists"
    >
      {({ items }) => {
        const own = items.filter(
          ({ ownerId, collaborative }) => ownerId === userId || collaborative,
        );

        return own.length === 0 && !playlists.hasNextPage ? (
          <EmptyState title="No playlists yet" description="Make one in Spotify first." />
        ) : (
          <PagedListSection
            label="Your playlists"
            hasMore={playlists.hasNextPage}
            loadingMore={playlists.isFetchingNextPage}
            onLoadMore={playlists.fetchNextPage}
          >
            {own.map((playlist) => (
              <ListButtonRow
                key={playlist.id}
                leading={
                  <Artwork src={playlist.artwork.small} kind="playlist" className="size-10" />
                }
                title={playlist.name}
                onClick={() => {
                  onDone();
                  add.mutate({ playlist, track });
                }}
              />
            ))}
          </PagedListSection>
        );
      }}
    </QueryContent>
  );
}
