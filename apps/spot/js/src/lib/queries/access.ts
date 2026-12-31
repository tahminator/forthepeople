import { useQuery } from "@tanstack/react-query";

import { fetchClient } from "@forthepeople/platform/lib/api/client";
import { ProblemError } from "@forthepeople/ui/lib/errors";

const checkMs = 60_000;

export function useAccessCheck(): void {
  useQuery({
    queryKey: ["access-check"],
    queryFn: async ({ signal }) => {
      const { error } = await fetchClient.request("get", "/api/me", { signal });

      if (error !== undefined) {
        throw new ProblemError(error, null);
      }

      return true;
    },
    refetchInterval: checkMs,
    refetchIntervalInBackground: true,
  });
}
