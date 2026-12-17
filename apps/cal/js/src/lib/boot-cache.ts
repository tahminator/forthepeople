import { hashKey } from "@tanstack/react-query";
import type { QueryClient } from "@tanstack/react-query";
import { z } from "zod";

import { $api } from "@forthepeople/platform/lib/api/client";

import { bootCacheKey, eventCache } from "@/lib/event-cache";

const meOptions = $api.queryOptions("get", "/api/me");
const accountsKey = $api.queryOptions("get", "/api/accounts").queryKey;
const calendarsKey = $api.queryOptions("get", "/api/calendars").queryKey;
const watched = new Set([hashKey(meOptions.queryKey), hashKey(accountsKey), hashKey(calendarsKey)]);

const bootSchema = z.object({
  me: z.object({ id: z.string() }).loose(),
  accounts: z.unknown(),
  calendars: z.unknown().optional(),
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
  const accounts = queryClient.getQueryData(accountsKey);
  const calendars = queryClient.getQueryData(calendarsKey);

  if (me === undefined || accounts === undefined) {
    return;
  }

  try {
    globalThis.localStorage.setItem(
      bootCacheKey,
      JSON.stringify({ me, accounts, calendars, updatedAt: Date.now() }),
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
  queryClient.setQueryData(accountsKey, boot.accounts, { updatedAt: boot.updatedAt });
  if (boot.calendars !== undefined) {
    queryClient.setQueryData(calendarsKey, boot.calendars, { updatedAt: boot.updatedAt });
  }

  void queryClient.query({ ...meOptions, staleTime: 0 }).catch(() => null);
  await eventCache.hydrate(queryClient, boot.me.id, signal);
}
