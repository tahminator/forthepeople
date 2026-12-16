import { hashKey } from "@tanstack/react-query";
import type { QueryCacheNotifyEvent, QueryClient, QueryKey } from "@tanstack/react-query";
import { z } from "zod";

export type EventCacheKind = "range" | "event" | "calendars";

export interface EventCacheStats {
  rangeCount: number;
  eventCount: number;
  calendarCount: number;
  totalBytes: number;
}

const storeName = "entries";
const userIndexName = "byUser";
const kindIndexName = "byUserKindUpdated";
const kindLimits: Record<EventCacheKind, number> = { range: 60, event: 300, calendars: 1 };
const pathKinds: Partial<Record<string, EventCacheKind>> = {
  "/api/events": "range",
  "/api/events/{eventId}": "event",
  "/api/calendars": "calendars",
};
const statFields: Record<EventCacheKind, "rangeCount" | "eventCount" | "calendarCount"> = {
  range: "rangeCount",
  event: "eventCount",
  calendars: "calendarCount",
};

const recordSchema = z.object({
  id: z.string(),
  userId: z.string(),
  kind: z.enum(["range", "event", "calendars"]),
  queryKey: z.array(z.unknown()),
  data: z.unknown(),
  updatedAt: z.number(),
  bytes: z.number(),
});

type CachedEventRecord = Omit<z.infer<typeof recordSchema>, "data"> & { data: unknown };

const hydratedObjects = new WeakSet<object>();
const DeferredPromise = Promise;

let dbPromise: Promise<IDBDatabase | null> | null = null;
let writeQueue: Promise<void> = Promise.resolve();

function resetDb() {
  dbPromise = null;
}

function classifyQueryKey(queryKey: QueryKey): EventCacheKind | null {
  const [method, path] = queryKey;

  return method === "get" && queryKey.length >= 3 && typeof path === "string"
    ? (pathKinds[path] ?? null)
    : null;
}

function parseRecord(value: unknown): CachedEventRecord | null {
  const parsed = recordSchema.safeParse(value);

  return parsed.success && parsed.data.data !== undefined
    ? { ...parsed.data, data: parsed.data.data }
    : null;
}

function openDatabase(): Promise<IDBDatabase | null> {
  if (dbPromise !== null) {
    return dbPromise;
  }

  if (!("indexedDB" in globalThis)) {
    return Promise.resolve(null);
  }

  dbPromise = new DeferredPromise<IDBDatabase | null>((resolve) => {
    const fail = () => {
      resetDb();
      resolve(null);
    };

    try {
      const req = globalThis.indexedDB.open("cal-event-cache", 1);

      req.addEventListener("upgradeneeded", () => {
        const store = req.result.createObjectStore(storeName, { keyPath: "id" });

        store.createIndex(userIndexName, "userId", { unique: false });
        store.createIndex(kindIndexName, ["userId", "kind", "updatedAt"], { unique: false });
      });
      req.addEventListener("success", () => {
        req.result.addEventListener("close", resetDb);
        req.result.addEventListener("versionchange", () => {
          req.result.close();
          resetDb();
        });
        resolve(req.result);
      });
      req.addEventListener("error", fail);
      req.addEventListener("blocked", fail);
    } catch {
      fail();
    }
  });

  return dbPromise;
}

function writeStore(build: (store: IDBObjectStore) => unknown): Promise<void> {
  writeQueue = (async () => {
    await writeQueue;

    try {
      const db = await openDatabase();

      if (db !== null) {
        const tx = db.transaction(storeName, "readwrite");

        build(tx.objectStore(storeName));
        await new DeferredPromise<void>((resolve) => {
          for (const name of ["complete", "error", "abort"]) {
            tx.addEventListener(name, () => {
              resolve();
            });
          }
        });
      }
    } catch {
      resetDb();
    }
  })();

  return writeQueue;
}

function deleteCursor(store: IDBObjectStore, req: IDBRequest<IDBCursor | null>, limit: number) {
  let left = limit;

  req.addEventListener("success", () => {
    const cursor = req.result;

    if (cursor === null || left <= 0) {
      return;
    }

    store.delete(cursor.primaryKey);
    left -= 1;
    cursor.continue();
  });
}

function evictExcess(store: IDBObjectStore, userId: string, kind: EventCacheKind) {
  const range = IDBKeyRange.bound([userId, kind, 0], [userId, kind, Number.MAX_SAFE_INTEGER]);
  const index = store.index(kindIndexName);
  const req = index.count(range);

  req.addEventListener("success", () => {
    const excess = req.result - kindLimits[kind];

    if (excess > 0) {
      deleteCursor(store, index.openKeyCursor(range, "next"), excess);
    }
  });
}

async function readUserRecords(userId: string, signal?: AbortSignal): Promise<CachedEventRecord[]> {
  await writeQueue;

  const db = signal?.aborted === true ? null : await openDatabase();

  if (db === null) {
    return [];
  }

  return new DeferredPromise<CachedEventRecord[]>((resolve) => {
    const req = db
      .transaction(storeName, "readonly")
      .objectStore(storeName)
      .index(userIndexName)
      .getAll(IDBKeyRange.only(userId));

    req.addEventListener("success", () => {
      const raw: unknown = req.result;

      resolve(Array.isArray(raw) ? raw.flatMap((item) => parseRecord(item) ?? []) : []);
    });
    req.addEventListener("error", () => {
      resolve([]);
    });
  });
}

function saveQueryData(entry: Omit<CachedEventRecord, "bytes">) {
  if (typeof entry.data === "object" && entry.data !== null && hydratedObjects.has(entry.data)) {
    hydratedObjects.delete(entry.data);

    return;
  }

  void writeStore((store) => {
    store.put({ ...entry, bytes: JSON.stringify(entry.data).length });
    evictExcess(store, entry.userId, entry.kind);
  });
}

function handleQueryEvent(event: QueryCacheNotifyEvent, userId: string) {
  const rawKey: unknown = event.query.queryKey;
  const kind = Array.isArray(rawKey) ? classifyQueryKey(rawKey) : null;

  if (!Array.isArray(rawKey) || kind === null) {
    return;
  }

  const id = `${userId}\0${hashKey(rawKey)}`;
  const data: unknown = event.query.state.data;

  if (
    event.type === "removed" ||
    (event.type === "updated" && event.action.type === "setState" && data === undefined)
  ) {
    void writeStore((store) => store.delete(id));

    return;
  }

  if (
    event.query.state.status === "success" &&
    data !== undefined &&
    (event.type === "added" ||
      (event.type === "updated" &&
        (event.action.type === "success" || event.action.type === "setState")))
  ) {
    const updatedAt = Math.max(0, event.query.state.dataUpdatedAt);

    saveQueryData({ id, userId, kind, queryKey: rawKey, data, updatedAt });
  }
}

export async function hydrateEventCache(
  queryClient: QueryClient,
  userId: string,
  signal?: AbortSignal,
): Promise<void> {
  const records = await readUserRecords(userId, signal);

  for (const record of signal?.aborted === true ? [] : records) {
    const state = queryClient.getQueryState(record.queryKey);

    if (state === undefined || state.data === undefined || state.dataUpdatedAt < record.updatedAt) {
      if (typeof record.data === "object" && record.data !== null) {
        hydratedObjects.add(record.data);
      }

      queryClient.setQueryData(record.queryKey, record.data, { updatedAt: record.updatedAt });
    }
  }
}

export function subscribeEventCache(queryClient: QueryClient, userId: string): () => void {
  let active = true;
  const unsubscribe = queryClient.getQueryCache().subscribe((event) => {
    if (active) {
      handleQueryEvent(event, userId);
    }
  });

  return () => {
    active = false;
    unsubscribe();
  };
}

export function clearEventCache(userId: string): Promise<void> {
  return writeStore((store) => {
    deleteCursor(
      store,
      store.index(userIndexName).openKeyCursor(IDBKeyRange.only(userId)),
      Number.POSITIVE_INFINITY,
    );
  });
}

export const bootCacheKey = "cal:boot";

export function clearAllEventCaches(): Promise<void> {
  globalThis.localStorage.removeItem(bootCacheKey);

  return writeStore((store) => store.clear());
}

export async function getEventCacheStats(userId: string): Promise<EventCacheStats> {
  const stats: EventCacheStats = { rangeCount: 0, eventCount: 0, calendarCount: 0, totalBytes: 0 };

  for (const record of await readUserRecords(userId)) {
    stats[statFields[record.kind]] += 1;
    stats.totalBytes += record.bytes;
  }

  return stats;
}
