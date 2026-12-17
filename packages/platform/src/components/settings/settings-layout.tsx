import { SearchIcon } from "lucide-react";
import { Fragment, useState } from "react";
import type { ReactNode } from "react";
import { Outlet } from "react-router";

import { SettingsFooter } from "@forthepeople/platform/components/settings/settings-footer";
import { DetailPanel } from "@forthepeople/ui/components/detail-panel";
import { EmptyState } from "@forthepeople/ui/components/empty-state";
import { ListSection } from "@forthepeople/ui/components/list-section";
import { SearchInput } from "@forthepeople/ui/components/search-field";
import { Button } from "@forthepeople/ui/components/ui/button";
import { useBackLabel } from "@forthepeople/ui/lib/hooks/use-back-label";

export type SettingsTerms = readonly string[];

export interface SettingsItem {
  key: string;
  terms: SettingsTerms;
  available?: boolean;
  row: ReactNode;
}

export interface SettingsListGroup {
  key: string;
  header: string;
  items: SettingsItem[];
}

export interface SettingsSectionGroup {
  key: string;
  terms: SettingsTerms;
  available?: boolean;
  section: ReactNode;
}

export type SettingsGroup = SettingsListGroup | SettingsSectionGroup;

type Matches = (terms: SettingsTerms) => boolean;

function queryMatcher(query: string): Matches {
  const normalized = query.trim().toLowerCase();
  const tokens = normalized === "" ? [] : normalized.split(/\s+/u);

  return (terms) => {
    const haystack = terms.join(" ").toLowerCase();

    return tokens.every((token) => haystack.includes(token));
  };
}

function isShown(entry: { terms: SettingsTerms; available?: boolean }, matches: Matches): boolean {
  return entry.available !== false && matches(entry.terms);
}

function visibleGroups(groups: SettingsGroup[], matches: Matches): SettingsGroup[] {
  return groups.flatMap((group): SettingsGroup[] => {
    if ("section" in group) {
      return isShown(group, matches) ? [group] : [];
    }

    const items = group.items.filter((item) => isShown(item, matches));

    return items.length === 0 ? [] : [{ ...group, items }];
  });
}

function GroupSection({ group }: { group: SettingsGroup }) {
  if ("section" in group) {
    return group.section;
  }

  return (
    <ListSection header={group.header}>
      {group.items.map((item) => (
        <Fragment key={item.key}>{item.row}</Fragment>
      ))}
    </ListSection>
  );
}

interface SettingsLayoutProps {
  homeLabel: string;
  suggestion: string;
  groups: SettingsGroup[];
}

export function SettingsLayout({ homeLabel, suggestion, groups }: SettingsLayoutProps) {
  const backLabel = useBackLabel(homeLabel);
  const [query, setQuery] = useState("");
  const searching = query.trim() !== "";
  const shown = visibleGroups(groups, queryMatcher(query));

  const clear = () => {
    setQuery("");
  };

  return (
    <DetailPanel title="Settings" backLabel={backLabel} backTo="/">
      <SearchInput
        value={query}
        onChange={setQuery}
        onClear={clear}
        label="Search settings"
        placeholder="Search settings"
      />
      {searching && shown.length === 0 ? (
        <EmptyState
          icon={<SearchIcon />}
          title="No matching settings"
          description={suggestion}
          action={
            <Button variant="secondary" onClick={clear}>
              Clear search
            </Button>
          }
        />
      ) : null}
      {shown.map((group) => (
        <GroupSection key={group.key} group={group} />
      ))}
      {searching ? null : <SettingsFooter />}
      <Outlet />
    </DetailPanel>
  );
}
