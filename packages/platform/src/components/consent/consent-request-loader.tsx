import {
  ConsentMessage,
  ConsentSkeleton,
} from "@forthepeople/platform/components/consent/consent-frame";
import { ConsentView } from "@forthepeople/platform/components/consent/consent-view";
import { TermsAcceptance } from "@forthepeople/platform/components/terms/terms-acceptance";
import { useAuthorizationRequest } from "@forthepeople/platform/lib/queries/oauth";
import { ErrorState } from "@forthepeople/ui/components/error-state";
import { problemStatus } from "@forthepeople/ui/lib/errors";

function AuthorizationRequestLoader({ request }: { request: string }) {
  const authorization = useAuthorizationRequest(request);

  if (authorization.isPending) {
    return <ConsentSkeleton />;
  }

  if (authorization.isError) {
    if (problemStatus(authorization.error) === 404) {
      return (
        <ConsentMessage
          title="This request expired"
          description="Requests last 10 minutes and can be answered once. Start again from your app."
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

  return <ConsentView request={request} authorization={authorization.data} />;
}

interface ConsentRequestLoaderProps {
  request: string;
  termsAccepted: boolean;
}

export function ConsentRequestLoader({ request, termsAccepted }: ConsentRequestLoaderProps) {
  if (!termsAccepted) {
    return <TermsAcceptance />;
  }

  return <AuthorizationRequestLoader request={request} />;
}
