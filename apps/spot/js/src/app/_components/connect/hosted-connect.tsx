import { useSearchParams } from "react-router";

import { Alert, AlertDescription, AlertTitle } from "@forthepeople/ui/components/ui/alert";
import { Button } from "@forthepeople/ui/components/ui/button";

const errorMessages: Partial<Record<string, string>> = {
  denied: "You didn’t allow spot to use your Spotify account.",
  not_allowed:
    "This Spotify account isn’t on the app’s user list. Ask the operator to add it in Spotify’s developer dashboard.",
  unavailable: "Spotify didn’t answer. Try again in a minute.",
};

export function HostedConnect() {
  const [searchParams] = useSearchParams();
  const error = searchParams.get("error");

  return (
    <div className="flex flex-col gap-4">
      {error === null ? null : (
        <Alert variant="destructive" className="rounded-2xl">
          <AlertTitle>Couldn’t connect Spotify</AlertTitle>
          <AlertDescription>
            {errorMessages[error] ?? "Spotify sign-in didn’t finish. Try again."}
          </AlertDescription>
        </Alert>
      )}
      <Button
        size="lg"
        onClick={() => {
          globalThis.location.assign("/spotify/start");
        }}
      >
        Connect Spotify
      </Button>
    </div>
  );
}
