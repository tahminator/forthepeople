import { MutationCache, QueryCache, QueryClient } from "@tanstack/react-query";
import type { DataRouter } from "react-router";

import type { AppConfig } from "@forthepeople/platform/lib/app-config";
import { problemStatus } from "@forthepeople/ui/lib/errors";

const maxRetries = 2;

function shouldRetry(failureCount: number, error: unknown): boolean {
  const status = problemStatus(error);
  const clientError = status !== null && status >= 400 && status < 500;

  return !clientError && failureCount < maxRetries;
}

interface QueryClientOptions {
  router: () => DataRouter;
  config: AppConfig;
  gcTime?: number;
}

export function createQueryClient({ router, config, gcTime }: QueryClientOptions) {
  const queryClient: QueryClient = new QueryClient({
    queryCache: new QueryCache({ onError: handleError }),
    mutationCache: new MutationCache({ onError: handleError }),
    defaultOptions: {
      queries: {
        staleTime: 30_000,
        ...(gcTime === undefined ? {} : { gcTime }),
        retry: shouldRetry,
      },
      mutations: {
        retry: false,
      },
    },
  });

  function handleError(error: unknown) {
    if (problemStatus(error) !== 401 || router().state.location.pathname === "/consent") {
      return;
    }

    queryClient.clear();
    void config.account.clearLocalData?.();

    void router().navigate("/login", { replace: true });
  }

  return queryClient;
}
