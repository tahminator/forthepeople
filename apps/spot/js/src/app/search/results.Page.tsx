import { Navigate, useParams, useSearchParams } from "react-router";

import { DetailPanel } from "@forthepeople/ui/components/detail-panel";
import { useBackLabel } from "@forthepeople/ui/lib/hooks/use-back-label";

import { MiniPlayerSpace } from "@/app/_components/player/mini-player";
import {
  AlbumResults,
  ArtistResults,
  PlaylistResults,
  SongResults,
} from "@/app/search/_components/results";

const kinds = [
  { value: "songs", title: "Songs", Results: SongResults },
  { value: "artists", title: "Artists", Results: ArtistResults },
  { value: "albums", title: "Albums", Results: AlbumResults },
  { value: "playlists", title: "Playlists", Results: PlaylistResults },
];

export function ResultsPage() {
  const { kind } = useParams();
  const [searchParams] = useSearchParams();
  const backLabel = useBackLabel("Search");
  const text = (searchParams.get("q") ?? "").trim();
  const found = kinds.find(({ value }) => value === kind);

  if (found === undefined || text === "") {
    return <Navigate to="/search" replace />;
  }

  const { title, Results } = found;

  return (
    <DetailPanel
      title={title}
      backLabel={backLabel}
      backTo={{ pathname: "/search", search: searchParams.toString() }}
    >
      <p className="-mt-5 truncate px-1 type-body text-muted-foreground">“{text}”</p>
      <Results text={text} />
      <MiniPlayerSpace />
    </DetailPanel>
  );
}
