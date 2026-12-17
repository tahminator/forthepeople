import { useIsMutating, useMutation, useQueryClient } from "@tanstack/react-query";
import type { QueryClient } from "@tanstack/react-query";
import { toast } from "sonner";

import { fetchClient } from "@forthepeople/platform/lib/api/client";
import { ProblemError, errorMessage } from "@forthepeople/ui/lib/errors";

import { invalidateMail, mailboxesKey } from "@/lib/queries/thread-cache";
import type { MailboxList, MailboxSync } from "@/lib/types/api";

const syncKey = ["post", "/api/sync"] as const;

export interface SyncVariables {
  mailboxId: string | null;
  quiet?: boolean;
}

function mailboxLabel(queryClient: QueryClient, mailboxId: string): string {
  const list = queryClient.getQueryData<MailboxList>(mailboxesKey);
  const mailbox = list?.items.find((item) => item.id === mailboxId);

  return mailbox?.displayName ?? mailbox?.email ?? "a mailbox";
}

function reportThrottled(results: MailboxSync[]) {
  const throttled = results.filter((result) => result.outcome === "throttled");

  if (throttled.length === 0 || throttled.length !== results.length) {
    return;
  }

  const wait = Math.max(...throttled.map((result) => result.retryAfterSeconds));

  toast("Checked for mail moments ago", { description: `You can check again in ${wait}s.` });
}

function reportSync(queryClient: QueryClient, results: MailboxSync[]) {
  for (const result of results) {
    const label = mailboxLabel(queryClient, result.mailboxId);

    if (result.outcome === "needs_reauth") {
      toast.error(`Reconnect ${label}`, {
        description: "Sign in again in Settings to keep getting mail.",
      });
    }

    if (result.outcome === "failed") {
      toast.error(`Couldn’t check ${label}`);
    }
  }

  reportThrottled(results);
}

async function postSync(mailboxId: string | null) {
  const { data, error } = await fetchClient.request("post", "/api/sync", {
    params: { query: { mailbox: mailboxId ?? "all" } },
  });

  if (error !== undefined) {
    throw new ProblemError(error, null);
  }

  return data;
}

export function useSync() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationKey: syncKey,
    mutationFn: ({ mailboxId }: SyncVariables) => postSync(mailboxId),
    onSuccess: async (result, { quiet = false }) => {
      if (!quiet) {
        reportSync(queryClient, result.mailboxes);
      }

      if (result.mailboxes.some((mailbox) => mailbox.outcome === "needs_reauth")) {
        void queryClient.invalidateQueries({ queryKey: mailboxesKey });
      }

      await invalidateMail(queryClient);
    },
    onError: (error, { quiet = false }) => {
      if (!quiet) {
        toast.error("Couldn’t check for new mail", { description: errorMessage(error) });
      }
    },
  });
}

export function useIsSyncing(): boolean {
  return useIsMutating({ mutationKey: syncKey }) > 0;
}
