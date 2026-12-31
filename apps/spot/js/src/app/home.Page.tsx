import { Page } from "@forthepeople/ui/components/page";

import { PlaylistShelf, RecentShelf, TopArtistShelf } from "@/app/_components/home/shelves";
import { TopSongs } from "@/app/_components/home/top-songs";

export function HomePage() {
  return (
    <Page title="Home">
      <RecentShelf />
      <PlaylistShelf />
      <TopSongs />
      <TopArtistShelf />
    </Page>
  );
}
