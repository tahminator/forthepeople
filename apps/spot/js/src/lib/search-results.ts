import type { SearchResults } from "@/lib/spotify/catalog";
import { likedSongsMatching, searchable } from "@/lib/spotify/liked-songs";
import type { LikedSongs } from "@/lib/spotify/liked-songs";
import type { Album, Artist, Playlist, Track } from "@/lib/spotify/models";

const likedLimit = 4;

export type TopResult =
  | { kind: "album"; item: Album }
  | { kind: "artist"; item: Artist }
  | { kind: "track"; item: Track };

export interface OwnMusic {
  liked: LikedSongs | undefined;
  playlists: Playlist[] | undefined;
}

export interface OwnMatches {
  liked: Track[];
  playlists: Playlist[];
}

export function topResult({ artists, albums, tracks }: SearchResults, text: string) {
  const wanted = searchable(text);
  const named = ({ name }: { name: string }) => searchable(name) === wanted;
  const artist = artists.slice(0, 3).find((item) => named(item));
  const track = tracks.slice(0, 3).find((item) => named(item));
  const album = albums.slice(0, 3).find((item) => named(item));
  const candidates: (TopResult | null)[] = [
    artist === undefined ? null : { kind: "artist", item: artist },
    track === undefined ? null : { kind: "track", item: track },
    album === undefined ? null : { kind: "album", item: album },
    tracks[0] === undefined ? null : { kind: "track", item: tracks[0] },
    artists[0] === undefined ? null : { kind: "artist", item: artists[0] },
    albums[0] === undefined ? null : { kind: "album", item: albums[0] },
  ];

  return candidates.find((candidate) => candidate !== null) ?? null;
}

export function textMatches(value: string, text: string): boolean {
  const found = searchable(value);

  return searchable(text)
    .split(" ")
    .every((word) => found.includes(word));
}

export function ownMatches({ liked, playlists }: OwnMusic, text: string): OwnMatches {
  return {
    liked: liked === undefined ? [] : likedSongsMatching(liked, text, likedLimit),
    playlists: (playlists ?? []).filter(({ name }) => textMatches(name, text)),
  };
}

export function ownFirst(own: Playlist[], found: Playlist[]): Playlist[] {
  const ids = new Set(own.map(({ id }) => id));

  return [...own, ...found.filter(({ id }) => !ids.has(id))];
}
