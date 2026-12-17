import { useMutation, useQueryClient } from "@tanstack/react-query";
import type { QueryClient } from "@tanstack/react-query";
import { useState } from "react";
import type { DragEvent } from "react";
import { toast } from "sonner";

import { $api, fetchClient } from "@forthepeople/platform/lib/api/client";
import { errorMessage, ProblemError } from "@forthepeople/ui/lib/errors";

import { purgeMailboxes, snapshotMailboxData } from "@/lib/queries/mailbox-data";
import {
  mailboxesKey,
  restore,
  snapshot,
  threadsKey,
  unreadCountsKey,
} from "@/lib/queries/thread-cache";
import type { Mailbox, MailboxList } from "@/lib/types/api";

function invalidateMailboxes(queryClient: QueryClient) {
  return queryClient.invalidateQueries({ queryKey: mailboxesKey });
}

async function saveMailboxOrder(mailboxIds: string[]) {
  const { error } = await fetchClient.request("put", "/api/mailboxes/order", {
    body: { mailboxIds },
  });

  if (error !== undefined) {
    throw new ProblemError(error, null);
  }
}

function moveIds(items: readonly Mailbox[], fromIndex: number, toIndex: number): string[] {
  const next = items.map((mailbox) => mailbox.id);
  const [moved] = next.splice(fromIndex, 1);

  if (moved !== undefined) {
    next.splice(toIndex, 0, moved);
  }

  return next;
}

function reorderList(list: MailboxList, mailboxIds: readonly string[]): MailboxList {
  const byId = new Map(list.items.map((mailbox) => [mailbox.id, mailbox]));
  const items = mailboxIds.flatMap((mailboxId, index) => {
    const mailbox = byId.get(mailboxId);

    return mailbox === undefined ? [] : [{ ...mailbox, position: index }];
  });

  return items.length === list.items.length ? { ...list, items } : list;
}

export interface MailboxDragState {
  isDragging: boolean;
  isOver: boolean;
  handlers: {
    draggable: true;
    onDragStart: (event: DragEvent<HTMLElement>) => void;
    onDragOver: (event: DragEvent<HTMLElement>) => void;
    onDragLeave: () => void;
    onDrop: (event: DragEvent<HTMLElement>) => void;
    onDragEnd: () => void;
  };
}

export function useMailboxes() {
  return $api.useQuery("get", "/api/mailboxes");
}

export function useMailbox(mailboxId: string) {
  return $api.useQuery("get", "/api/mailboxes", undefined, {
    select: (data) => data.items.find((mailbox) => mailbox.id === mailboxId) ?? null,
  });
}

export function useDiscoverMailbox() {
  return $api.useMutation("post", "/api/mailboxes/discover");
}

export function useAddImapMailbox() {
  const queryClient = useQueryClient();

  return $api.useMutation("post", "/api/mailboxes/imap", {
    onSuccess: () => invalidateMailboxes(queryClient),
  });
}

export function useUpdateMailbox() {
  const queryClient = useQueryClient();

  return $api.useMutation("patch", "/api/mailboxes/{mailboxId}", {
    onSuccess: () => invalidateMailboxes(queryClient),
  });
}

export function useUpdateMailboxPassword() {
  const queryClient = useQueryClient();

  return $api.useMutation("put", "/api/mailboxes/{mailboxId}/password", {
    onSuccess: () => invalidateMailboxes(queryClient),
  });
}

export function useRemoveMailbox() {
  const queryClient = useQueryClient();

  return $api.useMutation("delete", "/api/mailboxes/{mailboxId}", {
    onMutate: async ({ params }) => {
      await Promise.all([
        queryClient.cancelQueries({ queryKey: mailboxesKey }),
        queryClient.cancelQueries({ queryKey: threadsKey }),
        queryClient.cancelQueries({ queryKey: unreadCountsKey }),
      ]);

      const rollback = snapshotMailboxData(queryClient);

      purgeMailboxes(queryClient, new Set([params.path.mailboxId]));

      return { rollback };
    },
    onError: (error, _variables, context) => {
      context?.rollback();
      toast.error("Couldn’t remove mailbox", { description: errorMessage(error) });
    },
    onSuccess: () => {
      toast.success("Mailbox removed");
    },
    onSettled: () =>
      Promise.all([
        invalidateMailboxes(queryClient),
        queryClient.invalidateQueries({ queryKey: threadsKey }),
        queryClient.invalidateQueries({ queryKey: unreadCountsKey }),
        queryClient.invalidateQueries({ queryKey: ["get", "/api/drafts"] }),
        queryClient.invalidateQueries({ queryKey: ["get", "/api/notifications/settings"] }),
      ]),
  });
}

export function useReorderMailboxes() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationKey: ["put", "/api/mailboxes/order"],
    mutationFn: saveMailboxOrder,
    onMutate: async (mailboxIds) => {
      await queryClient.cancelQueries({ queryKey: mailboxesKey });

      const saved = snapshot(queryClient, mailboxesKey);

      queryClient.setQueriesData<MailboxList>({ queryKey: mailboxesKey }, (data) =>
        data === undefined ? data : reorderList(data, mailboxIds),
      );

      return saved;
    },
    onError: (error, _variables, saved) => {
      restore(queryClient, saved);
      toast.error("Couldn’t reorder mailboxes", { description: errorMessage(error) });
    },
    onSettled: () => invalidateMailboxes(queryClient),
  });
}

export function useMailboxReorder(mailboxes: readonly Mailbox[]) {
  const [reordering, setReordering] = useState(false);
  const [draggedId, setDraggedId] = useState<string | null>(null);
  const [overId, setOverId] = useState<string | null>(null);
  const reorder = useReorderMailboxes();
  const active = reordering && mailboxes.length > 1;

  const resetDrag = () => {
    setDraggedId(null);
    setOverId(null);
  };

  const move = (index: number, delta: -1 | 1) => {
    const target = index + delta;

    if (target >= 0 && target < mailboxes.length) {
      reorder.mutate(moveIds(mailboxes, index, target));
    }
  };

  const dropOn = (targetId: string) => {
    const fromIndex = mailboxes.findIndex((mailbox) => mailbox.id === draggedId);
    const toIndex = mailboxes.findIndex((mailbox) => mailbox.id === targetId);

    resetDrag();

    if (fromIndex !== -1 && toIndex !== -1 && fromIndex !== toIndex) {
      reorder.mutate(moveIds(mailboxes, fromIndex, toIndex));
    }
  };

  const dragItem = (mailboxId: string): MailboxDragState => ({
    isDragging: draggedId === mailboxId,
    isOver: overId === mailboxId && draggedId !== null && draggedId !== mailboxId,
    handlers: {
      draggable: true,
      onDragStart: (event) => {
        event.dataTransfer.effectAllowed = "move";
        event.dataTransfer.setData("text/plain", mailboxId);
        setDraggedId(mailboxId);
      },
      onDragOver: (event) => {
        event.preventDefault();
        event.dataTransfer.dropEffect = "move";
        setOverId(mailboxId);
      },
      onDragLeave: () => {
        setOverId((current) => (current === mailboxId ? null : current));
      },
      onDrop: (event) => {
        event.preventDefault();
        dropOn(mailboxId);
      },
      onDragEnd: resetDrag,
    },
  });

  return {
    reordering: active,
    toggle: () => {
      resetDrag();
      setReordering((current) => !current);
    },
    move,
    dragItem,
  };
}
