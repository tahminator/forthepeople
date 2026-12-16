import type { ReactNode } from "react";
import { Outlet } from "react-router";

import { AccountSwitcher } from "@/app/_components/calendar/account-switcher";
import { PeriodHeader } from "@/app/_components/calendar/period-header";
import { ErrorState } from "@/components/error-state";
import type { useCalendarState } from "@/lib/hooks/use-calendar-state";

interface CalendarViewShellProps {
  title: string;
  cal: ReturnType<typeof useCalendarState>;
  pending: boolean;
  error: unknown;
  hasData: boolean;
  errorTitle: string;
  onRetry: () => Promise<unknown>;
  skeleton: ReactNode;
  children: ReactNode;
  onPrev?: (() => void) | undefined;
  onNext?: (() => void) | undefined;
}

function ViewBody({
  pending,
  error,
  hasData,
  errorTitle,
  onRetry,
  skeleton,
  children,
}: Pick<
  CalendarViewShellProps,
  "pending" | "error" | "hasData" | "errorTitle" | "onRetry" | "skeleton" | "children"
>) {
  if (pending) {
    return skeleton;
  }

  if (error !== null && error !== undefined && !hasData) {
    return <ErrorState title={errorTitle} error={error} onRetry={onRetry} />;
  }

  return children;
}

export function CalendarViewShell({
  title,
  cal,
  pending,
  error,
  hasData,
  errorTitle,
  onRetry,
  skeleton,
  children,
  onPrev,
  onNext,
}: CalendarViewShellProps) {
  return (
    <>
      <PeriodHeader
        title={title}
        scopeLabel={cal.scope.label}
        scopeColor={cal.selectedAccount?.color}
        onScopeClick={() => {
          cal.setSwitcherOpen(true);
        }}
        onPrev={onPrev}
        onNext={onNext}
      />
      <ViewBody
        pending={pending}
        error={error}
        hasData={hasData}
        errorTitle={errorTitle}
        onRetry={onRetry}
        skeleton={skeleton}
      >
        {children}
      </ViewBody>
      <AccountSwitcher
        open={cal.switcherOpen}
        onOpenChange={cal.setSwitcherOpen}
        accounts={cal.accounts}
        accountsLimit={cal.accountsLimit}
        calendars={cal.calendars}
        selectedAccountId={cal.scope.accountId}
        onSelectAccount={cal.scope.setAccountScope}
      />
      <Outlet />
    </>
  );
}
