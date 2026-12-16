import { CheckIcon, FileEditIcon, SettingsIcon, UserPlusIcon } from "lucide-react";
import type { ReactNode } from "react";
import { NavLink } from "react-router";

import { NavDrawerAccount } from "@/app/_components/nav-drawer-account";
import { NavDrawerViews, drawerRowClass } from "@/app/_components/nav-drawer-views";
import { Sheet, SheetContent, SheetDescription, SheetTitle } from "@/components/ui/sheet";
import { useAccountScope } from "@/lib/hooks/use-account-scope";
import { useAccounts } from "@/lib/queries/accounts";
import { useCalendars } from "@/lib/queries/calendars";
import { cn } from "@/lib/utils";

interface NavDrawerProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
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
    <NavLink
      to={to}
      state={{ backLabel: "Back" }}
      onClick={onNavigate}
      className={cn(drawerRowClass, "mr-4 text-foreground [&_svg]:text-muted-foreground")}
    >
      {icon}
      {label}
    </NavLink>
  );
}

export function NavDrawer({ open, onOpenChange }: NavDrawerProps) {
  const accounts = useAccounts();
  const calendars = useCalendars();
  const accountList = accounts.data?.items ?? [];
  const calendarList = calendars.data?.items ?? [];
  const scope = useAccountScope(accountList, calendarList);
  const close = () => {
    onOpenChange(false);
  };

  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent className="w-[min(22rem,85vw)] pt-[calc(env(safe-area-inset-top)+1.25rem)] pb-[calc(env(safe-area-inset-bottom)+1rem)]">
        <SheetTitle className="flex items-center gap-2.5 px-5 pb-5">
          <img src="/logo.svg" alt="cal" className="size-11 rounded-xl" />
        </SheetTitle>
        <SheetDescription className="sr-only">Views and calendars</SheetDescription>

        <NavDrawerViews onNavigate={close} />

        {accountList.length > 1 ? (
          <button
            type="button"
            aria-pressed={scope.accountId === undefined}
            onClick={() => {
              scope.setAccountScope();
            }}
            className="flex min-h-12 items-center justify-between border-t border-border/60 px-5 text-left type-subheadline font-medium outline-none active:bg-fill"
          >
            All calendars
            {scope.accountId === undefined ? (
              <CheckIcon aria-hidden="true" className="size-5 text-primary" />
            ) : null}
          </button>
        ) : null}

        {accountList.map((account) => (
          <NavDrawerAccount
            key={account.id}
            account={account}
            calendars={calendarList.filter((cal) => cal.accountId === account.id)}
            selected={scope.accountId === account.id}
            onSelect={() => {
              scope.setAccountScope(account.id);
            }}
          />
        ))}

        <div className="flex flex-col border-t border-border/60 pt-2">
          <LinkRow to="/drafts" icon={<FileEditIcon />} label="Drafts" onNavigate={close} />
          {accountList.length < (accounts.data?.limit ?? 10) ? (
            <LinkRow
              to="/settings/accounts/new"
              icon={<UserPlusIcon />}
              label="Add account"
              onNavigate={close}
            />
          ) : null}
          <LinkRow to="/settings" icon={<SettingsIcon />} label="Settings" onNavigate={close} />
        </div>
      </SheetContent>
    </Sheet>
  );
}
