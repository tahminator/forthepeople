import { keepPreviousData, useMutation, useQueryClient } from "@tanstack/react-query";

import { $api, fetchClient } from "@forthepeople/platform/lib/api/client";
import { flattenPages } from "@forthepeople/platform/lib/queries/pagination";
import { ProblemError } from "@forthepeople/ui/lib/errors";

import {
  bodyKey,
  invalidateMail,
  listQuery,
  mapSummaries,
  moveInLists,
  restore,
  snapshot,
  summaryChange,
  threadChange,
  threadQueryKey,
  threadsKey,
  unreadCountsKey,
} from "@/lib/queries/thread-cache";
import type { MoveThreadVariables, ThreadFilters, ThreadPages } from "@/lib/queries/thread-cache";
import type { Thread } from "@/lib/types/api";

export type { MoveThreadVariables, ThreadFilters } from "@/lib/queries/thread-cache";

async function postMove({ threadId, to }: MoveThreadVariables) {
  const { error } = await fetchClient.request("post", "/api/threads/{threadId}/move", {
    params: { path: { threadId } },
    body: { to },
  });

  if (error !== undefined) {
    throw new ProblemError(error, null);
  }
}

export function useThreads(filters: ThreadFilters) {
  return $api.useInfiniteQuery(
    "get",
    "/api/threads",
    { params: { query: listQuery(filters) } },
    {
      pageParamName: "cursor",
      initialPageParam: "",
      getNextPageParam: (last) => last.nextCursor ?? undefined,
      select: (data) => flattenPages(data),
    },
  );
}

export function useThread(threadId: string) {
  return $api.useQuery("get", "/api/threads/{threadId}", { params: { path: { threadId } } });
}

export function usePrefetchThread() {
  const queryClient = useQueryClient();

  return (summary: { id: string; latestMessageId: string }) => {
    void queryClient
      .query(
        $api.queryOptions("get", "/api/threads/{threadId}", {
          params: { path: { threadId: summary.id } },
        }),
      )
      .catch(() => null);
    void queryClient
      .query(
        $api.queryOptions("get", "/api/messages/{messageId}/body", {
          params: { path: { messageId: summary.latestMessageId }, query: { images: false } },
        }),
      )
      .catch(() => null);
  };
}

export function useMessageBody(messageId: string, images: boolean) {
  return $api.useQuery(
    "get",
    "/api/messages/{messageId}/body",
    { params: { path: { messageId }, query: { images } } },
    { placeholderData: keepPreviousData },
  );
}

export function useUnreadCounts() {
  return $api.useQuery("get", "/api/unread-counts");
}

export function useUpdateThread() {
  const queryClient = useQueryClient();

  return $api.useMutation("patch", "/api/threads/{threadId}", {
    onMutate: async ({ params, body }) => {
      const detailKey = threadQueryKey(params.path.threadId);

      await Promise.all([
        queryClient.cancelQueries({ queryKey: threadsKey }),
        queryClient.cancelQueries({ queryKey: detailKey }),
      ]);

      const saved = [...snapshot(queryClient, threadsKey), ...snapshot(queryClient, detailKey)];

      queryClient.setQueriesData<ThreadPages>({ queryKey: threadsKey }, (data) =>
        data === undefined
          ? data
          : mapSummaries(data, (item) =>
              item.id === params.path.threadId ? summaryChange(item, body) : item,
            ),
      );
      queryClient.setQueryData<Thread>(detailKey, (thread) =>
        thread === undefined ? thread : threadChange(thread, body),
      );

      return saved;
    },
    onError: (_error, _variables, saved) => {
      restore(queryClient, saved);
    },
    onSettled: async () => {
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: threadsKey, refetchType: "none" }),
        queryClient.invalidateQueries({ queryKey: unreadCountsKey }),
      ]);
    },
  });
}

export function useMoveThread() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationKey: ["post", "/api/threads/{threadId}/move"],
    mutationFn: postMove,
    onMutate: async (variables) => {
      await queryClient.cancelQueries({ queryKey: threadsKey });

      const saved = snapshot(queryClient, threadsKey);

      moveInLists(queryClient, variables);

      return saved;
    },
    onError: (_error, _variables, saved) => {
      restore(queryClient, saved);
    },
    onSettled: async (_data, _error, variables) => {
      await Promise.all([
        invalidateMail(queryClient),
        queryClient.invalidateQueries({ queryKey: threadQueryKey(variables.threadId) }),
      ]);
    },
  });
}

export function useAllowImages() {
  const queryClient = useQueryClient();

  return $api.useMutation("post", "/api/image-senders", {
    onSuccess: () => queryClient.invalidateQueries({ queryKey: bodyKey }),
  });
}
