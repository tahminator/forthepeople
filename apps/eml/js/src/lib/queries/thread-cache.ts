import type { InfiniteData, QueryClient, QueryKey } from "@tanstack/react-query";
import { z } from "zod";

import { $api } from "@forthepeople/platform/lib/api/client";

import type {
  MoveTarget,
  Thread,
  ThreadFolder,
  ThreadListQuery,
  ThreadPage,
  ThreadSummary,
  UpdateThreadBody,
} from "@/lib/types/api";

export const threadsKey = ["get", "/api/threads"] as const;
export const bodyKey = ["get", "/api/messages/{messageId}/body"] as const;
export const unreadCountsKey = ["get", "/api/unread-counts"] as const;
export const mailboxesKey = ["get", "/api/mailboxes"] as const;

export type ThreadPages = InfiniteData<ThreadPage>;

export type Snapshot = [QueryKey, unknown][];

export interface ThreadFilters {
  mailboxId: string | null;
  folder: ThreadFolder;
  q: string;
  unread: boolean;
  starred: boolean;
  important: boolean;
}

export interface MoveThreadVariables {
  threadId: string;
  to: MoveTarget;
  summary?: ThreadSummary | undefined;
}

const cachedQuery = z.object({
  mailbox: z.string().default("all"),
  folder: z.string().default("inbox"),
  q: z.string().optional(),
  unread: z.boolean().optional(),
  starred: z.boolean().optional(),
  important: z.boolean().optional(),
});

const listKeyParams = z.object({ params: z.object({ query: cachedQuery }) });

type CachedListQuery = z.infer<typeof cachedQuery>;

export function listQuery(filters: ThreadFilters): ThreadListQuery {
  return {
    mailbox: filters.mailboxId ?? "all",
    folder: filters.folder,
    ...(filters.q === "" ? {} : { q: filters.q }),
    ...(filters.unread ? { unread: true } : {}),
    ...(filters.starred ? { starred: true } : {}),
    ...(filters.important ? { important: true } : {}),
  };
}

export function threadQueryKey(threadId: string): QueryKey {
  const options = $api.queryOptions("get", "/api/threads/{threadId}", {
    params: { path: { threadId } },
  });

  return options.queryKey;
}

export function snapshot(queryClient: QueryClient, queryKey: QueryKey): Snapshot {
  return queryClient.getQueriesData({ queryKey });
}

export function restore(queryClient: QueryClient, saved: Snapshot | undefined) {
  for (const [key, data] of saved ?? []) {
    queryClient.setQueryData(key, data);
  }
}

export function mapSummaries(
  data: ThreadPages,
  map: (item: ThreadSummary) => ThreadSummary | null,
): ThreadPages {
  return {
    ...data,
    pages: data.pages.map((page) => ({
      ...page,
      items: page.items.flatMap((item) => {
        const next = map(item);

        return next === null ? [] : [next];
      }),
    })),
  };
}

function timeOf(summary: ThreadSummary): number {
  return new Date(summary.receivedAt).getTime();
}

function insertSummary(data: ThreadPages, summary: ThreadSummary): ThreadPages {
  if (data.pages.some((page) => page.items.some((item) => item.id === summary.id))) {
    return data;
  }

  const time = timeOf(summary);
  const pageIndex = data.pages.findIndex(
    (page, index) =>
      page.items.some((item) => timeOf(item) <= time) ||
      (index === data.pages.length - 1 && page.nextCursor === null),
  );

  if (pageIndex === -1) {
    return data;
  }

  return {
    ...data,
    pages: data.pages.map((page, index) => {
      if (index !== pageIndex) {
        return page;
      }

      const at = page.items.findIndex((item) => timeOf(item) <= time);
      const items = [...page.items];

      items.splice(at === -1 ? items.length : at, 0, summary);

      return { ...page, items };
    }),
  };
}

export function summaryChange(item: ThreadSummary, change: UpdateThreadBody): ThreadSummary {
  let next = item;

  if (change.read !== undefined) {
    next = { ...next, unreadCount: change.read ? 0 : Math.max(next.unreadCount, 1) };
  }

  if (change.starred !== undefined) {
    next = { ...next, isStarred: change.starred };
  }

  return next;
}

export function threadChange(thread: Thread, change: UpdateThreadBody): Thread {
  const last = thread.messages.length - 1;

  return {
    ...thread,
    isStarred: change.starred ?? thread.isStarred,
    messages: thread.messages.map((message, index) => {
      if (change.read === undefined || (!change.read && index !== last)) {
        return message;
      }

      return { ...message, isRead: change.read };
    }),
  };
}

function keepsMoved(query: CachedListQuery, to: MoveTarget): boolean {
  if (query.folder === to) {
    return true;
  }

  return query.folder === "starred" && (to === "inbox" || to === "archive");
}

function acceptsMoved(query: CachedListQuery, summary: ThreadSummary, to: MoveTarget): boolean {
  const unfiltered =
    query.q === undefined &&
    query.unread !== true &&
    query.starred !== true &&
    query.important !== true;
  const inScope = query.mailbox === "all" || query.mailbox === summary.mailboxId;

  return query.folder === to && unfiltered && inScope;
}

function moveInList(
  queryClient: QueryClient,
  entry: [QueryKey, ThreadPages],
  variables: MoveThreadVariables,
) {
  const [key, data] = entry;
  const parsed = listKeyParams.safeParse(key[2]);

  if (!parsed.success) {
    return;
  }

  const { query } = parsed.data.params;

  if (variables.summary !== undefined && acceptsMoved(query, variables.summary, variables.to)) {
    queryClient.setQueryData(key, insertSummary(data, variables.summary));
  } else if (!keepsMoved(query, variables.to)) {
    queryClient.setQueryData(
      key,
      mapSummaries(data, (item) => (item.id === variables.threadId ? null : item)),
    );
  }
}

export function moveInLists(queryClient: QueryClient, variables: MoveThreadVariables) {
  for (const [key, data] of queryClient.getQueriesData<ThreadPages>({ queryKey: threadsKey })) {
    if (data !== undefined) {
      moveInList(queryClient, [key, data], variables);
    }
  }
}

export async function invalidateMail(queryClient: QueryClient) {
  await Promise.all([
    queryClient.invalidateQueries({ queryKey: threadsKey }),
    queryClient.invalidateQueries({ queryKey: unreadCountsKey }),
  ]);
}

export function findSummary(queryClient: QueryClient, threadId: string): ThreadSummary | undefined {
  for (const [, data] of queryClient.getQueriesData<ThreadPages>({ queryKey: threadsKey })) {
    for (const page of data?.pages ?? []) {
      const found = page.items.find((item) => item.id === threadId);

      if (found !== undefined) {
        return found;
      }
    }
  }

  return undefined;
}
