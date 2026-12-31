import { getSavedTracks } from "@/lib/spotify/catalog";
import { loadEveryPage } from "@/lib/spotify/every-page";
import type { Page, Track, TrackEntry } from "@/lib/spotify/models";

export interface LikedSongs {
  total: number;
  tracks: Track[];
}

function tracksOf({ items }: Page<TrackEntry>): Track[] {
  return items.map(({ track }) => track);
}

function sameSongs(left: Track[], right: Track[]): boolean {
  return left.length === right.length && left.every(({ uri }, index) => uri === right[index]?.uri);
}

function addNewSongs(known: LikedSongs, first: Page<TrackEntry>): LikedSongs | null {
  const added = first.total - known.total;
  const latest = tracksOf(first);

  if (added < 0 || added >= latest.length) {
    return null;
  }

  const tracks = [...latest.slice(0, added), ...known.tracks];

  return sameSongs(latest, tracks.slice(0, latest.length)) ? { total: first.total, tracks } : null;
}

export async function getLikedSongs(
  known: LikedSongs | undefined,
  signal: AbortSignal,
): Promise<LikedSongs> {
  const first = await getSavedTracks({ offset: 0, signal });
  const updated = known === undefined ? null : addNewSongs(known, first);

  if (updated !== null) {
    return updated;
  }

  const songs = await loadEveryPage({ load: getSavedTracks, signal, first });

  return { total: first.total, tracks: songs.map(({ track }) => track) };
}

export function songEntries({ tracks }: LikedSongs): TrackEntry[] {
  return tracks.map((track, position) => ({ position, track }));
}

export function likedSongsBy({ tracks }: LikedSongs, artistId: string): Track[] {
  return tracks.filter(({ artists }) => artists.some(({ id }) => id === artistId));
}

export function likedSongsMatching({ tracks }: LikedSongs, text: string, limit: number): Track[] {
  const words = searchable(text).split(" ");
  const found: Track[] = [];

  for (const track of tracks) {
    const names = searchable(
      [track.name, track.album?.name ?? "", ...track.artists.map(({ name }) => name)].join(" "),
    );

    if (words.every((word) => names.includes(word))) {
      found.push(track);
    }

    if (found.length === limit) {
      break;
    }
  }

  return found;
}

export function searchable(text: string): string {
  return text
    .normalize("NFD")
    .replaceAll(/\p{Diacritic}/gu, "")
    .toLowerCase()
    .trim()
    .replaceAll(/\s+/gu, " ");
}
