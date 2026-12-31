import { z } from "zod";

const smallArtworkWidth = 200;

export interface Artwork {
  small: string | null;
  large: string | null;
}

const imagesSchema = z
  .array(z.object({ url: z.string(), width: z.number().nullish() }))
  .nullish()
  .transform((images): Artwork => {
    const sorted = [...(images ?? [])].toSorted(
      (left, right) => (left.width ?? 0) - (right.width ?? 0),
    );
    const small = sorted.find(({ width }) => (width ?? 0) >= smallArtworkWidth);
    const large = sorted.at(-1);

    return { small: small?.url ?? large?.url ?? null, large: large?.url ?? null };
  });

export const artistRefSchema = z
  .object({ id: z.string().nullish(), name: z.string() })
  .transform(({ id, name }) => ({ id: id ?? null, name }));

const albumRefSchema = z
  .object({ id: z.string().nullish(), name: z.string(), images: imagesSchema })
  .transform(({ id, name, images }) => ({ id: id ?? null, name, artwork: images }));

export const trackSchema = z
  .object({
    id: z.string().nullish(),
    uri: z.string(),
    name: z.string(),
    duration_ms: z.number(),
    explicit: z.boolean().nullish(),
    is_playable: z.boolean().nullish(),
    is_local: z.boolean().nullish(),
    artists: z.array(artistRefSchema).nullish(),
    album: albumRefSchema.nullish(),
  })
  .transform((track) => ({
    id: track.id ?? null,
    uri: track.uri,
    name: track.name,
    durationMs: track.duration_ms,
    explicit: track.explicit === true,
    playable: track.is_playable !== false && track.is_local !== true,
    artists: track.artists ?? [],
    album: track.album ?? null,
  }));

export const albumSchema = z
  .object({
    id: z.string(),
    uri: z.string(),
    name: z.string(),
    images: imagesSchema,
    artists: z.array(artistRefSchema),
    album_type: z.string().nullish(),
    release_date: z.string().nullish(),
    total_tracks: z.number().nullish(),
  })
  .transform((album) => ({
    id: album.id,
    uri: album.uri,
    name: album.name,
    artwork: album.images,
    artists: album.artists,
    type: album.album_type ?? "album",
    year: album.release_date?.slice(0, 4) ?? "",
    totalTracks: album.total_tracks ?? 0,
  }));

export const artistSchema = z
  .object({ id: z.string(), uri: z.string(), name: z.string(), images: imagesSchema })
  .transform(({ images, ...artist }) => ({ ...artist, artwork: images }));

export const playlistSchema = z
  .object({
    id: z.string(),
    uri: z.string(),
    name: z.string(),
    description: z.string().nullish(),
    images: imagesSchema,
    collaborative: z.boolean().nullish(),
    owner: z.object({ id: z.string(), display_name: z.string().nullish() }),
    items: z.object({ total: z.number() }).nullish(),
    tracks: z.object({ total: z.number() }).nullish(),
  })
  .transform((playlist) => ({
    id: playlist.id,
    uri: playlist.uri,
    name: playlist.name,
    description: playlist.description ?? "",
    artwork: playlist.images,
    collaborative: playlist.collaborative === true,
    ownerId: playlist.owner.id,
    ownerName: playlist.owner.display_name ?? playlist.owner.id,
    totalTracks: playlist.items?.total ?? playlist.tracks?.total ?? null,
  }));

export type ArtistRef = z.output<typeof artistRefSchema>;

export type Track = z.output<typeof trackSchema>;

export type Album = z.output<typeof albumSchema>;

export type Artist = z.output<typeof artistSchema>;

export type Playlist = z.output<typeof playlistSchema>;

export interface TrackEntry {
  position: number;
  track: Track;
  addedAt?: string | null;
}

export interface Page<Item> {
  items: Item[];
  total: number;
  nextOffset: number | null;
}

export function pageSchema<Item extends z.ZodType>(item: Item) {
  return z
    .object({
      items: z.array(item.nullable()),
      total: z.number().nullish(),
      next: z.string().nullish(),
      offset: z.number().nullish(),
    })
    .transform(({ items, total, next, offset }) => {
      const start = offset ?? 0;

      return {
        items: items.flatMap((value, index) =>
          value === null ? [] : [{ position: start + index, value }],
        ),
        total: total ?? items.length,
        nextOffset: typeof next === "string" ? start + items.length : null,
      };
    });
}

export function artistNames(artists: ArtistRef[]): string {
  return artists.map(({ name }) => name).join(", ");
}

const playlistUri = /^spotify:(?:user:[^:]+:)?playlist:(?<id>[^:]+)$/u;

export function playlistIdFromUri(uri: string): string | null {
  return playlistUri.exec(uri)?.groups?.["id"] ?? null;
}

export function idFromUri(uri: string): string | null {
  return uri.split(":").at(2) ?? null;
}
