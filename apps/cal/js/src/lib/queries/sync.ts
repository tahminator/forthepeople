import { useQueryClient } from "@tanstack/react-query";

import { $api } from "@forthepeople/platform/lib/api/client";

export function useSyncAccounts() {
  const queryClient = useQueryClient();

  return $api.useMutation("post", "/api/sync", {
    onSettled: async () => {
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: ["get", "/api/accounts"] }),
        queryClient.invalidateQueries({ queryKey: ["get", "/api/calendars"] }),
        queryClient.invalidateQueries({ queryKey: ["get", "/api/events"] }),
        queryClient.invalidateQueries({ queryKey: ["get", "/api/events/search"] }),
        queryClient.invalidateQueries({ queryKey: ["get", "/api/tasks"] }),
      ]);
    },
  });
}
