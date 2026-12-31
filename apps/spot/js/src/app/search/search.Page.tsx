import { SearchIcon } from "lucide-react";
import { useSearchParams } from "react-router";

import { EmptyState } from "@forthepeople/ui/components/empty-state";
import { Page } from "@forthepeople/ui/components/page";
import { SearchField } from "@forthepeople/ui/components/search-field";

import { AllResults } from "@/app/search/_components/all-results";
import { useLikedSongs, usePlaylists } from "@/lib/queries/library";

export function SearchPage() {
  const [searchParams, setSearchParams] = useSearchParams();
  const text = (searchParams.get("q") ?? "").trim();
  const liked = useLikedSongs().data;
  const playlists = usePlaylists().data?.items;

  return (
    <Page title="Search">
      <SearchField
        committed={text}
        onCommit={(q) => {
          setSearchParams(q === "" ? {} : { q }, { replace: true, preventScrollReset: true });
        }}
        label="Search Spotify"
        placeholder="Songs, artists, albums, playlists"
      />
      {text === "" ? (
        <EmptyState
          icon={<SearchIcon />}
          title="Find something to play"
          description="Search all of Spotify and your own music at once."
        />
      ) : (
        <AllResults key={text} text={text} liked={liked} playlists={playlists} />
      )}
    </Page>
  );
}
