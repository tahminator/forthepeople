import { useQueryClient } from "@tanstack/react-query";

import { $api } from "@forthepeople/platform/lib/api/client";

import type { EventDraft } from "@/lib/types/api";

const draftsKey = ["get", "/api/drafts"];

export function useDrafts() {
  return $api.useInfiniteQuery(
    "get",
    "/api/drafts",
    {},
    {
      pageParamName: "cursor",
      initialPageParam: null as string | null,
      getNextPageParam: (last) => last.nextCursor,
      select: (data): EventDraft[] => data.pages.flatMap((page) => page.items),
    },
  );
}

export function useDraft(draftId: string) {
  return $api.useQuery(
    "get",
    "/api/drafts/{draftId}",
    { params: { path: { draftId } } },
    { enabled: draftId !== "" },
  );
}

export function useCreateDraft() {
  const queryClient = useQueryClient();

  return $api.useMutation("post", "/api/drafts", {
    onSuccess: (draft) => {
      queryClient.setQueryData(
        $api.queryOptions("get", "/api/drafts/{draftId}", {
          params: { path: { draftId: draft.id } },
        }).queryKey,
        draft,
      );
    },
    onSettled: () => queryClient.invalidateQueries({ queryKey: draftsKey }),
  });
}

export function useUpdateDraft() {
  const queryClient = useQueryClient();

  return $api.useMutation("put", "/api/drafts/{draftId}", {
    onSuccess: (draft) => {
      queryClient.setQueryData(
        $api.queryOptions("get", "/api/drafts/{draftId}", {
          params: { path: { draftId: draft.id } },
        }).queryKey,
        draft,
      );
    },
    onSettled: () => queryClient.invalidateQueries({ queryKey: draftsKey }),
  });
}

export function useSaveDraft() {
  const queryClient = useQueryClient();

  return $api.useMutation("post", "/api/drafts/{draftId}/save", {
    onSettled: async (_data, _err, variables) => {
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: draftsKey }),
        queryClient.invalidateQueries({ queryKey: ["get", "/api/events"] }),
        queryClient.invalidateQueries({
          queryKey: $api.queryOptions("get", "/api/drafts/{draftId}", {
            params: { path: { draftId: variables.params.path.draftId } },
          }).queryKey,
        }),
      ]);
    },
  });
}

export function useDeleteDraft() {
  const queryClient = useQueryClient();

  return $api.useMutation("delete", "/api/drafts/{draftId}", {
    onSettled: async (_data, _err, variables) => {
      queryClient.removeQueries({
        queryKey: $api.queryOptions("get", "/api/drafts/{draftId}", {
          params: { path: { draftId: variables.params.path.draftId } },
        }).queryKey,
      });
      await queryClient.invalidateQueries({ queryKey: draftsKey });
    },
  });
}
