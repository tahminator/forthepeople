import { createMemoryRouter } from "react-router";

import { createQueryClient } from "@forthepeople/platform/lib/query-client";
import {
  accountRoute,
  adminRoute,
  appearanceRoute,
  appsRoute,
  consentRoute,
  initialEntry,
  loginRoute,
  serverPathRoute,
  syncAddressBar,
  termsRoute,
} from "@forthepeople/platform/lib/router";

import { appConfig } from "@/app-config";
import { AuthenticatedLayout } from "@/app/_components/authenticated-layout";
import { RootLayout } from "@/app/_components/root-layout";
import { musicRoutes } from "@/app/music-routes";
import { RouteError } from "@/components/route-error";
import { warmUp, watchSpotify } from "@/lib/queries/spotify";

export const queryClient = createQueryClient({ router: () => router, config: appConfig });

watchSpotify(queryClient);

export const router = createMemoryRouter(
  [
    {
      Component: RootLayout,
      ErrorBoundary: RouteError,
      children: [
        loginRoute,
        consentRoute,
        {
          Component: AuthenticatedLayout,
          ErrorBoundary: RouteError,
          children: [
            ...musicRoutes,
            {
              path: "/settings",
              lazy: async () => {
                const { SettingsPage } = await import("@/app/settings/settings.Page");

                return { Component: SettingsPage };
              },
              children: [
                {
                  path: "spotify",
                  lazy: async () => {
                    const { SpotifySettingsPage } = await import("@/app/settings/spotify.Page");

                    return { Component: SpotifySettingsPage };
                  },
                },
                {
                  path: "notifications",
                  lazy: async () => {
                    const { NotificationsPage } = await import("@/app/settings/notifications.Page");

                    return { Component: NotificationsPage };
                  },
                },
                appearanceRoute,
                accountRoute,
                appsRoute,
                adminRoute,
                termsRoute,
              ],
            },
          ],
        },
        serverPathRoute(appConfig),
      ],
    },
  ],
  { initialEntries: [initialEntry()] },
);

if (router.state.location.pathname !== "/consent") {
  warmUp(queryClient);
}

syncAddressBar(router, []);
