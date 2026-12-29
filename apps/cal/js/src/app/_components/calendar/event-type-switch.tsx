import { cn } from "@forthepeople/ui/lib/utils";

import type { QuickCreateType } from "@/lib/quick-draft";

const labels: Record<QuickCreateType, string> = {
  default: "Event",
  task: "Task",
  outOfOffice: "Out of office",
};

export function EventTypeSwitch({
  value,
  types,
  onChange,
}: {
  value: QuickCreateType;
  types: readonly QuickCreateType[];
  onChange: (value: QuickCreateType) => void;
}) {
  return (
    <fieldset className="mx-4 mt-3 grid auto-cols-fr grid-flow-col gap-1 rounded-full border-0 bg-fill p-1">
      <legend className="sr-only">Event type</legend>
      {types.map((type) => {
        const selected = type === value;

        return (
          <button
            key={type}
            type="button"
            aria-pressed={selected}
            onClick={() => {
              onChange(type);
            }}
            className={cn(
              "min-h-8 rounded-full px-3 type-subheadline font-medium transition-colors outline-none focus-visible:ring-4 focus-visible:ring-ring/35",
              selected
                ? "bg-card text-foreground shadow-xs"
                : "text-muted-foreground hover:text-foreground",
            )}
          >
            {labels[type]}
          </button>
        );
      })}
    </fieldset>
  );
}
