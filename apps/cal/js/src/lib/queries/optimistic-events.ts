import { useQueryClient } from "@tanstack/react-query";
import type { QueryClient, QueryKey } from "@tanstack/react-query";

import { $api } from "@forthepeople/platform/lib/api/client";

import { pendingPrefix } from "@/lib/queries/events";
import type { Event, EventList } from "@/lib/types/api";

const listsKey = ["get", "/api/events"];

interface Placeholder {
  start: Date;
  end: Date;
  summary: string;
  allDay: boolean;
  eventType: Event["eventType"];
}

export function placeholderEvent({ start, end, summary, allDay, eventType }: Placeholder): Event {
  return {
    id: `${pendingPrefix}${crypto.randomUUID()}`,
    accountId: "",
    calendarId: "",
    externalId: "",
    icalUid: "",
    status: "confirmed",
    summary,
    description: "",
    location: "",
    start: start.toISOString(),
    end: end.toISOString(),
    allDay,
    timezone: "",
    isRecurring: false,
    recurrence: "",
    recurrenceRule: "",
    htmlLink: "",
    conferenceUrl: "",
    attendees: [],
    guestsCanSeeOtherGuests: true,
    transparency: "opaque",
    eventType,
  };
}

function detailKey(eventId: string): QueryKey {
  return $api.queryOptions("get", "/api/events/{eventId}", { params: { path: { eventId } } })
    .queryKey;
}

function snapshot(queryClient: QueryClient, eventId: string) {
  const lists = queryClient.getQueriesData<EventList>({ queryKey: listsKey });
  const key = detailKey(eventId);
  const detail = queryClient.getQueryData<Event>(key);

  return () => {
    for (const [listKey, data] of lists) {
      queryClient.setQueryData(listKey, data);
    }

    if (detail !== undefined) {
      queryClient.setQueryData(key, detail);
    }
  };
}

function mapLists(queryClient: QueryClient, update: (items: Event[]) => Event[]) {
  queryClient.setQueriesData<EventList>({ queryKey: listsKey }, (list) =>
    list?.items === undefined ? list : { ...list, items: update(list.items) },
  );
}

export function useOptimisticEvents() {
  const queryClient = useQueryClient();

  return {
    patch: (eventId: string, changes: Partial<Event>) => {
      const rollback = snapshot(queryClient, eventId);

      mapLists(queryClient, (items) =>
        items.map((item) => (item.id === eventId ? { ...item, ...changes } : item)),
      );
      queryClient.setQueryData<Event>(detailKey(eventId), (event) =>
        event === undefined ? event : { ...event, ...changes },
      );

      return rollback;
    },
    remove: (eventId: string) => {
      const rollback = snapshot(queryClient, eventId);

      mapLists(queryClient, (items) => items.filter((item) => item.id !== eventId));

      return rollback;
    },
    insert: (event: Event) => {
      const rollback = snapshot(queryClient, event.id);

      mapLists(queryClient, (items) => [...items, event]);

      return rollback;
    },
  };
}
