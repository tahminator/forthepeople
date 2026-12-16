import { CheckIcon } from "lucide-react";
import { useId } from "react";
import { toast } from "sonner";

import { CalendarDot } from "@/components/calendar-dot";
import { Checkbox } from "@/components/ui/checkbox";
import { accountColorClass } from "@/lib/account-colors";
import { errorMessage } from "@/lib/errors";
import { useUpdateCalendar } from "@/lib/queries/calendars";
import type { Account, Calendar } from "@/lib/types/api";
import { cn } from "@/lib/utils";

interface AccountCalendarsCardProps {
  account: Account;
  calendars: Calendar[];
  selected: boolean;
  onSelect: () => void;
}

export function AccountCalendarsCard({
  account,
  calendars,
  selected,
  onSelect,
}: AccountCalendarsCardProps) {
  const updateCalendar = useUpdateCalendar();
  const baseId = useId();

  return (
    <div className="flex flex-col gap-1.5 rounded-2xl border border-border/60 p-3">
      <button
        type="button"
        onClick={onSelect}
        className="flex items-center justify-between gap-2 text-left outline-none"
      >
        <span className="flex min-w-0 items-center gap-2">
          <span
            aria-hidden="true"
            className={cn("size-2.5 shrink-0 rounded-full", accountColorClass[account.color])}
          />
          <span className="truncate type-subheadline font-medium">
            {account.displayName ?? account.email}
          </span>
        </span>
        {selected ? <CheckIcon className="size-4 shrink-0 text-primary" /> : null}
      </button>

      {calendars.length === 0 ? null : (
        <div className="mt-1 flex flex-col gap-1.5 pl-4">
          {calendars.map((cal) => {
            const checkId = `${baseId}-${cal.id}`;

            return (
              <div key={cal.id} className="flex min-h-8 items-center justify-between gap-2">
                <label htmlFor={checkId} className="flex min-w-0 flex-1 items-center gap-2">
                  <CalendarDot color={cal.color} />
                  <span className="truncate type-footnote">{cal.name}</span>
                </label>
                <Checkbox
                  id={checkId}
                  checked={cal.visible}
                  onCheckedChange={(checked) => {
                    updateCalendar.mutate(
                      {
                        params: { path: { calendarId: cal.id } },
                        body: { visible: checked === true },
                      },
                      {
                        onError: (error) => {
                          toast.error("Couldn’t update calendar", {
                            description: errorMessage(error),
                          });
                        },
                      },
                    );
                  }}
                />
              </div>
            );
          })}
        </div>
      )}
    </div>
  );
}
