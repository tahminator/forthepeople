import type { ReactNode } from "react";
import { Outlet } from "react-router";

import { ErrorState } from "@forthepeople/ui/components/error-state";

interface CalendarViewShellProps {
  pending: boolean;
  error: unknown;
  hasData: boolean;
  errorTitle: string;
  onRetry: () => Promise<unknown>;
  skeleton: ReactNode;
  children: ReactNode;
}

function ViewBody({
  pending,
  error,
  hasData,
  errorTitle,
  onRetry,
  skeleton,
  children,
}: CalendarViewShellProps) {
  if (pending) {
    return skeleton;
  }

  if (error !== null && error !== undefined && !hasData) {
    return <ErrorState title={errorTitle} error={error} onRetry={onRetry} />;
  }

  return children;
}

export function CalendarViewShell(props: CalendarViewShellProps) {
  return (
    <>
      <ViewBody {...props} />
      <Outlet />
    </>
  );
}
