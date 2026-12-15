import { SearchIcon, XIcon } from "lucide-react";
import { Outlet } from "react-router";

import {
  AccountSections,
  PreferencesSection,
  SettingsFooter,
} from "@/app/settings/_components/account-sections";
import { MailboxSection } from "@/app/settings/_components/mailbox-section";
import { useSettingsSearch } from "@/app/settings/_hooks/use-settings-search";
import { DetailPanel } from "@/components/detail-panel";
import { EmptyState } from "@/components/empty-state";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { useBackLabel } from "@/lib/hooks/use-back-label";

function SettingsSearchBar({
  value,
  onChange,
  onClear,
}: {
  value: string;
  onChange: (value: string) => void;
  onClear: () => void;
}) {
  return (
    <search className="relative block">
      <SearchIcon
        aria-hidden="true"
        className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground"
      />
      <Input
        type="search"
        enterKeyHint="search"
        autoCapitalize="none"
        autoCorrect="off"
        spellCheck={false}
        aria-label="Search settings"
        placeholder="Search settings"
        value={value}
        className="h-10 rounded-[14px] px-9 [&::-webkit-search-cancel-button]:hidden"
        onChange={(event) => {
          onChange(event.target.value);
        }}
      />
      {value === "" ? null : (
        <Button
          variant="ghost"
          size="icon-sm"
          aria-label="Clear search"
          className="absolute top-1/2 right-1.5 -translate-y-1/2 text-muted-foreground"
          onClick={onClear}
        >
          <XIcon />
        </Button>
      )}
    </search>
  );
}

export function SettingsPage() {
  const backLabel = useBackLabel("Inbox");
  const search = useSettingsSearch();

  return (
    <DetailPanel title="Settings" backLabel={backLabel} backTo="/">
      <SettingsSearchBar value={search.query} onChange={search.setQuery} onClear={search.clear} />
      {search.noResults ? (
        <EmptyState
          icon={<SearchIcon />}
          title="No matching settings"
          description="Try mailboxes, notifications, theme, storage, or account."
          action={
            <Button variant="secondary" onClick={search.clear}>
              Clear search
            </Button>
          }
        />
      ) : null}
      {search.showMailboxes ? <MailboxSection /> : null}
      <PreferencesSection matches={search.matches} />
      <AccountSections matches={search.matches} />
      {search.searching ? null : <SettingsFooter />}
      <Outlet />
    </DetailPanel>
  );
}
