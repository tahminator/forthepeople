import { ErrorState } from "@forthepeople/ui/components/error-state";
import { problemStatus } from "@forthepeople/ui/lib/errors";

import { ConnectMessage, ConnectSkeleton } from "@/app/connect/_components/connect-frame";
import { ConnectView } from "@/app/connect/_components/connect-view";
import { appForResource, consentFor } from "@/lib/app-consent";
import { useAuthorizationRequest } from "@/lib/queries/oauth";
import type { Me } from "@/lib/types/api";

export function ConnectRequest({ requestId, me }: { requestId: string; me: Me }) {
  const authorization = useAuthorizationRequest(requestId);

  if (authorization.isPending) {
    return <ConnectSkeleton />;
  }

  if (authorization.isError) {
    if (problemStatus(authorization.error) === 404) {
      return (
        <ConnectMessage
          title="This request expired"
          description="Requests last 10 minutes and can be answered once. Start again from your AI app."
        />
      );
    }

    return (
      <ErrorState
        title="Couldn’t load this request"
        error={authorization.error}
        onRetry={authorization.refetch}
      />
    );
  }

  const app = appForResource(me.apps, authorization.data.resource);
  const consent = app === undefined ? undefined : consentFor(app.app);

  if (app === undefined || consent === undefined) {
    return (
      <ConnectMessage
        title="You can’t connect this app"
        description={`${new URL(authorization.data.resource).host} isn’t one of your apps. Ask an admin for access, then start again.`}
      />
    );
  }

  return (
    <ConnectView
      requestId={requestId}
      app={app}
      consent={consent}
      authorization={authorization.data}
    />
  );
}
