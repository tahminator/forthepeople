import { useState } from "react";

import { QueryContent } from "@forthepeople/ui/components/query-content";

import { RowsSkeleton } from "@/app/_components/music/rows-skeleton";
import { ShelfSkeleton } from "@/app/_components/music/shelf";
import { FoundResults } from "@/app/search/_components/found-results";
import { LikedMatches } from "@/app/search/_components/liked-matches";
import { useSearchAll } from "@/lib/queries/search";
import { ownMatches } from "@/lib/search-results";
import type { OwnMatches, OwnMusic } from "@/lib/search-results";

function ResultsSkeleton({ own }: { own: OwnMatches }) {
  return (
    <>
      <RowsSkeleton rows={1} header="Top result" leading="media" />
      <RowsSkeleton rows={5} header="Songs" />
      <LikedMatches tracks={own.liked} />
      <ShelfSkeleton header="Artists" round />
    </>
  );
}

export function AllResults({ text, liked, playlists }: OwnMusic & { text: string }) {
  const [own] = useState(() => ownMatches({ liked, playlists }, text));

  return (
    <QueryContent
      query={useSearchAll(text)}
      skeleton={<ResultsSkeleton own={own} />}
      errorTitle="Couldn’t search Spotify"
    >
      {(results) => <FoundResults text={text} results={results} own={own} />}
    </QueryContent>
  );
}
