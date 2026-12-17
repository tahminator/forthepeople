import { $api } from "@forthepeople/platform/lib/api/client";
import { useOptimisticUpdate } from "@forthepeople/platform/lib/queries/optimistic";

import type { NotificationSettings } from "@/lib/types/api";

const settingsKey = $api.queryOptions("get", "/api/notifications/settings").queryKey;

export function useNotificationSettings() {
  return $api.useQuery("get", "/api/notifications/settings");
}

export function useUpdateNotificationSettings() {
  const optimistic = useOptimisticUpdate<NotificationSettings>(settingsKey);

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
  const optimistic = useOptimisticUpdate<NotificationSettings>(settingsKey);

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
