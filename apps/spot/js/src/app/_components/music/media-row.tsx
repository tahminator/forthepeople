import type { ReactNode } from "react";
import { useLocation } from "react-router";

import { ListLinkRow } from "@forthepeople/ui/components/list-section";
import { useShell } from "@forthepeople/ui/lib/hooks/use-shell";

import { Artwork } from "@/app/_components/music/artwork";
import { countLabel } from "@/lib/format";
import { artistNames } from "@/lib/spotify/models";
import type { Album, Artist, Playlist } from "@/lib/spotify/models";

interface MediaRowProps {
  to: string;
  title: string;
  subtitle?: ReactNode;
  artwork: string | null;
  kind: "album" | "artist" | "liked" | "playlist";
  backLabel?: string;
}

export function MediaRow({ to, title, subtitle, artwork, kind, backLabel }: MediaRowProps) {
  const { titleFor } = useShell();
  const location = useLocation();

  return (
    <ListLinkRow
      to={to}
      state={{ backLabel: backLabel ?? titleFor(location.pathname), title }}
      preventScrollReset
      leading={<Artwork src={artwork} kind={kind} className="size-12" />}
      title={title}
      subtitle={subtitle}
      chevron
    />
  );
}

export function PlaylistRow({ playlist }: { playlist: Playlist }) {
  const { id, name, artwork, ownerName, totalTracks } = playlist;

  return (
    <MediaRow
      to={`/playlists/${id}`}
      title={name}
      subtitle={
        totalTracks === null ? ownerName : `${ownerName} · ${countLabel(totalTracks, "song")}`
      }
      artwork={artwork.small}
      kind="playlist"
    />
  );
}

export function AlbumRow({ album }: { album: Album }) {
  return (
    <MediaRow
      to={`/albums/${album.id}`}
      title={album.name}
      subtitle={[artistNames(album.artists), album.year].filter((text) => text !== "").join(" · ")}
      artwork={album.artwork.small}
      kind="album"
    />
  );
}

export function ArtistRow({ artist }: { artist: Artist }) {
  return (
    <MediaRow
      to={`/artists/${artist.id}`}
      title={artist.name}
      artwork={artist.artwork.small}
      kind="artist"
    />
  );
}
