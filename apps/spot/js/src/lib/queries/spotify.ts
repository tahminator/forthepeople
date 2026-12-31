import { useQuery, useQueryClient } from "@tanstack/react-query";
import type { QueryClient } from "@tanstack/react-query";
import { toast } from "sonner";

import { $api } from "@forthepeople/platform/lib/api/client";
import { meQueryOptions } from "@forthepeople/platform/lib/queries/me";
import { errorMessage } from "@forthepeople/ui/lib/errors";

import { keepMusicInMemory, musicCache } from "@/lib/music-cache";
import { forgetPlays } from "@/lib/player/play-log";
import { forgetAccessToken, getAccessToken, onSpotifyDisconnected } from "@/lib/spotify/token";

const waitMs = 2000;

export function spotifyStatusOptions() {
  return $api.queryOptions("get", "/api/spotify", {});
}

export function useSpotifyStatus() {
  return useQuery({ ...spotifyStatusOptions(), staleTime: 5 * 60_000 });
}

export function useWaitForSpotify(waiting: boolean): void {
  useQuery({
    ...spotifyStatusOptions(),
    enabled: waiting,
    refetchInterval: waitMs,
    refetchIntervalInBackground: true,
  });
}

export async function clearMusic(queryClient: QueryClient): Promise<void> {
  forgetAccessToken();
  forgetPlays();
  queryClient.removeQueries({
    predicate: ({ queryKey }) =>
      typeof queryKey[1] === "string" && queryKey[1].startsWith("/spotify/"),
  });
  await musicCache.clearAll();
}

export function useDisconnectSpotify() {
  const queryClient = useQueryClient();

  return $api.useMutation("delete", "/api/spotify", {
    onSuccess: async () => {
      queryClient.setQueryData(spotifyStatusOptions().queryKey, {});
      await clearMusic(queryClient);
    },
    onError: (error) => {
      toast.error("Couldn’t disconnect Spotify", { description: errorMessage(error) });
    },
  });
}

export function warmUp(queryClient: QueryClient): void {
  queryClient.query(meQueryOptions()).catch(() => null);
  queryClient.query(spotifyStatusOptions()).catch(() => null);
  getAccessToken().catch(() => null);
}

export function watchSpotify(queryClient: QueryClient): void {
  keepMusicInMemory(queryClient);
  onSpotifyDisconnected(() => {
    void queryClient.invalidateQueries({ queryKey: spotifyStatusOptions().queryKey });
  });
}
