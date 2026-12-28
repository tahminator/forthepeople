import { CacheableResponsePlugin } from "workbox-cacheable-response";
import { clientsClaim } from "workbox-core";
import { ExpirationPlugin } from "workbox-expiration";
import {
  cleanupOutdatedCaches,
  createHandlerBoundToURL,
  precacheAndRoute,
} from "workbox-precaching";
import type { PrecacheEntry } from "workbox-precaching";
import { NavigationRoute, registerRoute } from "workbox-routing";
import type { Route } from "workbox-routing";
import { CacheFirst } from "workbox-strategies";

import {
  notificationLinkMessage,
  storeNotificationLink,
} from "@forthepeople/platform/lib/pwa/notification-link";
import type { NotificationLink } from "@forthepeople/platform/lib/pwa/notification-link";

declare const self: ServiceWorkerGlobalScope & {
  __WB_MANIFEST: (PrecacheEntry | string)[];
};

interface PushPayload {
  title: string;
  body: string;
  tag: string;
  url: string;
  badge: number | null;
}

interface AppServiceWorkerOptions {
  serverPaths: RegExp[];
  extraRoutes?: Route[];
}

const remoteImageMaxAgeSeconds = 7 * 24 * 60 * 60;

const stringField = (value: unknown, key: string) => {
  if (typeof value !== "object" || value === null) {
    return null;
  }

  const field: unknown = Reflect.get(value, key);

  return typeof field === "string" ? field : null;
};

const numberField = (value: unknown, key: string) => {
  if (typeof value !== "object" || value === null) {
    return null;
  }

  const field: unknown = Reflect.get(value, key);

  return typeof field === "number" && Number.isInteger(field) && field >= 0 ? field : null;
};

const updateBadge = async (count: number) => {
  const update = count === 0 ? self.navigator.clearAppBadge() : self.navigator.setAppBadge(count);

  await update.catch(() => null);
};

const parsePushPayload = (data: PushMessageData | null): PushPayload | null => {
  if (data === null) {
    return null;
  }

  let value: unknown = null;

  try {
    value = JSON.parse(data.text());
  } catch {
    return null;
  }

  const title = stringField(value, "title");
  const body = stringField(value, "body");
  const tag = stringField(value, "tag");
  const url = stringField(value, "url");

  if (title === null || body === null || tag === null || url === null) {
    return null;
  }

  return { title, body, tag, url, badge: numberField(value, "badge") };
};

const focusWindow = async (link: NotificationLink) => {
  const windows = await self.clients.matchAll({ type: "window", includeUncontrolled: true });
  const existing = windows.find((client) => client.frameType !== "nested");

  if (existing === undefined) {
    return false;
  }

  existing.postMessage({ type: notificationLinkMessage, link }, []);

  const focused = await existing.focus().catch(() => null);

  return focused !== null;
};

const openUrl = async (url: string) => {
  const link = { id: crypto.randomUUID(), url, tappedAt: Date.now() };
  const stored = storeNotificationLink(link).catch(() => null);

  if (!(await focusWindow(link))) {
    await self.clients.openWindow(url).catch(() => null);
  }

  await stored;
};

export function registerAppServiceWorker({
  serverPaths,
  extraRoutes = [],
}: AppServiceWorkerOptions) {
  clientsClaim();

  precacheAndRoute(self.__WB_MANIFEST);
  cleanupOutdatedCaches();

  registerRoute(
    new NavigationRoute(createHandlerBoundToURL("/index.html"), { denylist: serverPaths }),
  );

  for (const route of extraRoutes) {
    registerRoute(route);
  }

  registerRoute(
    ({ request, sameOrigin }) => request.destination === "image" && !sameOrigin,
    new CacheFirst({
      cacheName: "remote-images",
      plugins: [
        new ExpirationPlugin({ maxAgeSeconds: remoteImageMaxAgeSeconds, maxEntries: 200 }),
        new CacheableResponsePlugin({ statuses: [0, 200] }),
      ],
    }),
  );

  self.addEventListener("message", (event) => {
    if (stringField(event.data, "type") === "SKIP_WAITING") {
      void self.skipWaiting();
    }
  });

  self.addEventListener("push", (event) => {
    const payload = parsePushPayload(event.data);

    if (payload === null) {
      return;
    }

    const tasks = [
      self.registration.showNotification(payload.title, {
        body: payload.body,
        tag: payload.tag,
        icon: "/pwa-192x192.png",
        badge: "/pwa-64x64.png",
        data: { url: payload.url },
      }),
    ];

    if (payload.badge !== null && "setAppBadge" in self.navigator) {
      tasks.push(updateBadge(payload.badge));
    }

    event.waitUntil(Promise.all(tasks));
  });

  self.addEventListener("notificationclick", (event) => {
    event.notification.close();

    event.waitUntil(openUrl(stringField(event.notification.data, "url") ?? "/"));
  });
}
