import { guestLabel } from "@/lib/guests";
import type { GuestChip } from "@/lib/guests";
import { useFreeBusy } from "@/lib/queries/freebusy";

export interface GuestBusyRange {
  start: Date;
  end: Date;
  label: string;
}

function shortLabel(guest: GuestChip | undefined, email: string): string {
  const label = guest === undefined ? email : guestLabel(guest);

  return label.split(/[\s@]/u)[0] ?? label;
}

export function useGuestBusy(
  guests: readonly GuestChip[],
  range: { from: string; to: string },
): GuestBusyRange[] {
  const valid = guests.filter((guest) => guest.valid);
  const emails = valid.map((guest) => guest.email.toLowerCase());
  const busy = useFreeBusy(emails, range.from, range.to);

  if (emails.length === 0) {
    return [];
  }

  return (busy.data?.items ?? []).flatMap((item) => {
    const label = shortLabel(
      valid.find((guest) => guest.email.toLowerCase() === item.email),
      item.email,
    );

    return item.busy.map((block) => ({
      start: new Date(block.start),
      end: new Date(block.end),
      label,
    }));
  });
}
