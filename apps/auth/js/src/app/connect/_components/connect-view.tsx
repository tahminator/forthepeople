import { ShieldAlertIcon, ShieldCheckIcon } from "lucide-react";
import { useState } from "react";

import { Badge } from "@forthepeople/ui/components/ui/badge";

import { ConnectActions } from "@/app/connect/_components/connect-actions";
import { ConnectFrame } from "@/app/connect/_components/connect-frame";
import { ScopeList } from "@/app/connect/_components/scope-list";
import type { AppConsent } from "@/lib/app-consent";
import type { AppAccess, ConsentRequest, OAuthScope } from "@/lib/types/api";

function initialAllowed(consent: AppConsent, requested: OAuthScope[]): OAuthScope[] {
  return consent.optionalScopes
    .filter((option) => option.defaultAllowed && requested.includes(option.scope))
    .map((option) => option.scope);
}

function toggleScope(allowed: OAuthScope[], scope: OAuthScope, allow: boolean) {
  const others = allowed.filter((item) => item !== scope);

  return allow ? [...others, scope] : others;
}

function VerificationBadge({ authorization }: { authorization: ConsentRequest }) {
  if (authorization.verified) {
    return (
      <Badge variant="secondary" className="gap-1">
        <ShieldCheckIcon className="size-3.5" />
        Verified: {authorization.clientHost}
      </Badge>
    );
  }

  return (
    <Badge variant="destructive" className="gap-1">
      <ShieldAlertIcon className="size-3.5" />
      Unverified app
    </Badge>
  );
}

interface ConnectViewProps {
  requestId: string;
  app: AppAccess;
  consent: AppConsent;
  authorization: ConsentRequest;
}

export function ConnectView({ requestId, app, consent, authorization }: ConnectViewProps) {
  const [allowed, setAllowed] = useState(() => initialAllowed(consent, authorization.scopes));
  const exclusive =
    consent.exclusiveScope !== undefined &&
    authorization.scopes.includes(consent.exclusiveScope.scope)
      ? consent.exclusiveScope
      : null;
  const limits = exclusive === null ? consent.limits(allowed) : exclusive.limits;
  const approved = exclusive === null ? [consent.readScope, ...allowed] : [exclusive.scope];

  return (
    <ConnectFrame
      logo={`${app.url}/logo.svg`}
      title={`${authorization.clientName} wants to access ${app.app}`}
      subtitle={<VerificationBadge authorization={authorization} />}
    >
      <ScopeList
        consent={consent}
        requested={authorization.scopes}
        allowed={allowed}
        onAllowedChange={(scope, allow) => {
          setAllowed((current) => toggleScope(current, scope, allow));
        }}
      />

      <p className="px-1 type-footnote text-muted-foreground">
        {limits} {consent.dataNotice} After you choose, you return to{" "}
        <span className="font-medium text-foreground">{authorization.redirectHost}</span>.
        {authorization.verified
          ? null
          : " This app registered itself, so auth can’t confirm who made it. Only approve it if you just started connecting it."}
      </p>

      <ConnectActions requestId={requestId} scopes={approved} />
    </ConnectFrame>
  );
}
