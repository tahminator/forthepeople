import { SearchXIcon } from "lucide-react";

import { EmptyState } from "@forthepeople/ui/components/empty-state";

import { AlbumRow, ArtistRow, PlaylistRow } from "@/app/_components/music/media-row";
import { PagedContent } from "@/app/_components/music/paged-content";
import { PagedTracks } from "@/app/_components/music/paged-tracks";
import {
  useSearchAlbums,
  useSearchArtists,
  useSearchPlaylists,
  useSearchTracks,
} from "@/lib/queries/search";

const nothing = {
  icon: <SearchXIcon />,
  emptyTitle: "No results",
  emptyDescription: "Check the spelling or try fewer words.",
};

interface ResultsProps {
  text: string;
}

export function SongResults({ text }: ResultsProps) {
  const query = useSearchTracks(text);
  const data =
    query.data === undefined
      ? undefined
      : { items: query.data.items.map((track, position) => ({ position, track })) };

  return (
    <PagedTracks
      query={{ ...query, data }}
      label="Songs"
      empty={
        <EmptyState
          icon={nothing.icon}
          title={nothing.emptyTitle}
          description={nothing.emptyDescription}
        />
      }
    />
  );
}

export function ArtistResults({ text }: ResultsProps) {
  return (
    <PagedContent label="Artists" query={useSearchArtists(text)} {...nothing}>
      {(artist) => <ArtistRow key={artist.id} artist={artist} />}
    </PagedContent>
  );
}

export function AlbumResults({ text }: ResultsProps) {
  return (
    <PagedContent label="Albums" query={useSearchAlbums(text)} {...nothing}>
      {(album) => <AlbumRow key={album.id} album={album} />}
    </PagedContent>
  );
}

export function PlaylistResults({ text }: ResultsProps) {
  return (
    <PagedContent label="Playlists" query={useSearchPlaylists(text)} {...nothing}>
      {(playlist) => <PlaylistRow key={playlist.id} playlist={playlist} />}
    </PagedContent>
  );
}
