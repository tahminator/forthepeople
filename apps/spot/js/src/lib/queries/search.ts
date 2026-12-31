import { useQuery } from "@tanstack/react-query";

import { spotifyKeys } from "@/lib/queries/keys";
import { usePaged } from "@/lib/queries/paged";
import {
  searchAlbums,
  searchAll,
  searchArtists,
  searchPlaylists,
  searchTracks,
} from "@/lib/spotify/catalog";

const staleTime = 5 * 60_000;

export function useSearchAll(text: string) {
  return useQuery({
    queryKey: spotifyKeys.searchAll(text),
    queryFn: ({ signal }) => searchAll(text, signal),
    staleTime,
    refetchOnWindowFocus: false,
  });
}

export function useSearchTracks(text: string) {
  return usePaged({
    queryKey: spotifyKeys.search("track", text),
    load: (request) => searchTracks({ ...request, text }),
    staleTime,
  });
}

export function useSearchArtists(text: string) {
  return usePaged({
    queryKey: spotifyKeys.search("artist", text),
    load: (request) => searchArtists({ ...request, text }),
    staleTime,
  });
}

export function useSearchAlbums(text: string) {
  return usePaged({
    queryKey: spotifyKeys.search("album", text),
    load: (request) => searchAlbums({ ...request, text }),
    staleTime,
  });
}

export function useSearchPlaylists(text: string) {
  return usePaged({
    queryKey: spotifyKeys.search("playlist", text),
    load: (request) => searchPlaylists({ ...request, text }),
    staleTime,
  });
}
