import { createBrowserRouter, redirect } from "react-router";

import { AuthenticatedLayout } from "@/app/_components/authenticated-layout";
import { RootLayout } from "@/app/_components/root-layout";
import { ContinuePage } from "@/app/consent/consent.Page";
import { HomePage } from "@/app/home.Page";
import { LoginPage } from "@/app/login.Page";
import { RouteError } from "@/components/route-error";

export const router = createBrowserRouter([
  {
    Component: RootLayout,
    ErrorBoundary: RouteError,
    children: [
      { path: "/login", Component: LoginPage },
      { path: "/consent", Component: ContinuePage },
      {
        path: "/connect",
        lazy: async () => {
          const { ConnectPage } = await import("@/app/connect/connect.Page");

          return { Component: ConnectPage };
        },
      },
      {
        Component: AuthenticatedLayout,
        children: [
          { path: "/", Component: HomePage },
          {
            path: "/apps",
            lazy: async () => {
              const { AppsPage } = await import("@/app/apps/apps.Page");

              return { Component: AppsPage };
            },
          },
          {
            path: "/admin",
            lazy: async () => {
              const { AdminPage } = await import("@/app/admin/admin.Page");

              return { Component: AdminPage };
            },
          },
        ],
      },
      { path: "*", loader: () => redirect("/") },
    ],
  },
]);
