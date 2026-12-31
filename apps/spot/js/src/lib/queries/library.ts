import { useInfiniteQuery, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";

import { errorMessage } from "@forthepeople/ui/lib/errors";

import { spotifyKeys } from "@/lib/queries/keys";
import { usePaged } from "@/lib/queries/paged";
import {
  addToPlaylist,
  getFollowedArtists,
  getPlaylists,
  getSavedAlbums,
  getSavedTracks,
  isSaved,
  setSaved,
} from "@/lib/spotify/catalog";
import { getLikedSongs } from "@/lib/spotify/liked-songs";
import type { LikedSongs } from "@/lib/spotify/liked-songs";
import type { Playlist, Track } from "@/lib/spotify/models";

const savedKinds: Partial<Record<string, readonly unknown[]>> = {
  track: spotifyKeys.savedTracks,
  album: spotifyKeys.savedAlbums,
  artist: spotifyKeys.followedArtists,
  playlist: spotifyKeys.playlists,
};

export function usePlaylists() {
  return usePaged({ queryKey: spotifyKeys.playlists, load: getPlaylists });
}

export function useSavedTracks() {
  return usePaged({ queryKey: spotifyKeys.savedTracks, load: getSavedTracks });
}

export function useLikedSongs<Data = LikedSongs>(select?: (songs: LikedSongs) => Data) {
  const queryClient = useQueryClient();

  return useQuery({
    queryKey: spotifyKeys.likedSongs,
    queryFn: ({ signal }) =>
      getLikedSongs(queryClient.getQueryData<LikedSongs>(spotifyKeys.likedSongs), signal),
    staleTime: 5 * 60_000,
    refetchOnWindowFocus: false,
    ...(select === undefined ? {} : { select }),
  });
}

export function useSavedAlbums() {
  return usePaged({ queryKey: spotifyKeys.savedAlbums, load: getSavedAlbums });
}

export function useFollowedArtists() {
  return useInfiniteQuery({
    queryKey: spotifyKeys.followedArtists,
    queryFn: ({ pageParam, signal }) => getFollowedArtists(pageParam, signal),
    initialPageParam: null as string | null,
    getNextPageParam: (page) => page.after,
    select: ({ pages }) => ({ items: pages.flatMap(({ items }) => items) }),
    staleTime: 60_000,
  });
}

export function useSaved(uri: string) {
  return useQuery({
    queryKey: spotifyKeys.saved(uri),
    queryFn: ({ signal }) => isSaved(uri, signal),
    enabled: uri !== "",
    staleTime: 60_000,
  });
}

function withoutSong(songs: LikedSongs, uri: string): LikedSongs {
  const tracks = songs.tracks.filter((track) => track.uri !== uri);

  return { total: songs.total - (songs.tracks.length - tracks.length), tracks };
}

interface SavedChange {
  uri: string;
  saved: boolean;
}

export function useSetSaved() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ uri, saved }: SavedChange) => setSaved(uri, saved),
    onMutate: async ({ uri, saved }) => {
      const queryKey = spotifyKeys.saved(uri);

      await queryClient.cancelQueries({ queryKey });
      queryClient.setQueryData(queryKey, saved);
    },
    onError: (error, { uri, saved }) => {
      queryClient.setQueryData(spotifyKeys.saved(uri), !saved);
      toast.error("Couldn’t update your library", { description: errorMessage(error) });
    },
    onSuccess: async (_result, { uri, saved }) => {
      const kind = uri.split(":")[1] ?? "";
      const queryKey = savedKinds[kind];

      if (kind === "track") {
        await queryClient.cancelQueries({ queryKey: spotifyKeys.likedSongs });

        if (!saved) {
          queryClient.setQueryData<LikedSongs>(spotifyKeys.likedSongs, (songs) =>
            songs === undefined ? undefined : withoutSong(songs, uri),
          );
        }

        void queryClient.invalidateQueries({ queryKey: spotifyKeys.likedSongs });
      }

      await (queryKey === undefined ? undefined : queryClient.invalidateQueries({ queryKey }));
    },
  });
}

interface PlaylistAddition {
  playlist: Playlist;
  track: Track;
}

export function useAddToPlaylist() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ playlist, track }: PlaylistAddition) => addToPlaylist(playlist.id, track.uri),
    onSuccess: async (_result, { playlist }) => {
      toast.success(`Added to ${playlist.name}`);
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: spotifyKeys.playlistTracks(playlist.id) }),
        queryClient.invalidateQueries({ queryKey: spotifyKeys.playlist(playlist.id) }),
        queryClient.invalidateQueries({ queryKey: spotifyKeys.playlists }),
      ]);
    },
    onError: (error) => {
      toast.error("Couldn’t add the song", { description: errorMessage(error) });
    },
  });
}
