import { useQuery } from "@tanstack/react-query";

import { getDevices, getQueue } from "@/lib/player/api";
import { spotifyKeys } from "@/lib/queries/keys";

export function useDevices(enabled: boolean) {
  return useQuery({
    queryKey: spotifyKeys.devices,
    queryFn: ({ signal }) => getDevices(signal),
    enabled,
    staleTime: 0,
  });
}

export function useQueue(trackUri: string) {
  return useQuery({
    queryKey: [...spotifyKeys.queue, trackUri],
    queryFn: ({ signal }) => getQueue(signal),
    staleTime: 0,
    gcTime: 0,
  });
}
