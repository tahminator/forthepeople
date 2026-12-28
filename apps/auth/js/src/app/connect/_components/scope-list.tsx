import type { ReactNode } from "react";

import { ListRow, ListSection } from "@forthepeople/ui/components/list-section";
import { Checkbox } from "@forthepeople/ui/components/ui/checkbox";

import type { AppConsent } from "@/lib/app-consent";
import type { OAuthScope } from "@/lib/types/api";

function ScopeLabel({ title, subtitle }: { title: string; subtitle: ReactNode }) {
  return (
    <div className="min-w-0 flex-1 py-1">
      <div className="type-body">{title}</div>
      <div className="type-subheadline text-muted-foreground">{subtitle}</div>
    </div>
  );
}

interface ScopeListProps {
  consent: AppConsent;
  requested: OAuthScope[];
  allowed: OAuthScope[];
  onAllowedChange: (scope: OAuthScope, allow: boolean) => void;
}

export function ScopeList({ consent, requested, allowed, onAllowedChange }: ScopeListProps) {
  const exclusive = consent.exclusiveScope;
  const isExclusive = exclusive !== undefined && requested.includes(exclusive.scope);

  return (
    <ListSection header="This app will be able to">
      <ListRow>
        <Checkbox checked disabled aria-label="Required" />
        <ScopeLabel title={isExclusive ? exclusive.title : consent.readTitle} subtitle="Required" />
      </ListRow>
      {isExclusive
        ? null
        : consent.optionalScopes
            .filter((option) => requested.includes(option.scope))
            .map((option) => (
              <ListRow key={option.scope}>
                <Checkbox
                  id={`allow-${option.scope}`}
                  checked={allowed.includes(option.scope)}
                  onCheckedChange={(checked) => {
                    onAllowedChange(option.scope, checked === true);
                  }}
                />
                <label htmlFor={`allow-${option.scope}`} className="min-w-0 flex-1">
                  <ScopeLabel title={option.title} subtitle={option.subtitle} />
                </label>
              </ListRow>
            ))}
    </ListSection>
  );
}
