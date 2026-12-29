import { createMemoryRouter, redirect } from "react-router";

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
import { WeekPage } from "@/app/week.Page";
import { RouteError } from "@/components/route-error";

export const queryClient = createQueryClient({
  router: () => router,
  config: appConfig,
  gcTime: 86_400_000,
});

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
              path: "/tasks",
              lazy: async () => {
                const { TasksPage } = await import("@/app/tasks/tasks.Page");

                return { Component: TasksPage };
              },
            },
            {
              path: "/tasks/:accountId/:listId/:taskId",
              lazy: async () => {
                const { TaskPage } = await import("@/app/tasks/task.Page");

                return { Component: TaskPage };
              },
            },
            { path: "/compose/new", loader: () => redirect("/") },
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
                  path: "places",
                  lazy: async () => {
                    const { PlacesPage } = await import("@/app/settings/places/places.Page");

                    return { Component: PlacesPage };
                  },
                },
                {
                  path: "home",
                  loader: () => redirect("/settings/places"),
                },
                appearanceRoute,
                {
                  path: "storage",
                  lazy: async () => {
                    const { StoragePage } = await import("@/app/settings/storage/storage.Page");

                    return { Component: StoragePage };
                  },
                },
                accountRoute,
                appsRoute,
                adminRoute,
                termsRoute,
                {
                  path: "accounts",
                  loader: () => redirect("/settings"),
                },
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

syncAddressBar(router, []);
