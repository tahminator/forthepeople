import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";

import { TextSizeProvider } from "@forthepeople/ui/components/text-size-provider";
import { ThemeProvider } from "@forthepeople/ui/components/theme-provider";

import { HomePage } from "@/app/home.Page";

import "@/index.css";

const container = document.querySelector("#root");

if (container === null) {
  throw new Error("Missing #root element");
}

const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });

createRoot(container).render(
  <StrictMode>
    <QueryClientProvider client={queryClient}>
      <ThemeProvider storageKey="spot-theme">
        <TextSizeProvider storageKey="spot-text-size">
          <HomePage />
        </TextSizeProvider>
      </ThemeProvider>
    </QueryClientProvider>
  </StrictMode>,
);
