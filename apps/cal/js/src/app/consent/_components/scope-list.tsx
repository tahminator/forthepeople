import type { ReactNode } from "react";

import { ListRow, ListSection } from "@/components/list-section";
import { Checkbox } from "@/components/ui/checkbox";
import type { OAuthScope } from "@/lib/types/api";

export type OptionalScope = Exclude<OAuthScope, "cal:read" | "cal:embed">;

const optionalScopes: { scope: OptionalScope; title: string; subtitle: string }[] = [
  {
    scope: "cal:draft",
    title: "Create and edit event drafts",
    subtitle: "Drafts stay in cal for you to review and save",
  },
  {
    scope: "cal:write",
    title: "Create and update events",
    subtitle: "It can add events, change them, and answer invitations on your behalf",
  },
];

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
  allowed: OptionalScope[];
  onAllowedChange: (scope: OptionalScope, allow: boolean) => void;
}

export function ScopeList({ requested, allowed, onAllowedChange }: ScopeListProps) {
  const isEmbed = requested.includes("cal:embed");

  return (
    <ListSection header="This app will be able to">
      {isEmbed ? (
        <ListRow>
          <Checkbox checked disabled aria-label="Embed access is required" />
          <ScopeLabel
            title="Show live event cards and answer invitations from connected apps"
            subtitle="Required"
          />
        </ListRow>
      ) : (
        <ListRow>
          <Checkbox checked disabled aria-label="Read access is required" />
          <ScopeLabel title="Read your calendars, events and search results" subtitle="Required" />
        </ListRow>
      )}
      {optionalScopes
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
