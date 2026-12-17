import type { InfiniteData, QueryClient, QueryKey } from "@tanstack/react-query";

import { $api } from "@forthepeople/platform/lib/api/client";

import type { AccountList, CalendarList, Event, EventList, EventSearchPage } from "@/lib/types/api";

const accountsKey = $api.queryOptions("get", "/api/accounts").queryKey;
const calendarsKey = $api.queryOptions("get", "/api/calendars").queryKey;
const listsKey = ["get", "/api/events"];
const searchKey = ["get", "/api/events/search"];
const detailsKey = ["get", "/api/events/{eventId}"];

type SearchData = InfiniteData<EventSearchPage>;

function replaceData<Data>(
  queryClient: QueryClient,
  filterKey: QueryKey,
  update: (data: Data) => Data,
) {
  for (const [queryKey, data] of queryClient.getQueriesData<Data>({ queryKey: filterKey })) {
    const next = data === undefined ? data : update(data);

    if (next !== data) {
      queryClient.setQueryData(queryKey, next, {
        updatedAt: queryClient.getQueryState(queryKey)?.dataUpdatedAt ?? 0,
      });
    }
  }
}

function without<Item>(items: Item[], removed: (item: Item) => boolean): Item[] | null {
  const kept = items.filter((item) => !removed(item));

  return kept.length === items.length ? null : kept;
}

export function snapshotAccountData(queryClient: QueryClient): () => void {
  const saved = [accountsKey, calendarsKey, listsKey, searchKey, detailsKey].flatMap((queryKey) =>
    queryClient.getQueriesData({ queryKey }),
  );

  return () => {
    for (const [queryKey, data] of saved) {
      queryClient.setQueryData(queryKey, data);
    }
  };
}

export function purgeAccounts(queryClient: QueryClient, accountIds: ReadonlySet<string>) {
  if (accountIds.size === 0) {
    return;
  }

  const owned = (item: { accountId: string }) => accountIds.has(item.accountId);

  queryClient.setQueryData<AccountList>(accountsKey, (list) => {
    const items =
      list === undefined ? null : without(list.items, (account) => accountIds.has(account.id));

    return list === undefined || items === null ? undefined : { ...list, items };
  });
  replaceData<CalendarList>(queryClient, calendarsKey, (list) => {
    const items = without(list.items, owned);

    return items === null ? list : { ...list, items };
  });
  replaceData<EventList>(queryClient, listsKey, (list) => {
    const items = without(list.items, owned);

    return items === null ? list : { ...list, items };
  });
  replaceData<SearchData>(queryClient, searchKey, (data) => {
    const pages = data.pages.map((page) => {
      const items = without(page.items, owned);

      return items === null ? page : { ...page, items };
    });

    return pages.every((page, index) => page === data.pages[index]) ? data : { ...data, pages };
  });

  for (const [queryKey, event] of queryClient.getQueriesData<Event>({ queryKey: detailsKey })) {
    if (event !== undefined && owned(event)) {
      queryClient.removeQueries({ queryKey, exact: true });
    }
  }
}

export function pruneRemovedAccounts(queryClient: QueryClient, accounts: AccountList) {
  const known = new Set(accounts.items.map((account) => account.id));
  const removed = new Set<string>();
  const collect = (accountId: string) => {
    if (accountId !== "" && !known.has(accountId)) {
      removed.add(accountId);
    }
  };

  for (const item of queryClient.getQueryData<CalendarList>(calendarsKey)?.items ?? []) {
    collect(item.accountId);
  }

  for (const [, list] of queryClient.getQueriesData<EventList>({ queryKey: listsKey })) {
    for (const item of list?.items ?? []) {
      collect(item.accountId);
    }
  }

  for (const [, data] of queryClient.getQueriesData<SearchData>({ queryKey: searchKey })) {
    for (const item of data?.pages.flatMap((page) => page.items) ?? []) {
      collect(item.accountId);
    }
  }

  for (const [, event] of queryClient.getQueriesData<Event>({ queryKey: detailsKey })) {
    if (event !== undefined) {
      collect(event.accountId);
    }
  }

  purgeAccounts(queryClient, removed);
}
