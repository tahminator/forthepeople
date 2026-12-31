import { SearchXIcon } from "lucide-react";

import { EmptyState } from "@forthepeople/ui/components/empty-state";

import { TrackList } from "@/app/_components/music/track-list";
import { LikedMatches } from "@/app/search/_components/liked-matches";
import { ResultShelves } from "@/app/search/_components/result-shelves";
import { SeeAllLink } from "@/app/search/_components/see-all-link";
import { TopResultSection } from "@/app/search/_components/top-result";
import { ownFirst, topResult } from "@/lib/search-results";
import type { OwnMatches } from "@/lib/search-results";
import type { SearchResults } from "@/lib/spotify/catalog";

const shownSongs = 5;

interface FoundProps {
  text: string;
  own: OwnMatches;
  results: SearchResults;
}

export function FoundResults({ text, results, own }: FoundProps) {
  const top = topResult(results, text);
  const songs = results.tracks.filter(({ uri }) => uri !== top?.item.uri).slice(0, shownSongs);
  const shown = { ...results, playlists: ownFirst(own.playlists, results.playlists) };

  if (top === null && own.liked.length === 0 && shown.playlists.length === 0) {
    return (
      <EmptyState
        icon={<SearchXIcon />}
        title="No results"
        description="Check the spelling or try fewer words."
      />
    );
  }

  return (
    <>
      {top === null ? null : <TopResultSection top={top} />}
      {songs.length === 0 ? null : (
        <TrackList
          label="Songs"
          header={
            <span className="flex items-baseline justify-between gap-3">
              Songs
              <SeeAllLink kind="songs" text={text} />
            </span>
          }
          entries={songs.map((track, position) => ({ position, track }))}
        />
      )}
      <LikedMatches tracks={own.liked} />
      <ResultShelves text={text} results={shown} />
    </>
  );
}
