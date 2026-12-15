import { EmptyState } from "@/components/empty-state";
import { Button } from "@/components/ui/button";
import type { FilterFlag, MailboxScope } from "@/lib/hooks/use-mailbox-scope";
import { folderLabel } from "@/lib/mail-folders";

const flags: FilterFlag[] = ["unread", "starred", "attachments"];

function EmptyMessage({ scope }: { scope: MailboxScope }) {
  if (scope.searching) {
    return (
      <EmptyState
        title={`No results for “${scope.q}”`}
        description="Check the spelling or try a different search."
      />
    );
  }

  if (scope.filtered) {
    return (
      <EmptyState
        title="No matching conversations"
        description="Nothing matches the filters you picked."
      />
    );
  }

  if (scope.folder === "inbox") {
    return <EmptyState title="You’re all caught up" description="New mail will show up here." />;
  }

  return <EmptyState title={`No mail in ${folderLabel(scope.folder)}`} />;
}

function ClearFilters({ scope }: { scope: MailboxScope }) {
  if (!scope.filtered) {
    return null;
  }

  return (
    <div className="flex justify-center">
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
    </div>
  );
}

export function EmptyList({ scope }: { scope: MailboxScope }) {
  return (
    <>
      <EmptyMessage scope={scope} />
      <ClearFilters scope={scope} />
    </>
  );
}
