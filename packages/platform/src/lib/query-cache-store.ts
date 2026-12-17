const storeName = "entries";
const userIndexName = "byUser";
const kindIndexName = "byUserKindUpdated";

const DeferredPromise = Promise;

interface StoreState {
  dbName: string;
  db: Promise<IDBDatabase | null> | null;
  queue: Promise<void>;
}

export interface QueryCacheStore {
  write: (build: (store: IDBObjectStore) => unknown) => Promise<void>;
  readUser: (userId: string, signal?: AbortSignal) => Promise<unknown[]>;
}

function connect(state: StoreState, resolve: (db: IDBDatabase | null) => void) {
  const fail = () => {
    state.db = null;
    resolve(null);
  };

  try {
    const req = globalThis.indexedDB.open(state.dbName, 1);

    req.addEventListener("upgradeneeded", () => {
      const store = req.result.createObjectStore(storeName, { keyPath: "id" });

      store.createIndex(userIndexName, "userId", { unique: false });
      store.createIndex(kindIndexName, ["userId", "kind", "updatedAt"], { unique: false });
    });
    req.addEventListener("success", () => {
      req.result.addEventListener("close", () => {
        state.db = null;
      });
      req.result.addEventListener("versionchange", () => {
        req.result.close();
        state.db = null;
      });
      resolve(req.result);
    });
    req.addEventListener("error", fail);
    req.addEventListener("blocked", fail);
  } catch {
    fail();
  }
}

function openDatabase(state: StoreState): Promise<IDBDatabase | null> {
  if (state.db !== null) {
    return state.db;
  }

  if (!("indexedDB" in globalThis)) {
    return Promise.resolve(null);
  }

  state.db = new DeferredPromise<IDBDatabase | null>((resolve) => {
    connect(state, resolve);
  });

  return state.db;
}

function writeStore(state: StoreState, build: (store: IDBObjectStore) => unknown): Promise<void> {
  const previous = state.queue;

  state.queue = (async () => {
    await previous;

    try {
      const db = await openDatabase(state);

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
      state.db = null;
    }
  })();

  return state.queue;
}

async function readUserRecords(
  state: StoreState,
  userId: string,
  signal?: AbortSignal,
): Promise<unknown[]> {
  await state.queue;

  const db = signal?.aborted === true ? null : await openDatabase(state);

  if (db === null) {
    return [];
  }

  return new DeferredPromise<unknown[]>((resolve) => {
    const req = db
      .transaction(storeName, "readonly")
      .objectStore(storeName)
      .index(userIndexName)
      .getAll(IDBKeyRange.only(userId));

    req.addEventListener("success", () => {
      const raw: unknown = req.result;

      resolve(Array.isArray(raw) ? raw : []);
    });
    req.addEventListener("error", () => {
      resolve([]);
    });
  });
}

export function createQueryCacheStore(dbName: string): QueryCacheStore {
  const state: StoreState = { dbName, db: null, queue: Promise.resolve() };

  return {
    write: (build) => writeStore(state, build),
    readUser: (userId, signal) => readUserRecords(state, userId, signal),
  };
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

export function evictExcess(
  store: IDBObjectStore,
  { userId, kind }: { userId: string; kind: string },
  limit: number,
) {
  const range = IDBKeyRange.bound([userId, kind, 0], [userId, kind, Number.MAX_SAFE_INTEGER]);
  const index = store.index(kindIndexName);
  const req = index.count(range);

  req.addEventListener("success", () => {
    const excess = req.result - limit;

    if (excess > 0) {
      deleteCursor(store, index.openKeyCursor(range, "next"), excess);
    }
  });
}

export function deleteUserEntries(store: IDBObjectStore, userId: string) {
  deleteCursor(
    store,
    store.index(userIndexName).openKeyCursor(IDBKeyRange.only(userId)),
    Number.POSITIVE_INFINITY,
  );
}
