import { cn } from "@forthepeople/ui/lib/utils";

import type { AttendeeStatus, RsvpStatus } from "@/lib/types/calendar";

interface RsvpControlProps {
  value?: AttendeeStatus | undefined;
  disabled?: boolean;
  onRespond: (status: RsvpStatus) => void;
}

const options: readonly { value: RsvpStatus; label: string }[] = [
  { value: "accepted", label: "Going" },
  { value: "tentative", label: "Maybe" },
  { value: "declined", label: "No" },
];

export function RsvpControl({ value, disabled = false, onRespond }: RsvpControlProps) {
  return (
    <fieldset className="grid grid-cols-3 gap-1 rounded-full border-0 bg-secondary p-1">
      <legend className="sr-only">Respond to invitation</legend>
      {options.map((option) => {
        const selected = value === option.value;

        return (
          <button
            key={option.value}
            type="button"
            aria-pressed={selected}
            disabled={disabled}
            onClick={() => {
              onRespond(option.value);
            }}
            className={cn(
              "min-h-8 rounded-full px-3 type-subheadline font-medium transition-colors outline-none focus-visible:ring-4 focus-visible:ring-ring/35 disabled:opacity-50",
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
