import { keepPreviousData } from "@tanstack/react-query";

import { $api } from "@forthepeople/platform/lib/api/client";
import { useDebouncedValue } from "@forthepeople/ui/lib/hooks/use-debounced-value";

const contactsDebounceMs = 200;

export function useContacts(query: string, focused: boolean) {
  const search = useDebouncedValue(query.trim(), contactsDebounceMs);

  return $api.useQuery(
    "get",
    "/api/contacts",
    { params: { query: { q: search } } },
    {
      enabled: focused || search.length > 0,
      staleTime: 60_000,
      placeholderData: keepPreviousData,
      select: (data) => data.items,
    },
  );
}
