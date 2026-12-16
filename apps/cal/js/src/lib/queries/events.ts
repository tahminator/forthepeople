import { keepPreviousData, useQueryClient } from "@tanstack/react-query";

import { $api } from "@/lib/api/client";

export interface EventsRangeParams {
  from: string;
  to: string;
  account?: string | undefined;
  calendar?: string | undefined;
  enabled?: boolean;
}

export function useEventsRange({ from, to, account, calendar, enabled = true }: EventsRangeParams) {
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
      placeholderData: keepPreviousData,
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
