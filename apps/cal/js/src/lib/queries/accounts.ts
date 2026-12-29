import { useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";

import { $api } from "@forthepeople/platform/lib/api/client";
import { errorMessage } from "@forthepeople/ui/lib/errors";

import { purgeAccounts, snapshotAccountData } from "@/lib/queries/account-data";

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
    onMutate: async ({ params }) => {
      await Promise.all([
        queryClient.cancelQueries({ queryKey: accountsKey }),
        queryClient.cancelQueries({ queryKey: ["get", "/api/calendars"] }),
        queryClient.cancelQueries({ queryKey: ["get", "/api/events"] }),
        queryClient.cancelQueries({ queryKey: ["get", "/api/tasks"] }),
      ]);

      const rollback = snapshotAccountData(queryClient);

      purgeAccounts(queryClient, new Set([params.path.accountId]));

      return { rollback };
    },
    onError: (error, _variables, context) => {
      context?.rollback();
      toast.error("Couldn’t remove account", { description: errorMessage(error) });
    },
    onSettled: async () => {
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: accountsKey }),
        queryClient.invalidateQueries({ queryKey: ["get", "/api/calendars"] }),
        queryClient.invalidateQueries({ queryKey: ["get", "/api/events"] }),
        queryClient.invalidateQueries({ queryKey: ["get", "/api/events/search"] }),
        queryClient.invalidateQueries({ queryKey: ["get", "/api/drafts"] }),
        queryClient.invalidateQueries({ queryKey: ["get", "/api/tasks"] }),
        queryClient.invalidateQueries({ queryKey: notificationSettingsKey }),
      ]);
    },
  });
}
