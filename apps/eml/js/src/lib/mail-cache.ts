import { createQueryCache } from "@forthepeople/platform/lib/query-cache";

export const bootCacheKey = "eml:boot";

export const mailCache = createQueryCache({
  dbName: "eml-mail-cache",
  kinds: {
    list: { path: "/api/threads", limit: 40, label: "Email lists" },
    thread: { path: "/api/threads/{threadId}", limit: 150, label: "Threads" },
    body: { path: "/api/messages/{messageId}/body", limit: 300, label: "Message bodies" },
  },
});

export function clearLocalData(): Promise<void> {
  globalThis.localStorage.removeItem(bootCacheKey);

  return mailCache.clearAll();
}
