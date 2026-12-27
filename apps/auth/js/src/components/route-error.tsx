import { useRouteError } from "react-router";

import { ErrorState } from "@forthepeople/ui/components/error-state";

import { isChunkLoadError, reloadOnceForChunk } from "@/lib/chunk-reload";

export function RouteError() {
  const error = useRouteError();

  if (isChunkLoadError(error) && reloadOnceForChunk()) {
    return null;
  }

  return (
    <div className="flex min-h-dvh flex-col justify-center px-4 pt-[env(safe-area-inset-top)]">
      <ErrorState
        title="Something went wrong"
        error={error}
        onRetry={() => {
          globalThis.location.reload();

          return Promise.resolve();
        }}
      />
    </div>
  );
}
