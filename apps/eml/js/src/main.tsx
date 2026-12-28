import { QueryClientProvider } from "@tanstack/react-query";
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { RouterProvider } from "react-router/dom";

import { followNotificationLinks } from "@forthepeople/platform/lib/pwa/follow-notification-links";

import "@/index.css";
import { restoreBootCache } from "@/lib/boot-cache";
import { queryClient, router } from "@/router";

const container = document.querySelector("#root");

if (container === null) {
  throw new Error("Missing #root element");
}

followNotificationLinks(router);

await restoreBootCache(queryClient, AbortSignal.timeout(600)).catch(() => null);

createRoot(container).render(
  <StrictMode>
    <QueryClientProvider client={queryClient}>
      <RouterProvider router={router} />
    </QueryClientProvider>
  </StrictMode>,
);
