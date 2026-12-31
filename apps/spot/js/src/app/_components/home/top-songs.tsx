import { RowsSkeleton } from "@/app/_components/music/rows-skeleton";
import { TrackList } from "@/app/_components/music/track-list";
import { useTopTracks } from "@/lib/queries/catalog";

export const topSongsShown = 5;

export function TopSongs() {
  const { data, isPending } = useTopTracks();

  if (isPending) {
    return <RowsSkeleton rows={topSongsShown} header="Your top songs" />;
  }

  if (data === undefined || data.length === 0) {
    return null;
  }

  return (
    <TrackList
      header="Your top songs"
      label="Your top songs"
      entries={data.slice(0, topSongsShown).map((track, position) => ({ position, track }))}
    />
  );
}
