import { useEveryArtistAlbum } from "@/lib/queries/catalog";
import { useLikedSongs } from "@/lib/queries/library";
import { useSearchTracks } from "@/lib/queries/search";
import { textMatches } from "@/lib/search-results";
import { likedSongsBy } from "@/lib/spotify/liked-songs";
import type { Artist, Track } from "@/lib/spotify/models";

function likedFirst(liked: Track[], found: Track[]): Track[] {
  const uris = new Set(liked.map(({ uri }) => uri));

  return [...liked, ...found.filter(({ uri }) => !uris.has(uri))];
}

export function useArtistMatches({ id, name }: Artist, text: string) {
  const liked = useLikedSongs((songs) => likedSongsBy(songs, id)).data ?? [];
  const found = useSearchTracks(`${text} artist:"${name.replaceAll('"', "")}"`);
  const albums = useEveryArtistAlbum(id);
  const matchingLiked = liked.filter((track) =>
    textMatches(`${track.name} ${track.album?.name ?? ""}`, text),
  );
  const songs = found.data?.items.filter(({ artists }) =>
    artists.some((artist) => artist.id === id),
  );

  return {
    songs: {
      ...found,
      items: songs === undefined ? undefined : likedFirst(matchingLiked, songs),
    },
    albums: {
      ...albums,
      items: albums.data?.filter((album) => textMatches(album.name, text)),
    },
  };
}
