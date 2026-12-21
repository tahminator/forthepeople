import type { Account, Calendar, DeclineMode } from "@/lib/types/api";

export const declineOptions: readonly { value: DeclineMode; label: string; summary: string }[] = [
  {
    value: "declineAllConflictingInvitations",
    label: "All meetings",
    summary: "Declines new and existing meetings",
  },
  {
    value: "declineOnlyNewConflictingInvitations",
    label: "New only",
    summary: "Declines only new meetings",
  },
  { value: "declineNone", label: "Don’t decline", summary: "Doesn’t decline meetings" },
];

export function declineSummary(mode: DeclineMode): string {
  return declineOptions.find((option) => option.value === mode)?.summary ?? "";
}

export function outOfOfficeCalendars(accounts: Account[], calendars: Calendar[]): Calendar[] {
  const workspace = new Set(
    accounts
      .filter((account) => account.hostedDomain !== null && account.status !== "needs_reauth")
      .map((account) => account.id),
  );

  return calendars.filter(
    (cal) => cal.isPrimary && cal.accessRole === "owner" && workspace.has(cal.accountId),
  );
}
