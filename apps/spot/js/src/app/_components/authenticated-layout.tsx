import { AuthGate } from "@forthepeople/platform/components/auth-gate";
import { DetailListSkeleton, PageSkeleton } from "@forthepeople/ui/components/skeletons";

import { AppShell } from "@/app/_components/app-shell";
import { SpotifyGate } from "@/app/_components/spotify-gate";

const loading = (
  <PageSkeleton label="Loading spot" body={<DetailListSkeleton sections={[5, 3]} />} />
);

export function AuthenticatedLayout() {
  return (
    <AuthGate fallback={loading}>
      <SpotifyGate fallback={loading}>
        <AppShell />
      </SpotifyGate>
    </AuthGate>
  );
}
