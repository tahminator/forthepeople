import { useQueryClient } from "@tanstack/react-query";

export function useRefreshMusic() {
  const queryClient = useQueryClient();

  return () =>
    queryClient.refetchQueries({
      type: "active",
      predicate: ({ queryKey }) =>
        typeof queryKey[1] === "string" && queryKey[1].startsWith("/spotify/"),
    });
}
