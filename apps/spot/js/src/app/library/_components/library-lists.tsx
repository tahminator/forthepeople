import { Disc3Icon, UserRoundIcon } from "lucide-react";

import { AlbumRow, ArtistRow } from "@/app/_components/music/media-row";
import { PagedContent } from "@/app/_components/music/paged-content";
import { useFollowedArtists, useSavedAlbums } from "@/lib/queries/library";

export function AlbumList() {
  return (
    <PagedContent
      label="Albums"
      query={useSavedAlbums()}
      icon={<Disc3Icon />}
      emptyTitle="No saved albums"
      emptyDescription="Tap the heart on an album to keep it here."
    >
      {(album) => <AlbumRow key={album.id} album={album} />}
    </PagedContent>
  );
}

export function ArtistList() {
  return (
    <PagedContent
      label="Artists"
      query={useFollowedArtists()}
      icon={<UserRoundIcon />}
      emptyTitle="No artists yet"
      emptyDescription="Tap the heart on an artist to follow them."
    >
      {(artist) => <ArtistRow key={artist.id} artist={artist} />}
    </PagedContent>
  );
}
