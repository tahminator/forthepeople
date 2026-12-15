import { useQueryClient } from "@tanstack/react-query";

import { $api } from "@/lib/api/client";
import type { NotificationSettings } from "@/lib/types/api";

const settingsKey = $api.queryOptions("get", "/api/notifications/settings").queryKey;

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

export function useUpdateNotificationSettings() {
  const optimistic = useOptimisticSettings();

  return $api.useMutation("patch", "/api/notifications/settings", {
    onMutate: ({ body }) =>
      optimistic.apply((settings) => ({ ...settings, showPreviews: body.showPreviews })),
    onError: (_error, _variables, context) => {
      optimistic.rollback(context);
    },
    onSettled: () => optimistic.settle(),
  });
}

export function useUpdateMailboxNotifications() {
  const optimistic = useOptimisticSettings();

  return $api.useMutation("put", "/api/notifications/mailboxes/{mailboxId}", {
    onMutate: ({ params, body }) =>
      optimistic.apply((settings) => ({
        ...settings,
        mailboxes: settings.mailboxes.map((entry) =>
          entry.mailboxId === params.path.mailboxId ? { ...entry, notify: body.notify } : entry,
        ),
      })),
    onError: (_error, _variables, context) => {
      optimistic.rollback(context);
    },
    onSettled: () => optimistic.settle(),
  });
}
