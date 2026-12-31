import { ListMusicIcon, SearchXIcon } from "lucide-react";

import { ListSection } from "@forthepeople/ui/components/list-section";

import { MediaRow, PlaylistRow } from "@/app/_components/music/media-row";
import { PagedContent } from "@/app/_components/music/paged-content";
import { filterPlaylists } from "@/lib/playlist-filter";
import type { PlaylistFilter } from "@/lib/playlist-filter";
import { usePlaylists } from "@/lib/queries/library";
import { useSpotifyStatus } from "@/lib/queries/spotify";
import { textMatches } from "@/lib/search-results";

const likedSongs = "Liked Songs";

const noPlaylists = {
  icon: <ListMusicIcon />,
  emptyTitle: "No playlists yet",
  emptyDescription: "Playlists you make or follow in Spotify show up here.",
};

const noMatches = {
  icon: <SearchXIcon />,
  emptyTitle: "No matching playlists",
  emptyDescription: "Try fewer words or another filter.",
};

function LikedSongsRow() {
  return <MediaRow to="/library/songs" title={likedSongs} artwork={null} kind="liked" />;
}

export function FilteredPlaylists({ text, group }: PlaylistFilter) {
  const playlists = usePlaylists();
  const userId = useSpotifyStatus().data?.account?.id;
  const { data } = playlists;
  const items = data === undefined ? [] : filterPlaylists(data.items, { text, group }, userId);
  const filtered = text !== "" || group !== null;
  const liked = group === null && textMatches(likedSongs, text);
  const nothingFound = data !== undefined && items.length === 0 && !playlists.hasNextPage;
  const likedAlone = liked && (playlists.isError || nothingFound);

  return (
    <>
      {likedAlone ? (
        <ListSection label={likedSongs}>
          <LikedSongsRow />
        </ListSection>
      ) : null}
      {likedAlone && filtered && !playlists.isError ? null : (
        <PagedContent
          label="Playlists"
          query={{ ...playlists, data: data === undefined ? undefined : { items } }}
          loadedCount={data?.items.length ?? 0}
          first={liked ? <LikedSongsRow /> : null}
          {...(filtered ? noMatches : noPlaylists)}
        >
          {(playlist) => <PlaylistRow key={playlist.id} playlist={playlist} />}
        </PagedContent>
      )}
    </>
  );
}
