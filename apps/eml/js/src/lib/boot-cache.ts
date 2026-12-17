import { hashKey } from "@tanstack/react-query";
import type { QueryClient } from "@tanstack/react-query";
import { z } from "zod";

import { $api } from "@forthepeople/platform/lib/api/client";

import { bootCacheKey, mailCache } from "@/lib/mail-cache";

const meOptions = $api.queryOptions("get", "/api/me");
const mailboxesKey = $api.queryOptions("get", "/api/mailboxes").queryKey;
const unreadKey = $api.queryOptions("get", "/api/unread-counts").queryKey;
const watched = new Set([hashKey(meOptions.queryKey), hashKey(mailboxesKey), hashKey(unreadKey)]);

const bootSchema = z.object({
  me: z.object({ id: z.string() }).loose(),
  mailboxes: z.unknown(),
  unread: z.unknown().optional(),
  updatedAt: z.number(),
});

function readBoot() {
  try {
    const raw = globalThis.localStorage.getItem(bootCacheKey);

    return raw === null ? null : (bootSchema.safeParse(JSON.parse(raw)).data ?? null);
  } catch {
    return null;
  }
}

function writeBoot(queryClient: QueryClient) {
  const me = queryClient.getQueryData(meOptions.queryKey);
  const mailboxes = queryClient.getQueryData(mailboxesKey);
  const unread = queryClient.getQueryData(unreadKey);

  if (me === undefined || mailboxes === undefined) {
    return;
  }

  try {
    globalThis.localStorage.setItem(
      bootCacheKey,
      JSON.stringify({ me, mailboxes, unread, updatedAt: Date.now() }),
    );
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
      event.type === "updated" &&
      event.action.type === "success" &&
      watched.has(event.query.queryHash)
    ) {
      writeBoot(queryClient);
    }
  });

  if (boot === null) {
    return;
  }

  queryClient.setQueryData(meOptions.queryKey, boot.me, { updatedAt: boot.updatedAt });
  queryClient.setQueryData(mailboxesKey, boot.mailboxes, { updatedAt: boot.updatedAt });
  if (boot.unread !== undefined) {
    queryClient.setQueryData(unreadKey, boot.unread, { updatedAt: boot.updatedAt });
  }

  void queryClient.query({ ...meOptions, staleTime: 0 }).catch(() => null);
  await mailCache.hydrate(queryClient, boot.me.id, signal);
}
