import { hashKey } from "@tanstack/react-query";
import type { QueryCacheNotifyEvent, QueryClient, QueryKey } from "@tanstack/react-query";
import { z } from "zod";

import {
  createQueryCacheStore,
  deleteUserEntries,
  evictExcess,
} from "@forthepeople/platform/lib/query-cache-store";

export interface QueryCacheKind {
  path: string;
  limit: number;
  label: string;
}

export interface QueryCacheCount<Kind extends string> {
  kind: Kind;
  label: string;
  count: number;
}

export interface QueryCacheStats<Kind extends string> {
  counts: QueryCacheCount<Kind>[];
  totalBytes: number;
}

export interface OfflineQueryCache<Kind extends string> {
  kinds: Record<Kind, QueryCacheKind>;
  hydrate: (queryClient: QueryClient, userId: string, signal?: AbortSignal) => Promise<void>;
  subscribe: (queryClient: QueryClient, userId: string) => () => void;
  clear: (userId: string) => Promise<void>;
  clearAll: () => Promise<void>;
  stats: (userId: string) => Promise<QueryCacheStats<Kind>>;
}

interface QueryCacheOptions<Kind extends string> {
  dbName: string;
  kinds: Record<Kind, QueryCacheKind>;
}

const recordSchema = z.object({
  id: z.string(),
  userId: z.string(),
  kind: z.string(),
  queryKey: z.array(z.unknown()),
  data: z.unknown(),
  updatedAt: z.number(),
  bytes: z.number(),
});

type CachedRecord<Kind extends string> = Omit<z.infer<typeof recordSchema>, "data" | "kind"> & {
  kind: Kind;
  data: unknown;
};

type CacheChange<Kind extends string> =
  | { type: "delete"; id: string }
  | { type: "save"; entry: Omit<CachedRecord<Kind>, "bytes"> };

function parseRecord<Kind extends string>(
  isKind: (value: string) => value is Kind,
  value: unknown,
): CachedRecord<Kind> | null {
  const parsed = recordSchema.safeParse(value);

  if (!parsed.success || parsed.data.data === undefined || !isKind(parsed.data.kind)) {
    return null;
  }

  return { ...parsed.data, kind: parsed.data.kind, data: parsed.data.data };
}

function classifyQueryKey<Kind extends string>(
  pathKinds: Map<string, Kind>,
  queryKey: QueryKey,
): Kind | null {
  const [method, path] = queryKey;

  return method === "get" && queryKey.length >= 3 && typeof path === "string"
    ? (pathKinds.get(path) ?? null)
    : null;
}

function cacheChange<Kind extends string>(
  pathKinds: Map<string, Kind>,
  event: QueryCacheNotifyEvent,
  userId: string,
): CacheChange<Kind> | null {
  const rawKey: unknown = event.query.queryKey;
  const kind = Array.isArray(rawKey) ? classifyQueryKey(pathKinds, rawKey) : null;

  if (!Array.isArray(rawKey) || kind === null) {
    return null;
  }

  const id = `${userId}\0${hashKey(rawKey)}`;
  const data: unknown = event.query.state.data;

  if (
    event.type === "removed" ||
    (event.type === "updated" && event.action.type === "setState" && data === undefined)
  ) {
    return { type: "delete", id };
  }

  if (
    event.query.state.status === "success" &&
    data !== undefined &&
    (event.type === "added" ||
      (event.type === "updated" &&
        (event.action.type === "success" || event.action.type === "setState")))
  ) {
    const updatedAt = Math.max(0, event.query.state.dataUpdatedAt);

    return { type: "save", entry: { id, userId, kind, queryKey: rawKey, data, updatedAt } };
  }

  return null;
}

export function createQueryCache<Kind extends string>({
  dbName,
  kinds,
}: QueryCacheOptions<Kind>): OfflineQueryCache<Kind> {
  const store = createQueryCacheStore(dbName);
  const isKind = (value: string): value is Kind => Object.hasOwn(kinds, value);
  const kindNames = Object.keys(kinds).filter((kind) => isKind(kind));
  const pathKinds = new Map(kindNames.map((kind) => [kinds[kind].path, kind]));
  const hydratedObjects = new WeakSet<object>();

  const readRecords = async (userId: string, signal?: AbortSignal) => {
    const items = await store.readUser(userId, signal);

    return items.flatMap((item) => parseRecord(isKind, item) ?? []);
  };

  const apply = (change: CacheChange<Kind>) => {
    if (change.type === "delete") {
      return store.write((objects) => objects.delete(change.id));
    }

    const { entry } = change;

    if (
      typeof entry.data === "object" &&
      entry.data !== null &&
      hydratedObjects.delete(entry.data)
    ) {
      return Promise.resolve();
    }

    return store.write((objects) => {
      objects.put({ ...entry, bytes: JSON.stringify(entry.data).length });
      evictExcess(objects, entry, kinds[entry.kind].limit);
    });
  };

  return {
    kinds,
    hydrate: async (queryClient, userId, signal) => {
      const records = await readRecords(userId, signal);

      for (const record of signal?.aborted === true ? [] : records) {
        const state = queryClient.getQueryState(record.queryKey);

        if (state?.data === undefined || state.dataUpdatedAt < record.updatedAt) {
          if (typeof record.data === "object" && record.data !== null) {
            hydratedObjects.add(record.data);
          }

          queryClient.setQueryData(record.queryKey, record.data, { updatedAt: record.updatedAt });
        }
      }
    },
    subscribe: (queryClient, userId) => {
      let active = true;
      const unsubscribe = queryClient.getQueryCache().subscribe((event) => {
        const change = active ? cacheChange(pathKinds, event, userId) : null;

        if (change !== null) {
          void apply(change);
        }
      });

      return () => {
        active = false;
        unsubscribe();
      };
    },
    clear: (userId) =>
      store.write((objects) => {
        deleteUserEntries(objects, userId);
      }),
    clearAll: () => store.write((objects) => objects.clear()),
    stats: async (userId) => {
      const counts = new Map<Kind, number>();
      let totalBytes = 0;

      for (const record of await readRecords(userId)) {
        counts.set(record.kind, (counts.get(record.kind) ?? 0) + 1);
        totalBytes += record.bytes;
      }

      return {
        counts: kindNames.map((kind) => ({
          kind,
          label: kinds[kind].label,
          count: counts.get(kind) ?? 0,
        })),
        totalBytes,
      };
    },
  };
}
