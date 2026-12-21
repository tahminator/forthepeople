import { cn } from "@forthepeople/ui/lib/utils";

import type { DraftEventType } from "@/lib/draft-fields";

const options: readonly { value: DraftEventType; label: string }[] = [
  { value: "default", label: "Event" },
  { value: "outOfOffice", label: "Out of office" },
];

export function EventTypeSwitch({
  value,
  onChange,
}: {
  value: DraftEventType;
  onChange: (value: DraftEventType) => void;
}) {
  return (
    <fieldset className="mx-4 mt-3 grid grid-cols-2 gap-1 rounded-full border-0 bg-fill p-1">
      <legend className="sr-only">Event type</legend>
      {options.map((option) => {
        const selected = option.value === value;

        return (
          <button
            key={option.value}
            type="button"
            aria-pressed={selected}
            onClick={() => {
              onChange(option.value);
            }}
            className={cn(
              "min-h-8 rounded-full px-3 type-subheadline font-medium transition-colors outline-none focus-visible:ring-4 focus-visible:ring-ring/35",
              selected
                ? "bg-card text-foreground shadow-xs"
                : "text-muted-foreground hover:text-foreground",
            )}
          >
            {option.label}
          </button>
        );
      })}
    </fieldset>
  );
}
