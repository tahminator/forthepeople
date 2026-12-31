import { useQuery, useQueryClient } from "@tanstack/react-query";
import type { InfiniteData, QueryClient } from "@tanstack/react-query";

import { problemStatus } from "@forthepeople/ui/lib/errors";

import { spotifyKeys } from "@/lib/queries/keys";
import { usePaged } from "@/lib/queries/paged";
import type { RecentPlay } from "@/lib/recently-played";
import {
  getAlbum,
  getAlbumTracks,
  getArtist,
  getArtistAlbums,
  getPlaylist,
  getPlaylistTracks,
  getHistory,
  getTopArtists,
  getTopTracks,
} from "@/lib/spotify/catalog";
import { loadEveryPage } from "@/lib/spotify/every-page";
import { playlistIdFromUri } from "@/lib/spotify/models";
import type { Album, Artist, Playlist } from "@/lib/spotify/models";

const catalogStaleMs = 60 * 60_000;
const homeStaleMs = 5 * 60_000;

type ListedPages<Item> = InfiniteData<{ items: Item[] }>;

function findListed<Item extends { id: string }>(
  list: ListedPages<Item> | undefined,
  id: string,
): Item | undefined {
  return list?.pages.flatMap(({ items }) => items).find((item) => item.id === id);
}

export function usePlaylist(id: string) {
  const queryClient = useQueryClient();

  return useQuery({
    queryKey: spotifyKeys.playlist(id),
    queryFn: ({ signal }) => getPlaylist(id, signal),
    placeholderData: () =>
      findListed(queryClient.getQueryData<ListedPages<Playlist>>(spotifyKeys.playlists), id),
    staleTime: 60_000,
  });
}

export function usePlaylistTracks(id: string) {
  return usePaged({
    queryKey: spotifyKeys.playlistTracks(id),
    load: (request) => getPlaylistTracks(id, request),
  });
}

export function useEveryPlaylistTrack(id: string, enabled: boolean) {
  return useQuery({
    queryKey: spotifyKeys.everyPlaylistTrack(id),
    queryFn: ({ signal }) =>
      loadEveryPage({ load: (request) => getPlaylistTracks(id, request), signal }),
    enabled,
    staleTime: 5 * 60_000,
    refetchOnWindowFocus: false,
  });
}

export function useAlbum(id: string) {
  const queryClient = useQueryClient();

  return useQuery({
    queryKey: spotifyKeys.album(id),
    queryFn: ({ signal }) => getAlbum(id, signal),
    placeholderData: () =>
      findListed(queryClient.getQueryData<ListedPages<Album>>(spotifyKeys.savedAlbums), id),
    staleTime: catalogStaleMs,
    gcTime: catalogStaleMs,
  });
}

export function useAlbumTracks(id: string) {
  return usePaged({
    queryKey: spotifyKeys.albumTracks(id),
    load: (request) => getAlbumTracks(id, request),
    staleTime: catalogStaleMs,
    gcTime: catalogStaleMs,
  });
}

export function useEveryAlbumTrack(id: string, enabled: boolean) {
  return useQuery({
    queryKey: spotifyKeys.everyAlbumTrack(id),
    queryFn: ({ signal }) =>
      loadEveryPage({ load: (request) => getAlbumTracks(id, request), signal }),
    enabled,
    staleTime: catalogStaleMs,
    refetchOnWindowFocus: false,
  });
}

export function useArtist(id: string) {
  const queryClient = useQueryClient();

  return useQuery({
    queryKey: spotifyKeys.artist(id),
    queryFn: ({ signal }) => getArtist(id, signal),
    placeholderData: () =>
      findListed(queryClient.getQueryData<ListedPages<Artist>>(spotifyKeys.followedArtists), id),
    staleTime: catalogStaleMs,
    gcTime: catalogStaleMs,
  });
}

export function useArtistAlbums(id: string) {
  return usePaged({
    queryKey: spotifyKeys.artistAlbums(id),
    load: (request) => getArtistAlbums(id, request),
    staleTime: catalogStaleMs,
    gcTime: catalogStaleMs,
  });
}

export function useEveryArtistAlbum(id: string) {
  return useQuery({
    queryKey: spotifyKeys.everyArtistAlbum(id),
    queryFn: ({ signal }) =>
      loadEveryPage({ load: (request) => getArtistAlbums(id, request), signal }),
    staleTime: catalogStaleMs,
    refetchOnWindowFocus: false,
  });
}

async function findPlaylist(id: string): Promise<Playlist | null> {
  try {
    return await getPlaylist(id);
  } catch (error) {
    if (problemStatus(error) === 403 || problemStatus(error) === 404) {
      return null;
    }

    throw error;
  }
}

function recentPlaylist(queryClient: QueryClient, id: string): Promise<Playlist | null> {
  const listed = findListed(
    queryClient.getQueryData<ListedPages<Playlist>>(spotifyKeys.playlists),
    id,
  );

  if (listed !== undefined) {
    return Promise.resolve(listed);
  }

  return queryClient
    .query({
      queryKey: spotifyKeys.recentPlaylist(id),
      queryFn: () => findPlaylist(id),
      staleTime: catalogStaleMs,
      gcTime: catalogStaleMs,
    })
    .catch(() => null);
}

async function loadRecentPlays(
  queryClient: QueryClient,
  signal: AbortSignal,
): Promise<RecentPlay[]> {
  const history = await getHistory(signal);
  const ids = history.map(({ contextUri }) =>
    contextUri === null ? null : playlistIdFromUri(contextUri),
  );
  const known = await Promise.all(
    [...new Set(ids)].flatMap((id) =>
      id === null ? [] : [recentPlaylist(queryClient, id).then((found) => [id, found] as const)],
    ),
  );
  const playlists = new Map(known);

  return history.map(({ track, playedAt, contextUri }, index) => ({
    track,
    playedAt,
    contextUri,
    playlist: playlists.get(ids[index] ?? "") ?? null,
  }));
}

export function useRecentPlays() {
  const queryClient = useQueryClient();

  return useQuery({
    queryKey: spotifyKeys.recent,
    queryFn: ({ signal }) => loadRecentPlays(queryClient, signal),
    staleTime: 60_000,
  });
}

export function useTopTracks() {
  return useQuery({
    queryKey: spotifyKeys.topTracks,
    queryFn: ({ signal }) => getTopTracks(signal),
    staleTime: homeStaleMs,
  });
}

export function useTopArtists() {
  return useQuery({
    queryKey: spotifyKeys.topArtists,
    queryFn: ({ signal }) => getTopArtists(signal),
    staleTime: homeStaleMs,
  });
}
