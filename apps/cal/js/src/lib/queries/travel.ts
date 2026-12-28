import { keepPreviousData, useQueryClient } from "@tanstack/react-query";

import { $api } from "@forthepeople/platform/lib/api/client";
import { useOptimisticUpdate } from "@forthepeople/platform/lib/queries/optimistic";

import type { TravelMode, TravelSettings, Trip, TripModeChoice } from "@/lib/types/api";

const settingsKey = $api.queryOptions("get", "/api/travel/settings").queryKey;

const tripMutationKey = ["put", "/api/events/{eventId}/trip"];

export function useTravelSettings() {
  return $api.useQuery("get", "/api/travel/settings");
}

function nextLeaveMinutes(current: number | null, patch: number | undefined): number | null {
  if (patch === undefined) {
    return current;
  }

  return patch === -1 ? null : patch;
}

export function useUpdateTravelSettings() {
  const queryClient = useQueryClient();
  const optimistic = useOptimisticUpdate<TravelSettings>(settingsKey);

  return $api.useMutation("patch", "/api/travel/settings", {
    onMutate: ({ body }) =>
      optimistic.apply((settings) => ({
        ...settings,
        leaveMinutes: nextLeaveMinutes(settings.leaveMinutes, body.leaveMinutes),
        travelMode: body.travelMode ?? settings.travelMode,
        homeAddress: body.homeAddress?.trim() ?? settings.homeAddress,
      })),
    onError: (_error, _variables, context) => {
      optimistic.rollback(context);
    },
    onSettled: async () => {
      await Promise.all([
        optimistic.settle(),
        queryClient.invalidateQueries({ queryKey: ["get", "/api/events/{eventId}/trip"] }),
      ]);
    },
  });
}

export function useTrip(eventId: string, enabled: boolean) {
  return $api.useQuery(
    "get",
    "/api/events/{eventId}/trip",
    { params: { path: { eventId } } },
    { enabled },
  );
}

function chosenMode(choice: TripModeChoice, fallback: TravelMode): TravelMode {
  return choice === "default" ? fallback : choice;
}

export function useSetTripMode(eventId: string, online: boolean) {
  const queryClient = useQueryClient();
  const tripKey = $api.queryOptions("get", "/api/events/{eventId}/trip", {
    params: { path: { eventId } },
  }).queryKey;
  const optimistic = useOptimisticUpdate<Trip>(tripKey);

  return $api.useMutation("put", "/api/events/{eventId}/trip", {
    scope: { id: `trip-${eventId}` },
    onMutate: ({ body }) => {
      const settings = queryClient.getQueryData<TravelSettings>(settingsKey);
      const fallback = online ? "off" : (settings?.travelMode ?? "subway");

      return optimistic.apply((trip): Trip => {
        const mode = chosenMode(body.mode, fallback);
        const override = body.mode === "default" ? null : body.mode;

        if (mode === trip.mode) {
          return { ...trip, override };
        }

        return {
          eventId: trip.eventId,
          mode,
          override,
          status: mode === "off" ? "off" : "pending",
        };
      });
    },
    onSuccess: (trip) => {
      if (queryClient.isMutating({ mutationKey: tripMutationKey }) === 1) {
        queryClient.setQueryData(tripKey, trip);
      }
    },
    onError: (_error, _variables, context) => {
      optimistic.rollback(context);
    },
  });
}

export function usePlaceSuggestions(input: string, enabled: boolean) {
  const trimmed = input.trim();

  return $api.useQuery(
    "get",
    "/api/travel/places",
    { params: { query: { input: trimmed } } },
    {
      enabled: enabled && trimmed.length >= 3,
      placeholderData: keepPreviousData,
      staleTime: 300_000,
    },
  );
}
