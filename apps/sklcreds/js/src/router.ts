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
import { HomePage } from "@/app/home.Page";
import { RouteError } from "@/components/route-error";

export const queryClient = createQueryClient({ router: () => router, config: appConfig });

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
            { path: "/", Component: HomePage },
            {
              path: "/settings",
              lazy: async () => {
                const { SettingsPage } = await import("@/app/settings/settings.Page");

                return { Component: SettingsPage };
              },
              children: [appearanceRoute, accountRoute, appsRoute, adminRoute],
            },
            termsRoute,
          ],
        },
        serverPathRoute(appConfig),
      ],
    },
  ],
  { initialEntries: [initialEntry()] },
);

syncAddressBar(router, []);
