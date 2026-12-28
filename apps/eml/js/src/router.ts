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
import { HomePage } from "@/app/home.Page";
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
            { path: "/", Component: HomePage },
            {
              path: "/settings",
              lazy: async () => {
                const { SettingsPage } = await import("@/app/settings/settings.Page");

                return { Component: SettingsPage };
              },
              children: [
                {
                  path: "notifications",
                  lazy: async () => {
                    const { NotificationsPage } =
                      await import("@/app/settings/notifications/notifications.Page");

                    return { Component: NotificationsPage };
                  },
                },
                appearanceRoute,
                {
                  path: "storage",
                  lazy: async () => {
                    const { StoragePage } = await import("@/app/settings/storage/storage.Page");

                    return { Component: StoragePage };
                  },
                },
                {
                  path: "signatures",
                  lazy: async () => {
                    const { SignaturesPage } =
                      await import("@/app/settings/signatures/signatures.Page");

                    return { Component: SignaturesPage };
                  },
                },
                accountRoute,
                appsRoute,
                adminRoute,
                termsRoute,
                {
                  path: "cal",
                  lazy: async () => {
                    const { CalPage } = await import("@/app/settings/cal/cal.Page");

                    return { Component: CalPage };
                  },
                },
                {
                  path: "mailboxes",
                  loader: () => redirect("/settings"),
                },
                {
                  path: "mailboxes/new",
                  lazy: async () => {
                    const { AddMailboxPage } = await import("@/app/settings/mailboxes/new.Page");

                    return { Component: AddMailboxPage };
                  },
                },
                {
                  path: "mailboxes/:mailboxId",
                  lazy: async () => {
                    const { MailboxPage } = await import("@/app/settings/mailboxes/mailbox.Page");

                    return { Component: MailboxPage };
                  },
                },
              ],
            },
            {
              path: "/threads/:threadId",
              lazy: async () => {
                const { ThreadPage } = await import("@/app/threads/thread.Page");

                return { Component: ThreadPage };
              },
            },
            {
              path: "/compose",
              lazy: async () => {
                const { ComposePage } = await import("@/app/compose/compose.Page");

                return { Component: ComposePage };
              },
              children: [
                { index: true, loader: () => redirect("/compose/new") },
                {
                  path: "new",
                  lazy: async () => {
                    const { NewDraftPage } = await import("@/app/compose/new.Page");

                    return { Component: NewDraftPage };
                  },
                },
                {
                  path: ":draftId",
                  lazy: async () => {
                    const { DraftPage } = await import("@/app/compose/draft.Page");

                    return { Component: DraftPage };
                  },
                },
              ],
            },
            {
              path: "/drafts",
              lazy: async () => {
                const { DraftsPage } = await import("@/app/drafts/drafts.Page");

                return { Component: DraftsPage };
              },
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
