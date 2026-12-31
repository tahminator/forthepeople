import { FormError } from "@forthepeople/ui/components/form-error";
import { Button } from "@forthepeople/ui/components/ui/button";

import { useOpenSpotifyConnect } from "@/lib/queries/desktop-sign-in";
import { useWaitForSpotify } from "@/lib/queries/spotify";

export function DesktopConnect() {
  const open = useOpenSpotifyConnect();

  useWaitForSpotify(open.isSuccess);

  return (
    <div className="flex flex-col gap-4">
      {open.error === null ? null : (
        <FormError title="Couldn’t connect Spotify" error={open.error} />
      )}
      {open.isSuccess ? (
        <p className="text-center type-body text-muted-foreground">
          Finish connecting Spotify in your browser, then come back here. If it asks, sign in with
          the same Google account.
        </p>
      ) : null}
      <Button
        size="lg"
        variant={open.isSuccess ? "outline" : "default"}
        disabled={open.isPending}
        onClick={() => {
          open.mutate();
        }}
      >
        {open.isSuccess ? "Open the browser again" : "Connect Spotify"}
      </Button>
    </div>
  );
}
