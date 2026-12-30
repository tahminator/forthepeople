import { CollectionHeader, PlayButtons } from "@/app/_components/music/collection-header";
import { LikeButton } from "@/app/_components/music/like-button";
import { player } from "@/lib/player/player";
import type { Artist } from "@/lib/spotify/models";

export function ArtistHeader({ artist }: { artist: Artist }) {
  return (
    <CollectionHeader
      title={artist.name}
      subtitle="Artist"
      artwork={artist.artwork.large}
      kind="artist"
      action={<LikeButton uri={artist.uri} noun="artist" />}
    >
      <PlayButtons
        contextUri={artist.uri}
        onPlay={() => {
          void player.play({ contextUri: artist.uri });
        }}
      />
    </CollectionHeader>
  );
}
