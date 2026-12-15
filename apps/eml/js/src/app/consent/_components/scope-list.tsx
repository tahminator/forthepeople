import type { ReactNode } from "react";

import { ListRow, ListSection } from "@/components/list-section";
import { Checkbox } from "@/components/ui/checkbox";
import type { OAuthScope } from "@/lib/types/api";

export type OptionalScope = Exclude<OAuthScope, "eml:read">;

const optionalScopes: { scope: OptionalScope; title: string; subtitle: string }[] = [
  {
    scope: "eml:draft",
    title: "Create and edit drafts",
    subtitle: "Drafts stay in eml for you to review and send",
  },
  {
    scope: "eml:send",
    title: "Send email as you",
    subtitle: "It can send new emails, replies and drafts from your connected mailboxes",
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
  return (
    <ListSection header="This app will be able to">
      <ListRow>
        <Checkbox checked disabled aria-label="Read access is required" />
        <ScopeLabel title="Read your mailboxes, messages and unread counts" subtitle="Required" />
      </ListRow>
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
