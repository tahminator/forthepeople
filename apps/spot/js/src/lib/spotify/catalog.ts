import { z } from "zod";

import {
  albumSchema,
  artistSchema,
  pageSchema,
  playlistSchema,
  trackSchema,
} from "@/lib/spotify/models";
import type { Album, Artist, Page, Playlist, Track, TrackEntry } from "@/lib/spotify/models";
import { spotifyGet, spotifySend } from "@/lib/spotify/request";

const pageSize = 50;
const smallPageSize = 10;
const topLimit = 20;

interface PageRequest {
  offset: number;
  signal: AbortSignal;
}

type ParsedPage<Item> = Page<{ position: number; value: Item }>;

const albumPage = pageSchema(albumSchema);
const artistPage = pageSchema(artistSchema);
const playlistPage = pageSchema(playlistSchema);
const trackPage = pageSchema(trackSchema);
const savedTrackPage = pageSchema(z.object({ track: trackSchema }));
const savedAlbumPage = pageSchema(z.object({ album: albumSchema }));
const playlistItemPage = pageSchema(
  z.object({
    added_at: z.string().nullish(),
    item: trackSchema.nullish(),
    track: trackSchema.nullish(),
  }),
);
const cursorSchema = z.object({ after: z.string().nullish() }).nullish();
const followedPage = z.object({ items: z.array(artistSchema), cursors: cursorSchema });
const followedArtists = z.object({ artists: followedPage });
const contextSchema = z.object({ uri: z.string() }).nullish();
const recentPlay = z.object({ track: trackSchema, played_at: z.string(), context: contextSchema });
const recentPage = z.object({ items: z.array(recentPlay) });

function plain<Item>({ items, ...page }: ParsedPage<Item>): Page<Item> {
  return { ...page, items: items.map(({ value }) => value) };
}

export async function getPlaylists({ offset, signal }: PageRequest): Promise<Page<Playlist>> {
  return plain(
    await spotifyGet(playlistPage, "/me/playlists", { query: { limit: pageSize, offset }, signal }),
  );
}

export function getPlaylist(id: string, signal?: AbortSignal): Promise<Playlist> {
  return spotifyGet(playlistSchema, `/playlists/${id}`, { signal });
}

export async function getPlaylistTracks(
  id: string,
  { offset, signal }: PageRequest,
): Promise<Page<TrackEntry>> {
  const { items, ...page } = await spotifyGet(playlistItemPage, `/playlists/${id}/items`, {
    query: { limit: pageSize, offset },
    signal,
  });

  return {
    ...page,
    items: items.flatMap(({ position, value }) => {
      const track = value.item ?? value.track ?? null;

      return track === null ? [] : [{ position, track, addedAt: value.added_at ?? null }];
    }),
  };
}

export async function getSavedTracks({ offset, signal }: PageRequest): Promise<Page<TrackEntry>> {
  const { items, ...page } = await spotifyGet(savedTrackPage, "/me/tracks", {
    query: { limit: pageSize, offset },
    signal,
  });

  return { ...page, items: items.map(({ position, value }) => ({ position, track: value.track })) };
}

export async function getSavedAlbums({ offset, signal }: PageRequest): Promise<Page<Album>> {
  const { items, ...page } = await spotifyGet(savedAlbumPage, "/me/albums", {
    query: { limit: pageSize, offset },
    signal,
  });

  return { ...page, items: items.map(({ value }) => value.album) };
}

export async function getFollowedArtists(after: string | null, signal: AbortSignal) {
  const { artists } = await spotifyGet(followedArtists, "/me/following", {
    query: { type: "artist", limit: pageSize, after: after ?? undefined },
    signal,
  });

  return { items: artists.items, after: artists.cursors?.after ?? null };
}

export function getAlbum(id: string, signal: AbortSignal): Promise<Album> {
  return spotifyGet(albumSchema, `/albums/${id}`, { signal });
}

export async function getAlbumTracks(
  id: string,
  { offset, signal }: PageRequest,
): Promise<Page<TrackEntry>> {
  const { items, ...page } = await spotifyGet(trackPage, `/albums/${id}/tracks`, {
    query: { limit: pageSize, offset },
    signal,
  });

  return { ...page, items: items.map(({ position, value }) => ({ position, track: value })) };
}

export function getArtist(id: string, signal: AbortSignal): Promise<Artist> {
  return spotifyGet(artistSchema, `/artists/${id}`, { signal });
}

export async function getArtistAlbums(
  id: string,
  { offset, signal }: PageRequest,
): Promise<Page<Album>> {
  return plain(
    await spotifyGet(albumPage, `/artists/${id}/albums`, {
      query: { include_groups: "album,single", limit: smallPageSize, offset },
      signal,
    }),
  );
}

export interface HistoryEntry {
  track: Track;
  playedAt: number;
  contextUri: string | null;
}

export async function getHistory(signal: AbortSignal): Promise<HistoryEntry[]> {
  const { items } = await spotifyGet(recentPage, "/me/player/recently-played", {
    query: { limit: pageSize },
    signal,
  });

  return items.map(({ track, played_at: playedAt, context }) => ({
    track,
    playedAt: Date.parse(playedAt),
    contextUri: context?.uri ?? null,
  }));
}

export async function getTopTracks(signal: AbortSignal): Promise<Track[]> {
  const page = await spotifyGet(trackPage, "/me/top/tracks", {
    query: { limit: topLimit, time_range: "short_term" },
    signal,
  });

  return plain(page).items;
}

export async function getTopArtists(signal: AbortSignal): Promise<Artist[]> {
  const page = await spotifyGet(artistPage, "/me/top/artists", {
    query: { limit: topLimit, time_range: "short_term" },
    signal,
  });

  return plain(page).items;
}

interface SearchRequest extends PageRequest {
  text: string;
}

const searchSchema = z.object({
  tracks: trackPage.optional(),
  artists: artistPage.optional(),
  albums: albumPage.optional(),
  playlists: playlistPage.optional(),
});

function search(type: string, { text, offset, signal }: SearchRequest) {
  return spotifyGet(searchSchema, "/search", {
    query: { q: text, type, limit: smallPageSize, offset },
    signal,
  });
}

const emptyPage = { items: [], total: 0, nextOffset: null };

export interface SearchResults {
  tracks: Track[];
  artists: Artist[];
  albums: Album[];
  playlists: Playlist[];
}

export async function searchAll(text: string, signal: AbortSignal): Promise<SearchResults> {
  const found = await search("track,artist,album,playlist", { text, offset: 0, signal });

  return {
    tracks: plain(found.tracks ?? emptyPage).items,
    artists: plain(found.artists ?? emptyPage).items,
    albums: plain(found.albums ?? emptyPage).items,
    playlists: plain(found.playlists ?? emptyPage).items,
  };
}

export async function searchTracks(request: SearchRequest): Promise<Page<Track>> {
  const { tracks } = await search("track", request);

  return plain(tracks ?? emptyPage);
}

export async function searchArtists(request: SearchRequest): Promise<Page<Artist>> {
  const { artists } = await search("artist", request);

  return plain(artists ?? emptyPage);
}

export async function searchAlbums(request: SearchRequest): Promise<Page<Album>> {
  const { albums } = await search("album", request);

  return plain(albums ?? emptyPage);
}

export async function searchPlaylists(request: SearchRequest): Promise<Page<Playlist>> {
  const { playlists } = await search("playlist", request);

  return plain(playlists ?? emptyPage);
}

export async function isSaved(uri: string, signal: AbortSignal): Promise<boolean> {
  const [saved] = await spotifyGet(z.array(z.boolean()), "/me/library/contains", {
    query: { uris: uri },
    signal,
  });

  return saved ?? false;
}

export function setSaved(uri: string, saved: boolean): Promise<void> {
  return spotifySend("/me/library", { method: saved ? "PUT" : "DELETE", query: { uris: uri } });
}

export function addToPlaylist(playlistId: string, uri: string): Promise<void> {
  return spotifySend(`/playlists/${playlistId}/items`, { method: "POST", body: { uris: [uri] } });
}
