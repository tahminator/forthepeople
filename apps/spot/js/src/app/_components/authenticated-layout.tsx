import { AuthGate } from "@forthepeople/platform/components/auth-gate";

import { AppShell } from "@/app/_components/app-shell";
import { LoadingScreen } from "@/app/_components/loading-screen";
import { SpotifyGate } from "@/app/_components/spotify-gate";
import { useAccessCheck } from "@/lib/queries/access";

const loading = <LoadingScreen />;

function CheckedAppShell() {
  useAccessCheck();

  return <AppShell />;
}

export function AuthenticatedLayout() {
  return (
    <AuthGate fallback={loading}>
      <SpotifyGate fallback={loading}>
        <CheckedAppShell />
      </SpotifyGate>
    </AuthGate>
  );
}
