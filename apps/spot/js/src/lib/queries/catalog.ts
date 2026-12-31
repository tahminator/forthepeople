import { useQuery, useQueryClient } from "@tanstack/react-query";
import type { InfiniteData } from "@tanstack/react-query";

import { spotifyKeys } from "@/lib/queries/keys";
import { usePaged } from "@/lib/queries/paged";
import {
  getAlbum,
  getAlbumTracks,
  getArtist,
  getArtistAlbums,
  getPlaylist,
  getPlaylistTracks,
  getRecentTracks,
  getTopArtists,
  getTopTracks,
} from "@/lib/spotify/catalog";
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

export function useRecentTracks() {
  return useQuery({
    queryKey: spotifyKeys.recent,
    queryFn: ({ signal }) => getRecentTracks(signal),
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
