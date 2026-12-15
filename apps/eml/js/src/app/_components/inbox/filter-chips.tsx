import { Button } from "@/components/ui/button";
import type { FilterFlag, MailboxScope } from "@/lib/hooks/use-mailbox-scope";

const chips: { flag: FilterFlag; label: string }[] = [
  { flag: "unread", label: "Unread" },
  { flag: "starred", label: "Starred" },
  { flag: "attachments", label: "Attachments" },
];

export function FilterChips({ scope }: { scope: MailboxScope }) {
  return (
    <fieldset
      aria-label="Filters"
      className="-mx-4 -my-2 flex min-w-0 gap-2 overflow-x-auto border-0 p-0 px-4 py-2"
    >
      {chips.map(({ flag, label }) => {
        const active = scope[flag];

        return (
          <Button
            key={flag}
            size="sm"
            variant={active ? "default" : "outline"}
            aria-pressed={active}
            className="h-8 rounded-full px-3.5"
            onClick={() => {
              scope.toggleFilter(flag);
            }}
          >
            {label}
          </Button>
        );
      })}
    </fieldset>
  );
}
