import { $api } from "@forthepeople/platform/lib/api/client";

import type { Event } from "@/lib/types/api";

export interface EventSearchOptions {
  account?: string | undefined;
  past?: boolean;
  tz?: string;
}

export function useEventSearch(query: string, options: EventSearchOptions = {}) {
  const trimmed = query.trim();

  return $api.useInfiniteQuery(
    "get",
    "/api/events/search",
    {
      params: {
        query: {
          q: trimmed,
          ...(options.account !== undefined && options.account !== "" && options.account !== "all"
            ? { account: options.account }
            : {}),
          ...(options.past === true ? { past: true } : {}),
          ...(options.tz !== undefined && options.tz !== "" ? { tz: options.tz } : {}),
        },
      },
    },
    {
      enabled: trimmed.length > 0 || options.past === true,
      pageParamName: "cursor",
      initialPageParam: null as string | null,
      getNextPageParam: (last) => last.nextCursor,
      select: (data): Event[] => data.pages.flatMap((page) => page.items),
    },
  );
}
