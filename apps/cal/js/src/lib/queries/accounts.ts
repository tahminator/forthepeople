import { useQueryClient } from "@tanstack/react-query";

import { $api } from "@forthepeople/platform/lib/api/client";

const accountsKey = $api.queryOptions("get", "/api/accounts").queryKey;
const notificationSettingsKey = $api.queryOptions("get", "/api/notifications/settings").queryKey;

export function accountsQueryOptions() {
  return $api.queryOptions("get", "/api/accounts");
}

export function useAccounts() {
  return $api.useQuery("get", "/api/accounts", undefined, { staleTime: 60_000 });
}

export function useUpdateAccount() {
  const queryClient = useQueryClient();

  return $api.useMutation("patch", "/api/accounts/{accountId}", {
    onSettled: async () => {
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: accountsKey }),
        queryClient.invalidateQueries({ queryKey: ["get", "/api/calendars"] }),
      ]);
    },
  });
}

export function useRemoveAccount() {
  const queryClient = useQueryClient();

  return $api.useMutation("delete", "/api/accounts/{accountId}", {
    onSettled: async () => {
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: accountsKey }),
        queryClient.invalidateQueries({ queryKey: ["get", "/api/calendars"] }),
        queryClient.invalidateQueries({ queryKey: ["get", "/api/events"] }),
        queryClient.invalidateQueries({ queryKey: ["get", "/api/drafts"] }),
        queryClient.invalidateQueries({ queryKey: notificationSettingsKey }),
      ]);
    },
  });
}
