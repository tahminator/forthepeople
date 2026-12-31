import { getSavedTracks } from "@/lib/spotify/catalog";
import type { Page, Track, TrackEntry } from "@/lib/spotify/models";

const requestsAtOnce = 4;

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

  const size = first.nextOffset ?? first.total;
  const offsets =
    size === 0
      ? []
      : Array.from(
          { length: Math.ceil(first.total / size) - 1 },
          (_value, index) => (index + 1) * size,
        );
  const pages = new Map([[0, first]]);
  const loadNext = async (): Promise<void> => {
    const offset = offsets.shift();

    if (offset !== undefined) {
      pages.set(offset, await getSavedTracks({ offset, signal }));
      await loadNext();
    }
  };

  await Promise.all(Array.from({ length: requestsAtOnce }, loadNext));

  return {
    total: first.total,
    tracks: [...pages]
      .toSorted(([left], [right]) => left - right)
      .flatMap(([, page]) => tracksOf(page)),
  };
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
