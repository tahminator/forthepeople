import { Disc3Icon } from "lucide-react";

import { AlbumRow } from "@/app/_components/music/media-row";
import { PagedContent } from "@/app/_components/music/paged-content";
import { useArtistAlbums } from "@/lib/queries/catalog";

export function ArtistAlbums({ id }: { id: string }) {
  return (
    <PagedContent
      label="Albums"
      header="Albums and singles"
      query={useArtistAlbums(id)}
      icon={<Disc3Icon />}
      emptyTitle="No albums"
      emptyDescription="Spotify has nothing listed for this artist."
    >
      {(album) => <AlbumRow key={album.id} album={album} />}
    </PagedContent>
  );
}
