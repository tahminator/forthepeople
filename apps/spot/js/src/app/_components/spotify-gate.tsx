import type { ReactNode } from "react";

import { useQueryCache } from "@forthepeople/platform/lib/hooks/use-query-cache";
import { useMe } from "@forthepeople/platform/lib/queries/me";
import { ErrorState } from "@forthepeople/ui/components/error-state";

import { ConnectShell } from "@/app/_components/connect/connect-shell";
import { musicCache } from "@/lib/music-cache";
import { useSpotifyStatus } from "@/lib/queries/spotify";

interface SpotifyGateProps {
  fallback: ReactNode;
  children: ReactNode;
}

export function SpotifyGate({ fallback, children }: SpotifyGateProps) {
  const userId = useMe().data?.id;
  const status = useSpotifyStatus();

  const cacheReady = useQueryCache(musicCache, userId);

  if (!cacheReady) {
    return fallback;
  }

  if (status.data?.account !== undefined) {
    return children;
  }

  if (status.isPending || (status.isFetching && !status.isFetchedAfterMount)) {
    return fallback;
  }

  if (status.isError) {
    return (
      <ErrorState
        title="Couldn’t check your Spotify"
        error={status.error}
        onRetry={status.refetch}
      />
    );
  }

  return <ConnectShell />;
}
