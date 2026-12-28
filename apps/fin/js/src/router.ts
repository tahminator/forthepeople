import { createMemoryRouter } from "react-router";

import { createQueryClient } from "@forthepeople/platform/lib/query-client";
import {
  accountRoute,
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
import { connectionsRoute } from "@/app/connections/connections-route";
import { homeRoute } from "@/app/home-route";
import { investmentsRoute } from "@/app/investments/investments-route";
import { transactionsRoute } from "@/app/transactions/transactions-route";

export const queryClient = createQueryClient({ router: () => router, config: appConfig });

export const router = createMemoryRouter(
  [
    {
      Component: RootLayout,
      children: [
        loginRoute,
        consentRoute,
        {
          Component: AuthenticatedLayout,
          children: [
            homeRoute,
            connectionsRoute,
            {
              path: "/connections/oauth",
              lazy: async () => {
                const { OAuthReturnPage } = await import("@/app/connections/oauth.Page");

                return { Component: OAuthReturnPage };
              },
            },
            transactionsRoute,
            {
              path: "/budgets",
              lazy: async () => {
                const { BudgetsPage } = await import("@/app/budgets/budgets.Page");

                return { Component: BudgetsPage };
              },
              children: [
                {
                  path: ":budgetId",
                  lazy: async () => {
                    const { BudgetPage } = await import("@/app/budgets/budget.Page");

                    return { Component: BudgetPage };
                  },
                  children: [
                    {
                      path: ":transactionId",
                      lazy: async () => {
                        const { TransactionDetailPage } =
                          await import("@/app/transactions/transaction-detail.Page");

                        return { Component: TransactionDetailPage };
                      },
                    },
                  ],
                },
              ],
            },
            investmentsRoute,
            {
              path: "/settings",
              lazy: async () => {
                const { SettingsPage } = await import("@/app/settings/settings.Page");

                return { Component: SettingsPage };
              },
              children: [
                {
                  path: "keys",
                  lazy: async () => {
                    const { KeysPage } = await import("@/app/settings/keys/keys.Page");

                    return { Component: KeysPage };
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
                appearanceRoute,
                accountRoute,
                appsRoute,
                {
                  path: "admin",
                  lazy: async () => {
                    const { UsersPage } = await import("@/app/settings/admin/users.Page");

                    return { Component: UsersPage };
                  },
                },
              ],
            },
            termsRoute,
          ],
        },
        serverPathRoute(appConfig),
      ],
    },
  ],
  { initialEntries: [initialEntry({ "/keys": "/settings/keys" })] },
);

syncAddressBar(router, ["/connections/oauth"]);
