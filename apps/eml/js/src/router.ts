import { createMemoryRouter, createPath, redirect } from "react-router";
import type { Location } from "react-router";

import { AuthenticatedLayout } from "@/app/_components/authenticated-layout";
import { RootLayout } from "@/app/_components/root-layout";
import { HomePage } from "@/app/home.Page";
import { LoginPage } from "@/app/login.Page";
import { clearAllMailCaches } from "@/lib/mail-cache";
import { isServerPath, reachServer } from "@/lib/pwa/server-path";
import { createQueryClient } from "@/lib/query-client";

export const queryClient = createQueryClient(() => {
  if (router.state.location.pathname === "/consent") {
    return;
  }

  queryClient.clear();
  void clearAllMailCaches();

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
                  path: "signatures",
                  lazy: async () => {
                    const { SignaturesPage } =
                      await import("@/app/settings/signatures/signatures.Page");

                    return { Component: SignaturesPage };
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
