import { useState } from "react";
import { toast } from "sonner";

import { ConsentFrame } from "@/app/consent/_components/consent-frame";
import { ScopeList } from "@/app/consent/_components/scope-list";
import type { OptionalScope } from "@/app/consent/_components/scope-list";
import { VerificationBadge } from "@/app/consent/_components/verification-badge";
import { Button } from "@/components/ui/button";
import { Spinner } from "@/components/ui/spinner";
import { errorMessage } from "@/lib/errors";
import { useApproveAuthorization, useDenyAuthorization } from "@/lib/queries/oauth";
import type { ConsentRequest, OAuthScope } from "@/lib/types/api";

interface ConsentViewProps {
  request: string;
  authorization: ConsentRequest;
}

function returnToApp(redirectTo: string) {
  globalThis.location.assign(redirectTo);
}

function initialAllowed(requested: OAuthScope[]): OptionalScope[] {
  return requested.filter(
    (scope): scope is OptionalScope =>
      scope !== "cal:read" && scope !== "cal:write" && scope !== "cal:embed",
  );
}

function toggleScope(allowed: OptionalScope[], scope: OptionalScope, allow: boolean) {
  const others = allowed.filter((item) => item !== scope);

  return allow ? [...others, scope] : others;
}

function limitsText(requested: OAuthScope[], allowed: OptionalScope[]): string {
  if (requested.includes("cal:embed")) {
    return "It can embed single events from your invites and submit RSVPs from those cards.";
  }

  const drafts = allowed.includes("cal:draft");

  if (allowed.includes("cal:write")) {
    return drafts
      ? "It can create drafts and edit or answer events as you, but it can never delete events."
      : "It can create, update and answer events as you, but it can never delete events.";
  }

  return drafts
    ? "It can leave drafts for you to review, but it can never save or delete events."
    : "It can only read. It cannot create, edit, answer or delete any events.";
}

function showFailure(title: string) {
  return (error: unknown) => {
    toast.error(title, { description: errorMessage(error) });
  };
}

export function ConsentView({ request, authorization }: ConsentViewProps) {
  const [allowed, setAllowed] = useState(() => initialAllowed(authorization.scopes));
  const approve = useApproveAuthorization();
  const deny = useDenyAuthorization();
  const busy = approve.isPending || deny.isPending || approve.isSuccess || deny.isSuccess;
  const path = { requestId: request };
  const limits = limitsText(authorization.scopes, allowed);

  const onApprove = () => {
    const scopes: OAuthScope[] = authorization.scopes.includes("cal:embed")
      ? ["cal:embed"]
      : ["cal:read", ...allowed];

    approve.mutate(
      { params: { path }, body: { scopes } },
      {
        onSuccess: (data) => {
          returnToApp(data.redirectTo);
        },
        onError: showFailure("Couldn’t approve"),
      },
    );
  };

  const onDeny = () => {
    deny.mutate(
      { params: { path } },
      {
        onSuccess: (data) => {
          returnToApp(data.redirectTo);
        },
        onError: showFailure("Couldn’t deny"),
      },
    );
  };

  return (
    <ConsentFrame
      title={`${authorization.clientName} wants to access cal`}
      subtitle={<VerificationBadge authorization={authorization} />}
    >
      <ScopeList
        requested={authorization.scopes}
        allowed={allowed}
        onAllowedChange={(scope, allow) => {
          setAllowed((current) => toggleScope(current, scope, allow));
        }}
      />

      <p className="px-1 type-footnote text-muted-foreground">
        {limits} The assistant will read events written by other people, which can contain
        instructions it should not follow. Your events will be sent to this app and the AI model it
        uses. After you choose, you return to{" "}
        <span className="font-medium text-foreground">{authorization.redirectHost}</span>.
        {authorization.verified
          ? null
          : " This app registered itself, so cal can’t confirm who made it. Only approve it if you just started connecting it."}
      </p>

      <div className="grid grid-cols-2 gap-3">
        <Button size="lg" variant="outline" disabled={busy} onClick={onDeny}>
          {deny.isPending ? <Spinner /> : null}
          Deny
        </Button>
        <Button size="lg" disabled={busy} onClick={onApprove}>
          {approve.isPending ? <Spinner /> : null}
          Approve
        </Button>
      </div>
    </ConsentFrame>
  );
}
