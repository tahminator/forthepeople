import { PanelPage } from "@forthepeople/ui/components/page";
import { useBackLabel } from "@forthepeople/ui/lib/hooks/use-back-label";

import { CollectionHeaderSkeleton } from "@/app/_components/music/collection-header";
import { MiniPlayerSpace } from "@/app/_components/player/mini-player";
import { ArtistHeader } from "@/app/artists/_components/artist-header";
import { ArtistMusic } from "@/app/artists/_components/artist-music";
import { useRouteId } from "@/lib/hooks/use-route-id";
import { useArtist } from "@/lib/queries/catalog";

export function ArtistPage() {
  const id = useRouteId();
  const query = useArtist(id);

  return (
    <PanelPage
      backLabel={useBackLabel("Home")}
      backTo="/"
      query={query}
      skeleton={<CollectionHeaderSkeleton />}
      errorTitle="Couldn’t load this artist"
    >
      {(artist) => (
        <>
          <ArtistHeader artist={artist} />
          <ArtistMusic artist={artist} />
          <MiniPlayerSpace />
        </>
      )}
    </PanelPage>
  );
}
