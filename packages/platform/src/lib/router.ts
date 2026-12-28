import { createPath, redirect } from "react-router";
import type { DataRouter, Location, RouteObject } from "react-router";

import { LoginPage } from "@forthepeople/platform/components/login-page";
import type { AppConfig } from "@forthepeople/platform/lib/app-config";
import { reachServer } from "@forthepeople/platform/lib/pwa/server-path";

const sharedMovedPaths: Partial<Record<string, string>> = {
  "/admin": "/settings/admin",
};

export function initialEntry(movedPaths: Partial<Record<string, string>> = {}): string {
  const { pathname, search, hash } = globalThis.location;
  const moved = movedPaths[pathname] ?? sharedMovedPaths[pathname] ?? pathname;

  return `${moved}${search}${hash}`;
}

export const loginRoute: RouteObject = { path: "/login", Component: LoginPage };

export const termsRoute: RouteObject = {
  path: "/terms",
  lazy: async () => {
    const { TermsPage } = await import("@forthepeople/platform/components/terms/terms-page");

    return { Component: TermsPage };
  },
};

export const appearanceRoute: RouteObject = {
  path: "appearance",
  lazy: async () => {
    const { AppearancePage } =
      await import("@forthepeople/platform/components/settings/appearance-page");

    return { Component: AppearancePage };
  },
};

export const accountRoute: RouteObject = {
  path: "account",
  lazy: async () => {
    const { AccountPage } = await import("@forthepeople/platform/components/account/account-page");

    return { Component: AccountPage };
  },
};

export function serverPathRoute({ name, serverPaths }: AppConfig): RouteObject {
  return {
    path: "*",
    loader: async ({ request }) => {
      const url = new URL(request.url);

      if (!serverPaths.some((serverPath) => serverPath.test(url.pathname))) {
        return redirect("/");
      }

      await reachServer(url, name);

      return null;
    },
    Component: () => null,
  };
}

export function syncAddressBar(router: DataRouter, addressablePaths: string[]): void {
  const addressable = new Set(addressablePaths);

  const sync = (location: Location) => {
    const url = addressable.has(location.pathname) ? createPath(location) : "/";

    if (url !== createPath(globalThis.location)) {
      globalThis.history.replaceState(null, "", url);
    }
  };

  sync(router.state.location);

  router.subscribe(({ location }) => {
    sync(location);
  });
}
