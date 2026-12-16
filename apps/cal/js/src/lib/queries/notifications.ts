import { useQueryClient } from "@tanstack/react-query";

import { $api } from "@/lib/api/client";
import type { NotificationSettings } from "@/lib/types/api";

const settingsKey = $api.queryOptions("get", "/api/notifications/settings").queryKey;
const accountsKey = $api.queryOptions("get", "/api/accounts").queryKey;

export function useNotificationSettings() {
  return $api.useQuery("get", "/api/notifications/settings");
}

function useOptimisticSettings() {
  const queryClient = useQueryClient();

  return {
    async apply(update: (settings: NotificationSettings) => NotificationSettings) {
      await queryClient.cancelQueries({ queryKey: settingsKey });

      const previous = queryClient.getQueryData<NotificationSettings>(settingsKey);

      queryClient.setQueryData<NotificationSettings>(settingsKey, (current) =>
        current === undefined ? current : update(current),
      );

      return { previous };
    },
    rollback(context: { previous: NotificationSettings | undefined } | undefined) {
      queryClient.setQueryData<NotificationSettings>(settingsKey, context?.previous);
    },
    settle() {
      return queryClient.invalidateQueries({ queryKey: settingsKey });
    },
  };
}

function nextReminderMinutes(
  current: number | null,
  patch: -1 | 0 | 5 | 10 | 15 | 30 | 60 | undefined,
): number | null {
  if (patch === undefined) {
    return current;
  }

  return patch === -1 ? null : patch;
}

export function useUpdateNotificationSettings() {
  const optimistic = useOptimisticSettings();

  return $api.useMutation("patch", "/api/notifications/settings", {
    onMutate: ({ body }) =>
      optimistic.apply((settings) => ({
        ...settings,
        showPreviews: body.showPreviews ?? settings.showPreviews,
        reminderMinutes: nextReminderMinutes(settings.reminderMinutes, body.reminderMinutes),
      })),
    onError: (_error, _variables, context) => {
      optimistic.rollback(context);
    },
    onSettled: () => optimistic.settle(),
  });
}

export function useSetAccountNotification() {
  const queryClient = useQueryClient();
  const optimistic = useOptimisticSettings();

  return $api.useMutation("put", "/api/notifications/accounts/{accountId}", {
    onMutate: ({ params, body }) =>
      optimistic.apply((settings) => ({
        ...settings,
        accounts: settings.accounts.map((account) =>
          account.accountId === params.path.accountId
            ? { ...account, notify: body.notify }
            : account,
        ),
      })),
    onError: (_error, _variables, context) => {
      optimistic.rollback(context);
    },
    onSettled: async () => {
      await Promise.all([
        optimistic.settle(),
        queryClient.invalidateQueries({ queryKey: accountsKey }),
      ]);
    },
  });
}
