import { ListSection } from "@forthepeople/ui/components/list-section";
import { Skeleton } from "@forthepeople/ui/components/ui/skeleton";

import { MediaRow } from "@/app/_components/music/media-row";
import { countLabel } from "@/lib/format";
import { useLikedSongs } from "@/lib/queries/library";
import { likedSongsBy } from "@/lib/spotify/liked-songs";
import type { Artist } from "@/lib/spotify/models";

function CountText({ artist }: { artist: Artist }) {
  const { data: count, isError } = useLikedSongs((songs) => likedSongsBy(songs, artist.id).length);

  if (count === undefined) {
    return isError ? (
      "Couldn’t load your liked songs"
    ) : (
      <Skeleton className="inline-block h-3 w-24 align-middle" />
    );
  }

  return count === 0 ? "None yet" : countLabel(count, "song");
}

export function LikedSongsRow({ artist }: { artist: Artist }) {
  return (
    <ListSection label="Liked Songs">
      <MediaRow
        to={`/artists/${artist.id}/songs`}
        title="Liked Songs"
        subtitle={<CountText artist={artist} />}
        artwork={null}
        kind="liked"
        backLabel={artist.name}
      />
    </ListSection>
  );
}
