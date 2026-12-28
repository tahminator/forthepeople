import { createPath, redirect } from "react-router";
import type { DataRouter, Location, RouteObject } from "react-router";

import { LoginPage } from "@forthepeople/platform/components/login-page";
import type { AppConfig } from "@forthepeople/platform/lib/app-config";
import { reachServer } from "@forthepeople/platform/lib/pwa/server-path";

const sharedMovedPaths: Partial<Record<string, string>> = {
  "/apps": "/settings/apps",
  "/admin": "/settings/admin",
  "/terms": "/settings/terms",
};

export function initialEntry(movedPaths: Partial<Record<string, string>> = {}): string {
  const { pathname, search, hash } = globalThis.location;
  const moved = movedPaths[pathname] ?? sharedMovedPaths[pathname] ?? pathname;

  return `${moved}${search}${hash}`;
}

export const loginRoute: RouteObject = { path: "/login", Component: LoginPage };

export const consentRoute: RouteObject = {
  path: "/consent",
  lazy: async () => {
    const { ConsentPage } = await import("@forthepeople/platform/components/consent/consent-page");

    return { Component: ConsentPage };
  },
};

export const termsRoute: RouteObject = {
  path: "terms",
  lazy: async () => {
    const { SettingsTermsPage } =
      await import("@forthepeople/platform/components/terms/terms-page");

    return { Component: SettingsTermsPage };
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
  children: [
    {
      path: "terms",
      lazy: async () => {
        const { AccountTermsPage } =
          await import("@forthepeople/platform/components/terms/terms-page");

        return { Component: AccountTermsPage };
      },
    },
  ],
};

export const appsRoute: RouteObject = {
  path: "apps",
  lazy: async () => {
    const { AppsPage } = await import("@forthepeople/platform/components/apps/apps-page");

    return { Component: AppsPage };
  },
};

export const adminRoute: RouteObject = {
  path: "admin",
  lazy: async () => {
    const { AdminPage } = await import("@forthepeople/platform/components/admin/admin-page");

    return { Component: AdminPage };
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
  const addressable = new Set(["/consent", ...addressablePaths]);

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
