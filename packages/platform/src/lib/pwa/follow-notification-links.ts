import { createPath } from "react-router";
import type { DataRouter } from "react-router";

import {
  notificationLinkMessage,
  parseNotificationLink,
  takeNotificationLink,
} from "@forthepeople/platform/lib/pwa/notification-link";
import type { NotificationLink } from "@forthepeople/platform/lib/pwa/notification-link";

const checkDelaysMs = [0, 300, 1000, 2500, 5000];
const openDialog = '[role="dialog"], [role="alertdialog"]';

function appPath(link: NotificationLink): string | null {
  const { origin } = globalThis.location;
  const url = URL.parse(link.url, origin);

  return url?.origin === origin ? createPath(url) : null;
}

export function followNotificationLinks(router: DataRouter): void {
  if (!("serviceWorker" in navigator) || !("caches" in globalThis)) {
    return;
  }

  let openedId: string | null = null;
  let timers: ReturnType<typeof setTimeout>[] = [];

  const open = (link: NotificationLink | null) => {
    if (link === null || link.id === openedId) {
      return;
    }

    openedId = link.id;

    const path = appPath(link);

    if (path === null || path === createPath(router.state.location)) {
      return;
    }

    if (document.querySelector(openDialog) === null) {
      void router.navigate(path);
    } else {
      globalThis.location.assign(path);
    }
  };

  const check = async () => {
    open(await takeNotificationLink().catch(() => null));
  };

  const watch = () => {
    if (document.visibilityState !== "visible") {
      return;
    }

    for (const timer of timers) {
      clearTimeout(timer);
    }

    timers = checkDelaysMs.map((delay) =>
      setTimeout(() => {
        void check();
      }, delay),
    );
  };

  navigator.serviceWorker.addEventListener("message", (event: MessageEvent<unknown>) => {
    const { data } = event;

    if (
      typeof data === "object" &&
      data !== null &&
      Reflect.get(data, "type") === notificationLinkMessage
    ) {
      open(parseNotificationLink(Reflect.get(data, "link")));
      void check();
    }
  });
  document.addEventListener("visibilitychange", watch);
  globalThis.addEventListener("pageshow", watch);
  globalThis.addEventListener("focus", watch);
  watch();
}
