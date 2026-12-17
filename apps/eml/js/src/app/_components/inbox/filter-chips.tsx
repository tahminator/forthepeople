import type { LucideIcon } from "lucide-react";
import { MailOpenIcon, SparklesIcon, StarIcon } from "lucide-react";

import { Button } from "@forthepeople/ui/components/ui/button";
import { cn } from "@forthepeople/ui/lib/utils";

import type { FilterFlag, MailboxScope } from "@/lib/hooks/use-mailbox-scope";

const chips: { flag: FilterFlag; label: string; Icon: LucideIcon }[] = [
  { flag: "important", label: "Important", Icon: SparklesIcon },
  { flag: "unread", label: "Unread", Icon: MailOpenIcon },
  { flag: "starred", label: "Starred", Icon: StarIcon },
];

export function FilterChips({ scope }: { scope: MailboxScope }) {
  return (
    <fieldset
      aria-label="Filters"
      className="-mx-4 flex [scrollbar-width:none] gap-2 overflow-x-auto border-0 px-4 py-0"
    >
      {chips.map(({ flag, label, Icon }) => {
        const active = scope[flag];

        return (
          <Button
            key={flag}
            size="sm"
            variant={active ? "default" : "outline"}
            aria-pressed={active}
            className={cn(
              "h-8 shrink-0 gap-1.5 rounded-full px-3.5 type-subheadline",
              !active && "text-foreground",
            )}
            onClick={() => {
              scope.toggleFilter(flag);
            }}
          >
            <Icon aria-hidden="true" />
            {label}
          </Button>
        );
      })}
    </fieldset>
  );
}
