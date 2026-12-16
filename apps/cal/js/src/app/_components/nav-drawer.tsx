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
      className={cn(drawerRowClass, "text-foreground [&_svg]:text-muted-foreground")}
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
      <SheetContent className="w-[min(21rem,84vw)] pt-[calc(env(safe-area-inset-top)+1rem)] pb-[calc(env(safe-area-inset-bottom)+1rem)]">
        <SheetTitle className="flex items-center gap-2.5 px-5 pb-4">
          <img src="/logo.svg" alt="cal" className="size-10 rounded-xl" />
          <span className="type-title3 font-semibold">cal</span>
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
            className="flex min-h-11 items-center justify-between border-t border-border/40 px-4 text-left type-subheadline font-medium outline-none active:bg-fill"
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

        <div className="flex flex-col gap-0.5 border-t border-border/40 pt-2">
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
