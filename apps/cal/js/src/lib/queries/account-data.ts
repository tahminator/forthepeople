import type { InfiniteData, QueryClient, QueryKey } from "@tanstack/react-query";

import { $api } from "@forthepeople/platform/lib/api/client";

import type {
  AccountList,
  CalendarList,
  Event,
  EventList,
  EventSearchPage,
  TaskBoard,
} from "@/lib/types/api";

const accountsKey = $api.queryOptions("get", "/api/accounts").queryKey;
const calendarsKey = $api.queryOptions("get", "/api/calendars").queryKey;
const listsKey = ["get", "/api/events"];
const searchKey = ["get", "/api/events/search"];
const detailsKey = ["get", "/api/events/{eventId}"];
const tasksKey = ["get", "/api/tasks"];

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
  const saved = [accountsKey, calendarsKey, listsKey, searchKey, detailsKey, tasksKey].flatMap(
    (queryKey) => queryClient.getQueriesData({ queryKey }),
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
  replaceData<TaskBoard>(queryClient, tasksKey, (board) => {
    const accounts = without(board.accounts, owned);

    return accounts === null
      ? board
      : {
          accounts,
          lists: board.lists.filter((list) => !owned(list)),
          items: board.items.filter((task) => !owned(task)),
        };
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

function cachedAccountIds(queryClient: QueryClient): string[] {
  const cached = <Data>(queryKey: QueryKey) =>
    queryClient
      .getQueriesData<Data>({ queryKey })
      .flatMap(([, data]) => (data === undefined ? [] : [data]));

  return [
    ...cached<CalendarList>(calendarsKey).flatMap((list) => list.items),
    ...cached<EventList>(listsKey).flatMap((list) => list.items),
    ...cached<TaskBoard>(tasksKey).flatMap((board) => board.accounts),
    ...cached<SearchData>(searchKey).flatMap((data) => data.pages.flatMap((page) => page.items)),
    ...cached<Event>(detailsKey),
  ].map((item) => item.accountId);
}

export function pruneRemovedAccounts(queryClient: QueryClient, accounts: AccountList) {
  const known = new Set(accounts.items.map((account) => account.id));
  const removed = cachedAccountIds(queryClient).filter(
    (accountId) => accountId !== "" && !known.has(accountId),
  );

  purgeAccounts(queryClient, new Set(removed));
}
