import { createMemoryRouter, createPath, redirect } from "react-router";
import type { Location } from "react-router";

import { AuthenticatedLayout } from "@/app/_components/authenticated-layout";
import { RootLayout } from "@/app/_components/root-layout";
import { LoginPage } from "@/app/login.Page";
import { WeekPage } from "@/app/week.Page";
import { RouteError } from "@/components/route-error";
import { clearAllEventCaches } from "@/lib/event-cache";
import { isServerPath, reachServer } from "@/lib/pwa/server-path";
import { createQueryClient } from "@/lib/query-client";

export const queryClient = createQueryClient(() => {
  if (router.state.location.pathname === "/consent") {
    return;
  }

  queryClient.clear();
  void clearAllEventCaches();

  void router.navigate("/login", { replace: true });
});

const { pathname, search, hash } = globalThis.location;

const movedPaths: Partial<Record<string, string>> = {
  "/apps": "/settings/apps",
  "/admin": "/settings/admin",
};

export const router = createMemoryRouter(
  [
    {
      Component: RootLayout,
      ErrorBoundary: RouteError,
      children: [
        { path: "/login", Component: LoginPage },
        {
          path: "/consent",
          lazy: async () => {
            const { ConsentPage } = await import("@/app/consent/consent.Page");

            return { Component: ConsentPage };
          },
        },
        {
          Component: AuthenticatedLayout,
          ErrorBoundary: RouteError,
          children: [
            { path: "/", Component: WeekPage },
            {
              path: "/schedule",
              lazy: async () => {
                const { SchedulePage } = await import("@/app/schedule.Page");

                return { Component: SchedulePage };
              },
            },
            {
              path: "/day",
              lazy: async () => {
                const { DayPage } = await import("@/app/day.Page");

                return { Component: DayPage };
              },
            },
            {
              path: "/three-day",
              lazy: async () => {
                const { ThreeDayPage } = await import("@/app/three-day.Page");

                return { Component: ThreeDayPage };
              },
            },
            {
              path: "/week",
              loader: ({ request }) => redirect(`/${new URL(request.url).search}`),
            },
            {
              path: "/month",
              lazy: async () => {
                const { MonthPage } = await import("@/app/month.Page");

                return { Component: MonthPage };
              },
            },
            {
              path: "/events/:eventId",
              lazy: async () => {
                const { EventPage } = await import("@/app/events/event.Page");

                return { Component: EventPage };
              },
            },
            {
              path: "/compose/new",
              lazy: async () => {
                const { NewComposePage } = await import("@/app/compose/new.Page");

                return { Component: NewComposePage };
              },
            },
            {
              path: "/compose/:draftId",
              lazy: async () => {
                const { DraftComposePage } = await import("@/app/compose/draft.Page");

                return { Component: DraftComposePage };
              },
            },
            {
              path: "/drafts",
              lazy: async () => {
                const { DraftsPage } = await import("@/app/drafts/drafts.Page");

                return { Component: DraftsPage };
              },
            },
            {
              path: "/search",
              lazy: async () => {
                const { SearchPage } = await import("@/app/search/search.Page");

                return { Component: SearchPage };
              },
            },
            {
              path: "/settings",
              lazy: async () => {
                const { SettingsPage } = await import("@/app/settings/settings.Page");

                return { Component: SettingsPage };
              },
              children: [
                {
                  path: "accounts/new",
                  lazy: async () => {
                    const { AddAccountPage } = await import("@/app/settings/accounts/new.Page");

                    return { Component: AddAccountPage };
                  },
                },
                {
                  path: "accounts/:accountId",
                  lazy: async () => {
                    const { AccountDetailPage } =
                      await import("@/app/settings/accounts/account.Page");

                    return { Component: AccountDetailPage };
                  },
                },
                {
                  path: "notifications",
                  lazy: async () => {
                    const { NotificationsPage } =
                      await import("@/app/settings/notifications/notifications.Page");

                    return { Component: NotificationsPage };
                  },
                },
                {
                  path: "appearance",
                  lazy: async () => {
                    const { AppearancePage } =
                      await import("@/app/settings/appearance/appearance.Page");

                    return { Component: AppearancePage };
                  },
                },
                {
                  path: "storage",
                  lazy: async () => {
                    const { StoragePage } = await import("@/app/settings/storage/storage.Page");

                    return { Component: StoragePage };
                  },
                },
                {
                  path: "account",
                  lazy: async () => {
                    const { AccountPage } = await import("@/app/settings/account/account.Page");

                    return { Component: AccountPage };
                  },
                },
                {
                  path: "apps",
                  lazy: async () => {
                    const { AppsPage } = await import("@/app/settings/apps/apps.Page");

                    return { Component: AppsPage };
                  },
                },
                {
                  path: "admin",
                  lazy: async () => {
                    const { AdminPage } = await import("@/app/settings/admin/admin.Page");

                    return { Component: AdminPage };
                  },
                },
                {
                  path: "accounts",
                  loader: () => redirect("/settings"),
                },
              ],
            },
            {
              path: "/terms",
              lazy: async () => {
                const { TermsPage } = await import("@/app/terms/terms.Page");

                return { Component: TermsPage };
              },
            },
          ],
        },
        {
          path: "*",
          loader: async ({ request }) => {
            const url = new URL(request.url);

            if (!isServerPath(url.pathname)) {
              return redirect("/");
            }

            await reachServer(url);

            return null;
          },
          Component: () => null,
        },
      ],
    },
  ],
  { initialEntries: [`${movedPaths[pathname] ?? pathname}${search}${hash}`] },
);

const addressablePaths = new Set(["/consent"]);

function syncAddressBar(location: Location) {
  const url = addressablePaths.has(location.pathname) ? createPath(location) : "/";

  if (url !== createPath(globalThis.location)) {
    globalThis.history.replaceState(null, "", url);
  }
}

syncAddressBar(router.state.location);

router.subscribe(({ location }) => {
  syncAddressBar(location);
});
