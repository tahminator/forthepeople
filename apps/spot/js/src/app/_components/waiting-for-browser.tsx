import { Button } from "@forthepeople/ui/components/ui/button";

import { SignInLayout } from "@/app/_components/sign-in-layout";
import { useSignOut } from "@/lib/queries/session";

export function WaitingForBrowser() {
  const cancel = useSignOut();

  return (
    <SignInLayout tagline="Finish signing in to Spotify in your browser, then come back here.">
      <Button
        variant="outline"
        size="lg"
        disabled={cancel.isPending}
        onClick={() => {
          cancel.mutate();
        }}
      >
        Cancel
      </Button>
    </SignInLayout>
  );
}
