import { useState } from "react";

import { ConsentActions } from "@forthepeople/platform/components/consent/consent-actions";
import { ConsentFrame } from "@forthepeople/platform/components/consent/consent-frame";
import { ScopeList } from "@forthepeople/platform/components/consent/scope-list";
import { VerificationBadge } from "@forthepeople/platform/components/consent/verification-badge";
import { useAppConfig } from "@forthepeople/platform/lib/app-config";
import type { ConsentConfig } from "@forthepeople/platform/lib/app-config";
import type { ConsentRequest, OAuthScope } from "@forthepeople/platform/lib/types/api";

interface ConsentViewProps {
  request: string;
  authorization: ConsentRequest;
}

function initialAllowed(consent: ConsentConfig, requested: OAuthScope[]): OAuthScope[] {
  return consent.optionalScopes
    .filter((option) => option.defaultAllowed && requested.includes(option.scope))
    .map((option) => option.scope);
}

function toggleScope(allowed: OAuthScope[], scope: OAuthScope, allow: boolean) {
  const others = allowed.filter((item) => item !== scope);

  return allow ? [...others, scope] : others;
}

function exclusiveScope(consent: ConsentConfig, requested: OAuthScope[]) {
  const exclusive = consent.exclusiveScope;

  return exclusive !== undefined && requested.includes(exclusive.scope) ? exclusive : null;
}

export function ConsentView({ request, authorization }: ConsentViewProps) {
  const { name, consent } = useAppConfig();
  const [allowed, setAllowed] = useState(() => initialAllowed(consent, authorization.scopes));
  const exclusive = exclusiveScope(consent, authorization.scopes);
  const limits = exclusive === null ? consent.limits(allowed) : exclusive.limits;
  const approvedScopes = exclusive === null ? [consent.readScope, ...allowed] : [exclusive.scope];

  return (
    <ConsentFrame
      title={`${authorization.clientName} wants to access ${name}`}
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
        {limits} {consent.dataNotice} After you choose, you return to{" "}
        <span className="font-medium text-foreground">{authorization.redirectHost}</span>.
        {authorization.verified
          ? null
          : ` This app registered itself, so ${name} can’t confirm who made it. Only approve it if you just started connecting it.`}
      </p>

      <ConsentActions request={request} scopes={approvedScopes} />
    </ConsentFrame>
  );
}
