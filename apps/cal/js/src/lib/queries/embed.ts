import { fetchClient } from "@forthepeople/platform/lib/api/client";

import type { RsvpStatus } from "@/lib/types/api";

const { GET: getEmbed, POST: postEmbed } = fetchClient;

export function fetchEmbedEvent(token: string) {
  return getEmbed("/api/embed/event", {
    headers: { Authorization: `Bearer ${token}` },
  });
}

export function respondEmbedEvent(token: string, status: RsvpStatus, comment: string) {
  return postEmbed("/api/embed/event/rsvp", {
    headers: { Authorization: `Bearer ${token}` },
    body: comment === "" ? { status } : { status, comment },
  });
}
