import { createMemoryRouter, createPath, redirect } from "react-router";
import type { Location } from "react-router";

import { AuthenticatedLayout } from "@/app/_components/authenticated-layout";
import { RootLayout } from "@/app/_components/root-layout";
import { HomePage } from "@/app/home.Page";
import { LoginPage } from "@/app/login.Page";
import { createQueryClient } from "@/lib/query-client";

export const queryClient = createQueryClient(() => {
  queryClient.clear();

  void router.navigate("/login", { replace: true });
});

const { pathname, search, hash } = globalThis.location;

const movedPaths: Partial<Record<string, string>> = {
  "/admin": "/settings/admin",
};

export const router = createMemoryRouter(
  [
    {
      Component: RootLayout,
      children: [
        { path: "/login", Component: LoginPage },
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
                  path: "admin",
                  lazy: async () => {
                    const { AdminPage } = await import("@/app/settings/admin/admin.Page");

                    return { Component: AdminPage };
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
              path: "/terms",
              lazy: async () => {
                const { TermsPage } = await import("@/app/terms/terms.Page");

                return { Component: TermsPage };
              },
            },
          ],
        },
      ],
    },
  ],
  { initialEntries: [`${movedPaths[pathname] ?? pathname}${search}${hash}`] },
);

const addressablePaths = new Set<string>();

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
