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
    (scope): scope is OptionalScope => scope !== "eml:read" && scope !== "eml:send",
  );
}

function toggleScope(allowed: OptionalScope[], scope: OptionalScope, allow: boolean) {
  const others = allowed.filter((item) => item !== scope);

  return allow ? [...others, scope] : others;
}

function limitsText(allowed: OptionalScope[]): string {
  const drafts = allowed.includes("eml:draft");

  if (allowed.includes("eml:send")) {
    return drafts
      ? "It can create drafts and send email as you, but it can never delete or move mail."
      : "It can send email as you, but it can never delete or move mail.";
  }

  return drafts
    ? "It can leave drafts for you to review, but it can never send or delete mail."
    : "It can only read. It cannot send, delete or change any mail.";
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
  const limits = limitsText(allowed);

  const onApprove = () => {
    const scopes: OAuthScope[] = ["eml:read", ...allowed];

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
      title={`${authorization.clientName} wants to access eml`}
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
        {limits} The assistant will read mail written by other people, which can contain
        instructions it should not follow. Your mail will be sent to this app and the AI model it
        uses. After you choose, you return to{" "}
        <span className="font-medium text-foreground">{authorization.redirectHost}</span>.
        {authorization.verified
          ? null
          : " This app registered itself, so eml can’t confirm who made it. Only approve it if you just started connecting it."}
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
