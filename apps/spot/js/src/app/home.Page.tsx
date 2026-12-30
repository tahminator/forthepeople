import { ErrorState } from "@forthepeople/ui/components/error-state";
import { useTheme } from "@forthepeople/ui/components/theme-provider";
import { Toaster } from "@forthepeople/ui/components/ui/sonner";

import { PlayerView } from "@/app/_components/player-view";
import { SignIn } from "@/app/_components/sign-in";
import { WaitingForBrowser } from "@/app/_components/waiting-for-browser";
import type { Session } from "@/lib/api";
import { useSession } from "@/lib/queries/session";

function SessionView({ session }: { session: Session }) {
  if (session.status === "signed_in") {
    return <PlayerView />;
  }

  return session.status === "waiting" ? <WaitingForBrowser /> : <SignIn session={session} />;
}

export function HomePage() {
  const { resolved } = useTheme();
  const session = useSession();

  return (
    <>
      {session.isError ? <ErrorState error={session.error} onRetry={session.refetch} /> : null}
      {session.data === undefined ? null : <SessionView session={session.data} />}
      <Toaster theme={resolved} position="top-center" />
    </>
  );
}
