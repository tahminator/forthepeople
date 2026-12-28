const cacheName = "notification-link";
const cachePath = "/notification-link";
const maxAgeMs = 60_000;

export const notificationLinkMessage = "OPEN_NOTIFICATION_LINK";

export interface NotificationLink {
  id: string;
  url: string;
  tappedAt: number;
}

export function parseNotificationLink(value: unknown): NotificationLink | null {
  if (typeof value !== "object" || value === null) {
    return null;
  }

  const id: unknown = Reflect.get(value, "id");
  const url: unknown = Reflect.get(value, "url");
  const tappedAt: unknown = Reflect.get(value, "tappedAt");

  if (typeof id !== "string" || typeof url !== "string" || typeof tappedAt !== "number") {
    return null;
  }

  return Date.now() - tappedAt > maxAgeMs ? null : { id, url, tappedAt };
}

export async function storeNotificationLink(link: NotificationLink): Promise<void> {
  const cache = await caches.open(cacheName);

  await cache.put(cachePath, Response.json(link));
}

export async function takeNotificationLink(): Promise<NotificationLink | null> {
  const cache = await caches.open(cacheName);
  const response = await cache.match(cachePath);

  if (response === undefined) {
    return null;
  }

  const value: unknown = await response.json();

  await cache.delete(cachePath);

  return parseNotificationLink(value);
}
