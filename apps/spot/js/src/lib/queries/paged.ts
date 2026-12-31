import { useInfiniteQuery } from "@tanstack/react-query";
import type { InfiniteData, QueryKey } from "@tanstack/react-query";

import type { Page } from "@/lib/spotify/models";

interface PageRequest {
  offset: number;
  signal: AbortSignal;
}

interface PagedOptions<Item> {
  queryKey: QueryKey;
  load: (request: PageRequest) => Promise<Page<Item>>;
  enabled?: boolean;
  staleTime?: number;
  gcTime?: number;
}

export interface PagedList<Item> {
  items: Item[];
  total: number;
}

function flatten<Item>({ pages }: InfiniteData<Page<Item>>): PagedList<Item> {
  return {
    items: pages.flatMap(({ items }) => items),
    total: pages[0]?.total ?? 0,
  };
}

export function usePaged<Item>({
  queryKey,
  load,
  enabled = true,
  staleTime = 5 * 60_000,
  gcTime = 5 * 60_000,
}: PagedOptions<Item>) {
  return useInfiniteQuery({
    queryKey,
    queryFn: ({ pageParam, signal }) => load({ offset: pageParam, signal }),
    initialPageParam: 0,
    getNextPageParam: (page) => page.nextOffset,
    select: flatten<Item>,
    enabled,
    staleTime,
    gcTime,
    refetchOnWindowFocus: false,
  });
}
