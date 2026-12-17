import type { LucideIcon } from "lucide-react";
import { MailOpenIcon, SparklesIcon, StarIcon } from "lucide-react";

import { Button } from "@forthepeople/ui/components/ui/button";

import type { FilterFlag, MailboxScope } from "@/lib/hooks/use-mailbox-scope";

const chips: { flag: FilterFlag; label: string; Icon: LucideIcon }[] = [
  { flag: "important", label: "Important", Icon: SparklesIcon },
  { flag: "unread", label: "Unread", Icon: MailOpenIcon },
  { flag: "starred", label: "Starred", Icon: StarIcon },
];

export function FilterChips({ scope }: { scope: MailboxScope }) {
  return (
    <fieldset aria-label="Filters" className="grid w-full grid-cols-3 gap-2 border-0 p-0">
      {chips.map(({ flag, label, Icon }) => {
        const active = scope[flag];

        return (
          <Button
            key={flag}
            size="sm"
            variant={active ? "default" : "outline"}
            aria-pressed={active}
            className="h-9 w-full flex-1 justify-center gap-1.5 rounded-full px-3"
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
