import { useQueryClient } from "@tanstack/react-query";
import type { QueryClient } from "@tanstack/react-query";

import { $api } from "@/lib/api/client";

function invalidateMailboxes(queryClient: QueryClient) {
  return queryClient.invalidateQueries({ queryKey: ["get", "/api/mailboxes"] });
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
    onSuccess: () => {
      void invalidateMailboxes(queryClient);
    },
  });
}
