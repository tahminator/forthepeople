import { QueryClientProvider } from "@tanstack/react-query";
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { RouterProvider } from "react-router/dom";

import "@/index.css";
import { markMacWindow } from "@/lib/desktop";
import { queryClient, router } from "@/router";

const container = document.querySelector("#root");

if (container === null) {
  throw new Error("Missing #root element");
}

markMacWindow();

createRoot(container).render(
  <StrictMode>
    <QueryClientProvider client={queryClient}>
      <RouterProvider router={router} />
    </QueryClientProvider>
  </StrictMode>,
);
