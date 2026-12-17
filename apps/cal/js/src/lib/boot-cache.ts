import { hashKey } from "@tanstack/react-query";
import type { QueryClient, QueryKey } from "@tanstack/react-query";
import { z } from "zod";

import { $api } from "@forthepeople/platform/lib/api/client";

import { bootCacheKey, eventCache } from "@/lib/event-cache";
import { pruneRemovedAccounts } from "@/lib/queries/account-data";
import type { AccountList } from "@/lib/types/api";

const meOptions = $api.queryOptions("get", "/api/me");
const accountsKey = $api.queryOptions("get", "/api/accounts").queryKey;
const calendarsKey = $api.queryOptions("get", "/api/calendars").queryKey;
const entryKeys = { me: meOptions.queryKey, accounts: accountsKey, calendars: calendarsKey };
const watched = new Set(Object.values(entryKeys).map((queryKey) => hashKey(queryKey)));

const entrySchema = z.object({ data: z.unknown(), updatedAt: z.number() });

const meSchema = z.object({ id: z.string() }).loose();

const bootSchema = z.object({
  me: z.object({ data: meSchema, updatedAt: z.number() }),
  accounts: entrySchema,
  calendars: entrySchema.optional(),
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
  const accounts = newer(readEntry(queryClient, entryKeys.accounts), stored?.accounts);
  const calendars = newer(readEntry(queryClient, entryKeys.calendars), stored?.calendars);

  if (me === undefined || accounts === undefined) {
    return;
  }

  try {
    globalThis.localStorage.setItem(bootCacheKey, JSON.stringify({ me, accounts, calendars }));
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

    const accounts = queryClient.getQueryData<AccountList>(accountsKey);

    if (event.query.queryHash === hashKey(accountsKey) && accounts !== undefined) {
      pruneRemovedAccounts(queryClient, accounts);
    }

    writeBoot(queryClient);
  });

  if (boot === null) {
    return;
  }

  queryClient.setQueryData(meOptions.queryKey, boot.me.data, { updatedAt: boot.me.updatedAt });
  queryClient.setQueryData(accountsKey, boot.accounts.data, {
    updatedAt: boot.accounts.updatedAt,
  });
  if (boot.calendars !== undefined) {
    queryClient.setQueryData(calendarsKey, boot.calendars.data, {
      updatedAt: boot.calendars.updatedAt,
    });
  }

  void queryClient.query({ ...meOptions, staleTime: 0 }).catch(() => null);
  await eventCache.hydrate(queryClient, boot.me.data.id, signal);

  const accounts = queryClient.getQueryData<AccountList>(accountsKey);

  if (accounts !== undefined) {
    pruneRemovedAccounts(queryClient, accounts);
  }
}
