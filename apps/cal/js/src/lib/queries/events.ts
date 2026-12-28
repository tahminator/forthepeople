import { useQueryClient } from "@tanstack/react-query";
import type { QueryClient } from "@tanstack/react-query";

import { $api } from "@forthepeople/platform/lib/api/client";

import { recentPlaces } from "@/lib/recent-places";
import type { Event, EventList } from "@/lib/types/api";

export interface EventsRangeParams {
  from: string;
  to: string;
  account?: string | undefined;
  calendar?: string | undefined;
  enabled?: boolean;
}

function cachedRange(
  queryClient: QueryClient,
  { from, to, account, calendar }: EventsRangeParams,
): EventList | undefined {
  const start = Date.parse(from);
  const end = Date.parse(to);
  const seen = new Map<string, Event>();
  const scoped = account !== undefined && account !== "" && account !== "all";

  for (const [, list] of queryClient.getQueriesData<EventList>({
    queryKey: ["get", "/api/events"],
  })) {
    for (const item of list?.items ?? []) {
      const inside = Date.parse(item.start) < end && Date.parse(item.end) > start;
      const matches =
        (!scoped || item.accountId === account) &&
        (calendar === undefined || calendar === "" || item.calendarId === calendar);

      if (inside && matches) {
        seen.set(item.id, item);
      }
    }
  }

  return seen.size === 0 ? undefined : { from, to, items: [...seen.values()] };
}

export function useEventsRange(params: EventsRangeParams) {
  const { from, to, account, calendar, enabled = true } = params;
  const queryClient = useQueryClient();

  return $api.useQuery(
    "get",
    "/api/events",
    {
      params: {
        query: {
          from,
          to,
          ...(account !== undefined && account !== "" && account !== "all" ? { account } : {}),
          ...(calendar !== undefined && calendar !== "" ? { calendar } : {}),
        },
      },
    },
    {
      enabled,
      staleTime: 60_000,
      placeholderData: (previous) => cachedRange(queryClient, params) ?? previous,
    },
  );
}

export function useEvent(eventId: string) {
  return $api.useQuery(
    "get",
    "/api/events/{eventId}",
    { params: { path: { eventId } } },
    { enabled: eventId !== "" },
  );
}

export function useReadRecentPlaces(): () => string[] {
  const queryClient = useQueryClient();

  return () =>
    recentPlaces(
      queryClient
        .getQueriesData<EventList>({ queryKey: ["get", "/api/events"] })
        .flatMap(([, list]) => list?.items ?? []),
    );
}

export function usePrimeEvent() {
  const queryClient = useQueryClient();

  return (event: Event) => {
    const { queryKey } = $api.queryOptions("get", "/api/events/{eventId}", {
      params: { path: { eventId: event.id } },
    });

    if (queryClient.getQueryData(queryKey) === undefined) {
      queryClient.setQueryData(queryKey, event, { updatedAt: 0 });
    }
  };
}

export function useOpenEvent() {
  const queryClient = useQueryClient();

  return $api.useMutation("post", "/api/events/open", {
    onSuccess: (event) => {
      if (event.id !== "") {
        queryClient.setQueryData(
          $api.queryOptions("get", "/api/events/{eventId}", {
            params: { path: { eventId: event.id } },
          }).queryKey,
          event,
        );
      }
    },
    onSettled: () => queryClient.invalidateQueries({ queryKey: ["get", "/api/events"] }),
  });
}

export function useRespondToEvent() {
  const queryClient = useQueryClient();

  return $api.useMutation("post", "/api/events/{eventId}/rsvp", {
    onSuccess: (event, variables) => {
      queryClient.setQueryData(
        $api.queryOptions("get", "/api/events/{eventId}", {
          params: { path: { eventId: variables.params.path.eventId } },
        }).queryKey,
        event,
      );
    },
    onSettled: async (_data, _err, variables) => {
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: ["get", "/api/events"] }),
        queryClient.invalidateQueries({
          queryKey: $api.queryOptions("get", "/api/events/{eventId}", {
            params: { path: { eventId: variables.params.path.eventId } },
          }).queryKey,
        }),
      ]);
    },
  });
}

export function useDeleteEvent() {
  const queryClient = useQueryClient();

  return $api.useMutation("delete", "/api/events/{eventId}", {
    onSettled: async () => {
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: ["get", "/api/events"] }),
        queryClient.invalidateQueries({ queryKey: ["get", "/api/events/search"] }),
      ]);
    },
  });
}

export const pendingPrefix = "pending:";

export function isPendingEvent(event: Pick<Event, "id">): boolean {
  return event.id.startsWith(pendingPrefix);
}
