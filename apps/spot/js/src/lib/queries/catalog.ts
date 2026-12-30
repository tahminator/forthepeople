import { useQuery } from "@tanstack/react-query";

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

const catalogStaleMs = 60 * 60_000;
const homeStaleMs = 5 * 60_000;

export function usePlaylist(id: string) {
  return useQuery({
    queryKey: spotifyKeys.playlist(id),
    queryFn: ({ signal }) => getPlaylist(id, signal),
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
  return useQuery({
    queryKey: spotifyKeys.album(id),
    queryFn: ({ signal }) => getAlbum(id, signal),
    staleTime: catalogStaleMs,
  });
}

export function useAlbumTracks(id: string) {
  return usePaged({
    queryKey: spotifyKeys.albumTracks(id),
    load: (request) => getAlbumTracks(id, request),
    staleTime: catalogStaleMs,
  });
}

export function useArtist(id: string) {
  return useQuery({
    queryKey: spotifyKeys.artist(id),
    queryFn: ({ signal }) => getArtist(id, signal),
    staleTime: catalogStaleMs,
  });
}

export function useArtistAlbums(id: string) {
  return usePaged({
    queryKey: spotifyKeys.artistAlbums(id),
    load: (request) => getArtistAlbums(id, request),
    staleTime: catalogStaleMs,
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
