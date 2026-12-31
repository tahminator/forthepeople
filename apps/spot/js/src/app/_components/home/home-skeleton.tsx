import { Page } from "@forthepeople/ui/components/page";

import { topSongsShown } from "@/app/_components/home/top-songs";
import { RowsSkeleton } from "@/app/_components/music/rows-skeleton";
import { ShelfSkeleton } from "@/app/_components/music/shelf";

export function HomeSkeleton() {
  return (
    <Page title="Home">
      <ShelfSkeleton header="Recently played" />
      <ShelfSkeleton header="Your playlists" />
      <RowsSkeleton rows={topSongsShown} header="Your top songs" />
      <ShelfSkeleton header="Your top artists" round />
    </Page>
  );
}
