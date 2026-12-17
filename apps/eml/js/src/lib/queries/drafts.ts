import { keepPreviousData, useMutation, useQueryClient } from "@tanstack/react-query";
import type { QueryClient } from "@tanstack/react-query";
import { useNavigate } from "react-router";

import { $api, fetchClient } from "@forthepeople/platform/lib/api/client";
import { ProblemError, problemStatus } from "@forthepeople/ui/lib/errors";
import { useDebouncedValue } from "@forthepeople/ui/lib/hooks/use-debounced-value";

import { startPendingSend } from "@/lib/pending-send";
import type { Draft, DraftAttachment } from "@/lib/types/api";

const contactsDebounceMs = 200;

function draftQueryOptions(draftId: string) {
  return $api.queryOptions("get", "/api/drafts/{draftId}", {
    params: { path: { draftId } },
  });
}

function invalidateDraftList(queryClient: QueryClient) {
  return queryClient.invalidateQueries({ queryKey: ["get", "/api/drafts"], exact: false });
}

function updateDraft(queryClient: QueryClient, draftId: string, update: (draft: Draft) => Draft) {
  queryClient.setQueryData(draftQueryOptions(draftId).queryKey, (draft: Draft | undefined) =>
    draft === undefined ? draft : update(draft),
  );
}

export function isDraftConflict(error: unknown): boolean {
  return problemStatus(error) === 409;
}

export function useDrafts(mailbox: string) {
  return $api.useInfiniteQuery(
    "get",
    "/api/drafts",
    { params: { query: { mailbox } } },
    {
      pageParamName: "cursor",
      initialPageParam: "",
      getNextPageParam: (last) => last.nextCursor ?? undefined,
      select: (data) => data.pages.flatMap((page) => page.items),
    },
  );
}

export function useDraft(draftId: string) {
  return $api.useQuery(
    "get",
    "/api/drafts/{draftId}",
    { params: { path: { draftId } } },
    { refetchOnMount: "always" },
  );
}

export function useLatestDraft(): (draftId: string) => Promise<Draft> {
  const queryClient = useQueryClient();

  return (draftId) => queryClient.query({ ...draftQueryOptions(draftId), staleTime: 0 });
}

export function useCreateDraft() {
  const queryClient = useQueryClient();

  return $api.useMutation("post", "/api/drafts", {
    onSuccess: async (draft) => {
      queryClient.setQueryData(draftQueryOptions(draft.id).queryKey, draft);

      await invalidateDraftList(queryClient);
    },
  });
}

export function useSaveDraft() {
  const queryClient = useQueryClient();

  return $api.useMutation("put", "/api/drafts/{draftId}", {
    onSuccess: async (draft) => {
      updateDraft(queryClient, draft.id, (current) => ({
        ...draft,
        attachments: current.attachments,
      }));

      await invalidateDraftList(queryClient);
    },
    onError: async (error, variables) => {
      if (isDraftConflict(error)) {
        await queryClient.invalidateQueries(draftQueryOptions(variables.params.path.draftId));
      }
    },
  });
}

export function useDeleteDraft() {
  const queryClient = useQueryClient();

  return $api.useMutation("delete", "/api/drafts/{draftId}", {
    onSuccess: async (_result, variables) => {
      queryClient.removeQueries(draftQueryOptions(variables.params.path.draftId));

      await invalidateDraftList(queryClient);
    },
  });
}

async function uploadAttachment(draftId: string, file: File): Promise<DraftAttachment> {
  const form = new FormData();

  form.append("file", file);

  const { data, error } = await fetchClient.request("post", "/api/drafts/{draftId}/attachments", {
    params: { path: { draftId } },
    body: { file: file.name },
    bodySerializer: () => form,
  });

  if (error !== undefined) {
    throw new ProblemError(error, null);
  }

  return data;
}

export function useAddDraftAttachment(draftId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (file: File) => uploadAttachment(draftId, file),
    onSuccess: (attachment) => {
      updateDraft(queryClient, draftId, (draft) => ({
        ...draft,
        attachments: [...draft.attachments, attachment],
      }));
    },
  });
}

export function useRemoveDraftAttachment() {
  const queryClient = useQueryClient();

  return $api.useMutation("delete", "/api/drafts/{draftId}/attachments/{attachmentId}", {
    onSuccess: (_result, variables) => {
      const { draftId, attachmentId } = variables.params.path;

      updateDraft(queryClient, draftId, (draft) => ({
        ...draft,
        attachments: draft.attachments.filter((attachment) => attachment.id !== attachmentId),
      }));
    },
  });
}

async function sendDraft(draftId: string) {
  const { error } = await fetchClient.request("post", "/api/drafts/{draftId}/send", {
    params: { path: { draftId } },
    keepalive: true,
  });

  if (error !== undefined) {
    throw new ProblemError(error, null);
  }
}

export function useSendDraft() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: sendDraft,
    onSuccess: async (_result, draftId) => {
      queryClient.removeQueries(draftQueryOptions(draftId));

      await Promise.all([
        invalidateDraftList(queryClient),
        queryClient.invalidateQueries({ queryKey: ["get", "/api/threads"] }),
        queryClient.invalidateQueries({ queryKey: ["get", "/api/unread-counts"] }),
      ]);
    },
  });
}

export function useScheduleSend() {
  const navigate = useNavigate();
  const send = useSendDraft();

  return (draftId: string) => {
    startPendingSend({
      draftId,
      send: () => send.mutateAsync(draftId),
      openDraft: () => {
        void navigate(`/compose/${draftId}`);
      },
    });
  };
}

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
