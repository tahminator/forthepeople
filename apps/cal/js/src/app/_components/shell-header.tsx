import { useShell } from "@forthepeople/ui/lib/hooks/use-shell";

import { CalendarHeader } from "@/app/_components/calendar/calendar-header";
import { viewForPath } from "@/lib/calendar-views";
import { useScrollReset } from "@/lib/hooks/use-scroll-reset";

export function ShellHeader() {
  const { pathname, wide, covered } = useShell();
  const view = viewForPath(pathname);

  useScrollReset(pathname, !wide);

  return view === null ? null : (
    <div className={wide ? "px-4" : undefined}>
      <CalendarHeader view={view} shortcuts={!covered} />
    </div>
  );
}
