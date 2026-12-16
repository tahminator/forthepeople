import { CheckIcon, FileEditIcon, PlusIcon } from "lucide-react";
import { useNavigate } from "react-router";

import { AccountCalendarsCard } from "@/app/_components/calendar/account-calendars-card";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import type { Account, Calendar } from "@/lib/types/api";
import { cn } from "@/lib/utils";

interface AccountSwitcherProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  accounts: Account[];
  accountsLimit: number;
  calendars: Calendar[];
  selectedAccountId: string | undefined;
  onSelectAccount: (accountId?: string) => void;
}

export function AccountSwitcher({
  open,
  onOpenChange,
  accounts,
  accountsLimit,
  calendars,
  selectedAccountId,
  onSelectAccount,
}: AccountSwitcherProps) {
  const navigate = useNavigate();

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-h-[82dvh] overflow-y-auto sm:max-w-md">
        <DialogHeader>
          <DialogTitle>Calendars</DialogTitle>
        </DialogHeader>

        <div className="flex flex-col gap-3">
          <button
            type="button"
            onClick={() => {
              onSelectAccount();
              onOpenChange(false);
            }}
            className={cn(
              "flex min-h-11 items-center justify-between rounded-2xl border px-3 text-left type-subheadline font-medium",
              selectedAccountId === undefined ? "border-primary bg-primary/5" : "border-border/60",
            )}
          >
            <span>All calendars</span>
            {selectedAccountId === undefined ? (
              <CheckIcon className="size-4 shrink-0 text-primary" />
            ) : null}
          </button>

          {accounts.map((account) => (
            <AccountCalendarsCard
              key={account.id}
              account={account}
              calendars={calendars.filter((cal) => cal.accountId === account.id)}
              selected={selectedAccountId === account.id}
              onSelect={() => {
                onSelectAccount(account.id);
                onOpenChange(false);
              }}
            />
          ))}

          <div className="flex flex-wrap gap-2 pt-1">
            <Button
              variant="secondary"
              size="sm"
              className="flex-1"
              onClick={() => {
                onOpenChange(false);
                void navigate("/drafts", { state: { backLabel: "Back" } });
              }}
            >
              <FileEditIcon className="size-4" />
              Drafts
            </Button>
            {accounts.length < accountsLimit ? (
              <Button
                variant="secondary"
                size="sm"
                className="flex-1"
                onClick={() => {
                  onOpenChange(false);
                  void navigate("/settings/accounts/new");
                }}
              >
                <PlusIcon className="size-4" />
                Add account
              </Button>
            ) : null}
          </div>
        </div>
      </DialogContent>
    </Dialog>
  );
}
