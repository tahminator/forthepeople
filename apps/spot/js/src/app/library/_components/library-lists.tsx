import { Disc3Icon, ListMusicIcon, UserRoundIcon } from "lucide-react";

import { ListSection } from "@forthepeople/ui/components/list-section";

import { AlbumRow, ArtistRow, MediaRow, PlaylistRow } from "@/app/_components/music/media-row";
import { PagedContent } from "@/app/_components/music/paged-content";
import { useFollowedArtists, usePlaylists, useSavedAlbums } from "@/lib/queries/library";

function LikedSongsRow() {
  return (
    <MediaRow
      to="/library/songs"
      title="Liked Songs"
      subtitle="Every song you saved"
      artwork={null}
      kind="liked"
    />
  );
}

export function PlaylistList() {
  const playlists = usePlaylists();
  const alone = playlists.isError || (playlists.data?.items.length === 0 && !playlists.hasNextPage);

  return (
    <>
      {alone ? (
        <ListSection label="Liked Songs">
          <LikedSongsRow />
        </ListSection>
      ) : null}
      <PagedContent
        label="Playlists"
        query={playlists}
        first={
          <>
            <LikedSongsRow />
            <li aria-hidden="true" className="h-0.75 bg-border" />
          </>
        }
        icon={<ListMusicIcon />}
        emptyTitle="No playlists yet"
        emptyDescription="Playlists you make or follow in Spotify show up here."
      >
        {(playlist) => <PlaylistRow key={playlist.id} playlist={playlist} />}
      </PagedContent>
    </>
  );
}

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
