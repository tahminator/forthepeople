import { usePushStatus } from "@forthepeople/platform/lib/hooks/use-push-status";
import { getPushDevice, subscriptionBody } from "@forthepeople/platform/lib/pwa/push";
import { useSavePushSubscription } from "@forthepeople/platform/lib/queries/push";
import { useOnceWhen } from "@forthepeople/ui/lib/hooks/use-once-when";

export function usePushResync(): void {
  const status = usePushStatus();
  const save = useSavePushSubscription();

  useOnceWhen(status === "on", () => {
    const { subscription } = getPushDevice();

    if (subscription) {
      save.mutate({ body: subscriptionBody(subscription) });
    }
  });
}
