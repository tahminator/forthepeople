import { useQueryClient } from "@tanstack/react-query";

import { $api } from "@forthepeople/platform/lib/api/client";

import type { CalendarList } from "@/lib/types/api";

const calendarsKey = $api.queryOptions("get", "/api/calendars").queryKey;

export function useCalendars() {
  return $api.useQuery("get", "/api/calendars", undefined, { staleTime: 60_000 });
}

export function useUpdateCalendar() {
  const queryClient = useQueryClient();

  return $api.useMutation("patch", "/api/calendars/{calendarId}", {
    onMutate: async ({ params, body }) => {
      await queryClient.cancelQueries({ queryKey: calendarsKey });
      const previous = queryClient.getQueryData<CalendarList>(calendarsKey);

      queryClient.setQueryData<CalendarList>(calendarsKey, (current) => {
        if (current === undefined) {
          return current;
        }

        return {
          items: current.items.map((cal) =>
            cal.id === params.path.calendarId ? { ...cal, visible: body.visible } : cal,
          ),
        };
      });

      return { previous };
    },
    onError: (_error, _variables, context) => {
      queryClient.setQueryData<CalendarList>(calendarsKey, context?.previous);
    },
    onSettled: async () => {
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: calendarsKey }),
        queryClient.invalidateQueries({ queryKey: ["get", "/api/events"] }),
      ]);
    },
  });
}
