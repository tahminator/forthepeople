import { RowsSkeleton } from "@/app/_components/music/rows-skeleton";
import { TrackList } from "@/app/_components/music/track-list";
import { useTopTracks } from "@/lib/queries/catalog";

const shown = 5;

export function TopSongs() {
  const { data, isPending } = useTopTracks();

  if (isPending) {
    return <RowsSkeleton rows={shown} header="Your top songs" />;
  }

  if (data === undefined || data.length === 0) {
    return null;
  }

  return (
    <TrackList
      header="Your top songs"
      label="Your top songs"
      entries={data.slice(0, shown).map((track, position) => ({ position, track }))}
    />
  );
}
