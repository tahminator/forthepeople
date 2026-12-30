import { Fragment } from "react";
import { Link } from "react-router";

import { CollectionHeader, PlayButtons } from "@/app/_components/music/collection-header";
import { LikeButton } from "@/app/_components/music/like-button";
import { countLabel } from "@/lib/format";
import { player } from "@/lib/player/player";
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

export function AlbumHeader({ album }: { album: Album }) {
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
      <PlayButtons
        contextUri={album.uri}
        onPlay={() => {
          void player.play({ contextUri: album.uri });
        }}
      />
    </CollectionHeader>
  );
}
