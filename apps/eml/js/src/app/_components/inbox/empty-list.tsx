import { ListFilterIcon, MailCheckIcon, SearchXIcon } from "lucide-react";

import { EmptyState } from "@forthepeople/ui/components/empty-state";
import { Button } from "@forthepeople/ui/components/ui/button";

import { folderIcons } from "@/app/_components/inbox/switcher-sections";
import type { FilterFlag, MailboxScope } from "@/lib/hooks/use-mailbox-scope";
import { folderLabel } from "@/lib/mail-folders";

const flags: FilterFlag[] = ["unread", "starred", "important"];

function ClearFilters({ scope }: { scope: MailboxScope }) {
  return (
    <Button
      variant="outline"
      onClick={() => {
        scope.setQuery("");

        for (const flag of flags) {
          if (scope[flag]) {
            scope.toggleFilter(flag);
          }
        }
      }}
    >
      Clear search and filters
    </Button>
  );
}

export function EmptyList({ scope }: { scope: MailboxScope }) {
  if (scope.searching) {
    return (
      <EmptyState
        icon={<SearchXIcon />}
        title={`No results for “${scope.q}”`}
        description="Check the spelling or try a different search."
        action={<ClearFilters scope={scope} />}
      />
    );
  }

  if (scope.filtered) {
    return (
      <EmptyState
        icon={<ListFilterIcon />}
        title="No matching conversations"
        description="Nothing matches the filters you picked."
        action={<ClearFilters scope={scope} />}
      />
    );
  }

  if (scope.folder === "inbox") {
    return (
      <EmptyState
        icon={<MailCheckIcon />}
        title="You’re all caught up"
        description="New mail will show up here."
      />
    );
  }

  return (
    <EmptyState
      icon={folderIcons[scope.folder]}
      title={`No mail in ${folderLabel(scope.folder)}`}
    />
  );
}
