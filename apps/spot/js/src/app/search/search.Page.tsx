import { SearchIcon } from "lucide-react";
import { useSearchParams } from "react-router";

import { EmptyState } from "@forthepeople/ui/components/empty-state";
import { Page } from "@forthepeople/ui/components/page";
import { SearchField } from "@forthepeople/ui/components/search-field";

import { Segments } from "@/app/_components/music/segments";
import {
  AlbumResults,
  ArtistResults,
  PlaylistResults,
  SongResults,
} from "@/app/search/_components/results";

const kinds = [
  { value: "songs", label: "Songs" },
  { value: "artists", label: "Artists" },
  { value: "albums", label: "Albums" },
  { value: "playlists", label: "Playlists" },
] as const;

const results = {
  songs: SongResults,
  artists: ArtistResults,
  albums: AlbumResults,
  playlists: PlaylistResults,
};

export function SearchPage() {
  const [searchParams, setSearchParams] = useSearchParams();
  const text = (searchParams.get("q") ?? "").trim();
  const kind = (kinds.find(({ value }) => value === searchParams.get("in")) ?? kinds[0]).value;
  const Results = results[kind];
  const show = (q: string, next: string) => {
    setSearchParams({ q, in: next }, { replace: true, preventScrollReset: true });
  };

  return (
    <Page title="Search">
      <SearchField
        committed={text}
        onCommit={(value) => {
          show(value, kind);
        }}
        label="Search Spotify"
        placeholder="Songs, artists, albums, playlists"
      />
      <Segments
        label="Search in"
        options={kinds}
        value={kind}
        onChange={(value) => {
          show(text, value);
        }}
      />
      {text === "" ? (
        <EmptyState
          icon={<SearchIcon />}
          title="Find something to play"
          description="Search all of Spotify by name."
        />
      ) : (
        <Results key={text} text={text} />
      )}
    </Page>
  );
}
