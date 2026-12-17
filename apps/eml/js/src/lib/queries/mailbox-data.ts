import type { QueryClient, QueryKey } from "@tanstack/react-query";

import { mailboxesKey, threadsKey, unreadCountsKey } from "@/lib/queries/thread-cache";
import type { ThreadPages } from "@/lib/queries/thread-cache";
import type { MailboxList, Thread, UnreadCounts } from "@/lib/types/api";

const detailsKey = ["get", "/api/threads/{threadId}"];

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

export function snapshotMailboxData(queryClient: QueryClient): () => void {
  const saved = [mailboxesKey, threadsKey, unreadCountsKey, detailsKey].flatMap((queryKey) =>
    queryClient.getQueriesData({ queryKey }),
  );

  return () => {
    for (const [queryKey, data] of saved) {
      queryClient.setQueryData(queryKey, data);
    }
  };
}

export function purgeMailboxes(queryClient: QueryClient, mailboxIds: ReadonlySet<string>) {
  if (mailboxIds.size === 0) {
    return;
  }

  const owned = (item: { mailboxId: string }) => mailboxIds.has(item.mailboxId);

  queryClient.setQueryData<MailboxList>(mailboxesKey, (list) => {
    const items =
      list === undefined ? null : without(list.items, (mailbox) => mailboxIds.has(mailbox.id));

    return list === undefined || items === null ? undefined : { ...list, items };
  });
  replaceData<ThreadPages>(queryClient, threadsKey, (data) => {
    const pages = data.pages.map((page) => {
      const items = without(page.items, owned);

      return items === null ? page : { ...page, items };
    });

    return pages.every((page, index) => page === data.pages[index]) ? data : { ...data, pages };
  });
  replaceData<UnreadCounts>(queryClient, unreadCountsKey, (counts) => {
    const removed = counts.mailboxes.filter(owned);

    return removed.length === 0
      ? counts
      : {
          total: Math.max(
            0,
            removed.reduce((total, count) => total - count.threads, counts.total),
          ),
          mailboxes: counts.mailboxes.filter((count) => !owned(count)),
        };
  });

  for (const [queryKey, thread] of queryClient.getQueriesData<Thread>({ queryKey: detailsKey })) {
    if (thread !== undefined && owned(thread)) {
      queryClient.removeQueries({ queryKey, exact: true });
    }
  }
}

export function pruneRemovedMailboxes(queryClient: QueryClient, mailboxes: MailboxList) {
  const known = new Set(mailboxes.items.map((mailbox) => mailbox.id));
  const removed = new Set<string>();
  const collect = (item: { mailboxId: string }) => {
    if (item.mailboxId !== "" && !known.has(item.mailboxId)) {
      removed.add(item.mailboxId);
    }
  };

  for (const [, data] of queryClient.getQueriesData<ThreadPages>({ queryKey: threadsKey })) {
    for (const item of data?.pages.flatMap((page) => page.items) ?? []) {
      collect(item);
    }
  }

  for (const item of queryClient.getQueryData<UnreadCounts>(unreadCountsKey)?.mailboxes ?? []) {
    collect(item);
  }

  for (const [, thread] of queryClient.getQueriesData<Thread>({ queryKey: detailsKey })) {
    if (thread !== undefined) {
      collect(thread);
    }
  }

  purgeMailboxes(queryClient, removed);
}
