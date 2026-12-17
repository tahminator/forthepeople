import { hashKey } from "@tanstack/react-query";
import type { QueryClient, QueryKey } from "@tanstack/react-query";
import { z } from "zod";

import { $api } from "@forthepeople/platform/lib/api/client";

import { bootCacheKey, mailCache } from "@/lib/mail-cache";
import { pruneRemovedMailboxes } from "@/lib/queries/mailbox-data";
import type { MailboxList } from "@/lib/types/api";

const meOptions = $api.queryOptions("get", "/api/me");
const mailboxesKey = $api.queryOptions("get", "/api/mailboxes").queryKey;
const unreadKey = $api.queryOptions("get", "/api/unread-counts").queryKey;
const entryKeys = { me: meOptions.queryKey, mailboxes: mailboxesKey, unread: unreadKey };
const watched = new Set(Object.values(entryKeys).map((queryKey) => hashKey(queryKey)));

const entrySchema = z.object({ data: z.unknown(), updatedAt: z.number() });

const meSchema = z.object({ id: z.string() }).loose();

const bootSchema = z.object({
  me: z.object({ data: meSchema, updatedAt: z.number() }),
  mailboxes: entrySchema,
  unread: entrySchema.optional(),
});

type Boot = z.infer<typeof bootSchema>;
type Entry = z.infer<typeof entrySchema>;

function readBoot(): Boot | null {
  try {
    const raw = globalThis.localStorage.getItem(bootCacheKey);

    return raw === null ? null : (bootSchema.safeParse(JSON.parse(raw)).data ?? null);
  } catch {
    return null;
  }
}

function readEntry(queryClient: QueryClient, queryKey: QueryKey): Entry | undefined {
  const state = queryClient.getQueryState(queryKey);

  return state?.data === undefined
    ? undefined
    : { data: state.data, updatedAt: state.dataUpdatedAt };
}

function newer(local: Entry | undefined, stored: Entry | undefined): Entry | undefined {
  return stored !== undefined && (local === undefined || stored.updatedAt > local.updatedAt)
    ? stored
    : local;
}

function writeBoot(queryClient: QueryClient) {
  const stored = readBoot();
  const me = newer(readEntry(queryClient, entryKeys.me), stored?.me);
  const mailboxes = newer(readEntry(queryClient, entryKeys.mailboxes), stored?.mailboxes);
  const unread = newer(readEntry(queryClient, entryKeys.unread), stored?.unread);

  if (me === undefined || mailboxes === undefined) {
    return;
  }

  try {
    globalThis.localStorage.setItem(bootCacheKey, JSON.stringify({ me, mailboxes, unread }));
  } catch {
    globalThis.localStorage.removeItem(bootCacheKey);
  }
}

export async function restoreBootCache(
  queryClient: QueryClient,
  signal: AbortSignal,
): Promise<void> {
  const boot = readBoot();

  queryClient.getQueryCache().subscribe((event) => {
    if (
      event.type !== "updated" ||
      event.action.type !== "success" ||
      !watched.has(event.query.queryHash)
    ) {
      return;
    }

    const mailboxes = queryClient.getQueryData<MailboxList>(mailboxesKey);

    if (event.query.queryHash === hashKey(mailboxesKey) && mailboxes !== undefined) {
      pruneRemovedMailboxes(queryClient, mailboxes);
    }

    writeBoot(queryClient);
  });

  if (boot === null) {
    return;
  }

  queryClient.setQueryData(meOptions.queryKey, boot.me.data, { updatedAt: boot.me.updatedAt });
  queryClient.setQueryData(mailboxesKey, boot.mailboxes.data, {
    updatedAt: boot.mailboxes.updatedAt,
  });
  if (boot.unread !== undefined) {
    queryClient.setQueryData(unreadKey, boot.unread.data, {
      updatedAt: boot.unread.updatedAt,
    });
  }

  void queryClient.query({ ...meOptions, staleTime: 0 }).catch(() => null);
  await mailCache.hydrate(queryClient, boot.me.data.id, signal);

  const mailboxes = queryClient.getQueryData<MailboxList>(mailboxesKey);

  if (mailboxes !== undefined) {
    pruneRemovedMailboxes(queryClient, mailboxes);
  }
}
