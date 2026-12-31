import { Fragment } from "react";
import { Link } from "react-router";

import { CollectionHeader } from "@/app/_components/music/collection-header";
import { ContextPlayButtons } from "@/app/_components/music/context-play-buttons";
import { LikeButton } from "@/app/_components/music/like-button";
import { countLabel } from "@/lib/format";
import type { SongList } from "@/lib/queries/song-lists";
import type { Album } from "@/lib/spotify/models";

const typeLabels: Partial<Record<string, string>> = {
  album: "Album",
  single: "Single",
  compilation: "Compilation",
};

function AlbumArtists({ album }: { album: Album }) {
  return album.artists.map(({ id, name }, index) => (
    <Fragment key={id ?? name}>
      {index === 0 ? null : ", "}
      {id === null ? (
        name
      ) : (
        <Link
          to={`/artists/${id}`}
          state={{ backLabel: "Album", title: name }}
          className="rounded-md text-primary outline-none focus-visible:ring-4 focus-visible:ring-ring/35"
        >
          {name}
        </Link>
      )}
    </Fragment>
  ));
}

interface AlbumHeaderProps {
  album: Album;
  list: SongList;
}

export function AlbumHeader({ album, list }: AlbumHeaderProps) {
  return (
    <CollectionHeader
      title={album.name}
      subtitle={<AlbumArtists album={album} />}
      details={[
        typeLabels[album.type] ?? "Album",
        album.year,
        countLabel(album.totalTracks, "song"),
      ]
        .filter((text) => text !== "")
        .join(" · ")}
      artwork={album.artwork.large}
      kind="album"
      action={<LikeButton uri={album.uri} noun="album" />}
    >
      <ContextPlayButtons contextUri={album.uri} list={list} />
    </CollectionHeader>
  );
}
