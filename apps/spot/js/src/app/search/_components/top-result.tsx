import { ListSection } from "@forthepeople/ui/components/list-section";

import { MediaRow } from "@/app/_components/music/media-row";
import { TrackList } from "@/app/_components/music/track-list";
import type { TopResult } from "@/lib/search-results";
import { artistNames } from "@/lib/spotify/models";

const header = "Top result";

export function TopResultSection({ top }: { top: TopResult }) {
  if (top.kind === "track") {
    return (
      <div className="[&_li]:min-h-16">
        <TrackList label={header} header={header} entries={[{ position: 0, track: top.item }]} />
      </div>
    );
  }

  return (
    <ListSection label={header} header={header}>
      <MediaRow
        to={`/${top.kind}s/${top.item.id}`}
        title={top.item.name}
        subtitle={top.kind === "artist" ? "Artist" : `Album · ${artistNames(top.item.artists)}`}
        artwork={top.item.artwork.small}
        kind={top.kind}
      />
    </ListSection>
  );
}
