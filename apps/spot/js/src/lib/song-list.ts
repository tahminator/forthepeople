import type { ListFilter } from "@/lib/hooks/use-list-filter";
import { textMatches } from "@/lib/search-results";
import { artistNames } from "@/lib/spotify/models";
import type { TrackEntry } from "@/lib/spotify/models";

export type SongOrder = "added" | "album" | "artist" | "length" | "original" | "title";

export interface SongOrderOption {
  value: SongOrder;
  label: string;
}

type Compare = (left: TrackEntry, right: TrackEntry) => number;

const collator = new Intl.Collator(undefined, { sensitivity: "base", numeric: true });

const artists = ({ track }: TrackEntry) => artistNames(track.artists);
const album = ({ track }: TrackEntry) => track.album?.name ?? "";

const compareBy: Record<Exclude<SongOrder, "original">, Compare> = {
  added: (left, right) => (right.addedAt ?? "").localeCompare(left.addedAt ?? ""),
  title: (left, right) => collator.compare(left.track.name, right.track.name),
  artist: (left, right) =>
    collator.compare(artists(left), artists(right)) || collator.compare(album(left), album(right)),
  album: (left, right) => collator.compare(album(left), album(right)),
  length: (left, right) => left.track.durationMs - right.track.durationMs,
};

const title: SongOrderOption = { value: "title", label: "Title" };
const artist: SongOrderOption = { value: "artist", label: "Artist" };
const byAlbum: SongOrderOption = { value: "album", label: "Album" };
const length: SongOrderOption = { value: "length", label: "Length" };

export const songOrders = {
  playlist: [
    { value: "original", label: "Playlist order" },
    { value: "added", label: "Recently added" },
    title,
    artist,
    byAlbum,
    length,
  ],
  liked: [{ value: "original", label: "Recently added" }, title, artist, byAlbum, length],
  album: [{ value: "original", label: "Album order" }, title, length],
  artist: [{ value: "original", label: "Recently added" }, title, byAlbum, length],
} satisfies Record<string, SongOrderOption[]>;

export function isNarrowed({ text, order }: ListFilter): boolean {
  return text !== "" || order !== "original";
}

interface ArrangedSongs {
  shown: TrackEntry[];
  queue: TrackEntry[];
}

export function arrangeSongs(songs: TrackEntry[], { text, order }: ListFilter): ArrangedSongs {
  const queue = order === "original" ? songs : songs.toSorted(compareBy[order]);
  const shown =
    text === ""
      ? queue
      : queue.filter(({ track }) =>
          textMatches(
            `${track.name} ${artistNames(track.artists)} ${track.album?.name ?? ""}`,
            text,
          ),
        );

  return { shown, queue };
}
