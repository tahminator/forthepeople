import { CheckIcon, FileEditIcon, LayersIcon, SettingsIcon, UserPlusIcon } from "lucide-react";
import type { ReactNode } from "react";

import { ListButtonRow, ListLinkRow, ListSection } from "@forthepeople/ui/components/list-section";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogTitle,
} from "@forthepeople/ui/components/ui/dialog";
import { cn } from "@forthepeople/ui/lib/utils";

import { CalendarsSheetAccount } from "@/app/_components/calendar/calendars-sheet-account";
import { TasksToggle } from "@/app/_components/calendar/tasks-toggle";
import type { useCalendarState } from "@/lib/hooks/use-calendar-state";

interface CalendarsSheetProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  cal: ReturnType<typeof useCalendarState>;
}

function LinkRow({
  to,
  icon,
  label,
  onNavigate,
}: {
  to: string;
  icon: ReactNode;
  label: string;
  onNavigate: () => void;
}) {
  return (
    <ListLinkRow
      to={to}
      state={{ backLabel: "Back" }}
      onClick={onNavigate}
      leading={
        <span className="flex w-7 justify-center text-muted-foreground [&_svg]:size-5">{icon}</span>
      }
      title={label}
    />
  );
}

export function CalendarsSheet({ open, onOpenChange, cal }: CalendarsSheetProps) {
  const allSelected = cal.scope.accountId === undefined;
  const close = () => {
    onOpenChange(false);
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent
        showCloseButton={false}
        className="top-auto bottom-[max(env(safe-area-inset-bottom),0.5rem)] max-h-[85dvh] translate-y-0 gap-4 overflow-y-auto bg-background p-4 data-open:zoom-in-100 data-open:slide-in-from-bottom-8 data-closed:zoom-out-100 data-closed:slide-out-to-bottom-8"
      >
        <DialogTitle className="px-1 type-title3 font-semibold">Calendars</DialogTitle>
        <DialogDescription className="sr-only">
          Choose which account to show and which calendars are visible.
        </DialogDescription>

        {cal.accounts.length > 1 ? (
          <ListSection>
            <ListButtonRow
              aria-pressed={allSelected}
              onClick={() => {
                cal.scope.setAccountScope();
                close();
              }}
              leading={
                <span className="flex w-7 justify-center text-muted-foreground [&_svg]:size-5">
                  <LayersIcon />
                </span>
              }
              title={<span className="font-medium">All calendars</span>}
              trailing={
                <CheckIcon
                  aria-hidden="true"
                  className={cn("size-4 shrink-0 text-primary", allSelected ? null : "invisible")}
                />
              }
            />
          </ListSection>
        ) : null}

        {cal.accounts.map((account) => (
          <CalendarsSheetAccount
            key={account.id}
            account={account}
            calendars={cal.calendars.filter((item) => item.accountId === account.id)}
            selected={cal.scope.accountId === account.id}
            onSelect={() => {
              cal.scope.setAccountScope(account.id);
              close();
            }}
          />
        ))}

        <TasksToggle />

        <ListSection>
          <LinkRow to="/drafts" icon={<FileEditIcon />} label="Drafts" onNavigate={close} />
          {cal.accounts.length < cal.accountsLimit ? (
            <LinkRow
              to="/settings/accounts/new"
              icon={<UserPlusIcon />}
              label="Add account"
              onNavigate={close}
            />
          ) : null}
          <LinkRow
            to="/settings"
            icon={<SettingsIcon />}
            label="Manage accounts"
            onNavigate={close}
          />
        </ListSection>
      </DialogContent>
    </Dialog>
  );
}
