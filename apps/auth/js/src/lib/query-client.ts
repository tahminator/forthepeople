import { QueryClient } from "@tanstack/react-query";

import { problemStatus } from "@forthepeople/ui/lib/errors";

const maxRetries = 2;

function shouldRetry(failureCount: number, error: unknown): boolean {
  const status = problemStatus(error);
  const clientError = status !== null && status >= 400 && status < 500;

  return !clientError && failureCount < maxRetries;
}

export const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 30_000,
      retry: shouldRetry,
    },
    mutations: {
      retry: false,
    },
  },
});
