import { keepPreviousData } from "@tanstack/react-query";

import { $api } from "@forthepeople/platform/lib/api/client";

export function useFreeBusy(emails: readonly string[], from: string, to: string) {
  return $api.useQuery(
    "get",
    "/api/freebusy",
    { params: { query: { from, to, email: [...emails] } } },
    { enabled: emails.length > 0, staleTime: 60_000, placeholderData: keepPreviousData },
  );
}
