import { useQueryClient } from "@tanstack/react-query";

import { $api } from "@forthepeople/platform/lib/api/client";

export function useSpotifyPeople() {
  return $api.useQuery("get", "/api/admin/spotify-people", {});
}

export function useRemoveSpotifyPerson() {
  const queryClient = useQueryClient();

  return $api.useMutation("delete", "/api/admin/spotify-people/{spotifyUserId}", {
    onSuccess: () =>
      queryClient.invalidateQueries({ queryKey: ["get", "/api/admin/spotify-people"] }),
  });
}
