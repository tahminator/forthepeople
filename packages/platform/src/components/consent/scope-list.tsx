import type { ReactNode } from "react";

import { useAppConfig } from "@forthepeople/platform/lib/app-config";
import type { OAuthScope } from "@forthepeople/platform/lib/types/api";
import { ListRow, ListSection } from "@forthepeople/ui/components/list-section";
import { Checkbox } from "@forthepeople/ui/components/ui/checkbox";

function ScopeLabel({ title, subtitle }: { title: string; subtitle: ReactNode }) {
  return (
    <div className="min-w-0 flex-1 py-1">
      <div className="type-body">{title}</div>
      <div className="type-subheadline text-muted-foreground">{subtitle}</div>
    </div>
  );
}

interface ScopeListProps {
  requested: OAuthScope[];
  allowed: OAuthScope[];
  onAllowedChange: (scope: OAuthScope, allow: boolean) => void;
}

export function ScopeList({ requested, allowed, onAllowedChange }: ScopeListProps) {
  const { consent } = useAppConfig();
  const exclusive = consent.exclusiveScope;
  const isExclusive = exclusive !== undefined && requested.includes(exclusive.scope);

  return (
    <ListSection header="This app will be able to">
      {isExclusive ? (
        <ListRow>
          <Checkbox checked disabled aria-label="Embed access is required" />
          <ScopeLabel title={exclusive.title} subtitle="Required" />
        </ListRow>
      ) : (
        <ListRow>
          <Checkbox checked disabled aria-label="Read access is required" />
          <ScopeLabel title={consent.readTitle} subtitle="Required" />
        </ListRow>
      )}
      {consent.optionalScopes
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
