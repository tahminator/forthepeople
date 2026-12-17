import { toast } from "sonner";

import { opensInsideApp, safariHref } from "@forthepeople/ui/lib/external-link";

import { eventWhenLabel } from "@/lib/calendar-format";
import type { Event } from "@/lib/types/calendar";

function eventTitle(event: Pick<Event, "summary">): string {
  return event.summary === "" ? "Untitled event" : event.summary;
}

export function eventDetails(event: Event): string {
  const lines = [eventTitle(event), eventWhenLabel(event)];

  if (event.location !== "") {
    lines.push(event.location);
  }

  if (event.conferenceUrl !== "") {
    lines.push(event.conferenceUrl);
  }

  return lines.join("\n");
}

export async function copyToClipboard(text: string, successLabel: string) {
  try {
    await navigator.clipboard.writeText(text);
    toast(successLabel);
  } catch {
    toast.error("Couldn’t copy to clipboard");
  }
}

export function openExternal(href: string) {
  const safari = opensInsideApp() ? safariHref(href) : null;

  if (safari !== null) {
    location.assign(safari);

    return;
  }

  globalThis.open(href, "_blank", "noopener,noreferrer");
}
