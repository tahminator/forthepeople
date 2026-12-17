import { toast } from "sonner";

import { useTestPushCooldown } from "@forthepeople/platform/lib/hooks/use-test-push-cooldown";
import { useTestPush } from "@forthepeople/platform/lib/queries/push";
import { Button } from "@forthepeople/ui/components/ui/button";
import { Spinner } from "@forthepeople/ui/components/ui/spinner";
import { errorMessage, retryAfterSeconds } from "@forthepeople/ui/lib/errors";

const testCooldownSeconds = 60;

export function SendTestButton() {
  const test = useTestPush();
  const cooldown = useTestPushCooldown();
  const waiting = cooldown.seconds > 0;

  return (
    <Button
      variant="outline"
      className="self-start tabular-nums"
      disabled={test.isPending || waiting}
      onClick={() => {
        test.mutate(undefined, {
          onSuccess: () => {
            cooldown.start(testCooldownSeconds);
            toast.success(
              "Test notification in 10 seconds. Lock your phone or switch apps to see it.",
            );
          },
          onError: (error) => {
            const retryAfter = retryAfterSeconds(error);

            if (retryAfter !== null) {
              cooldown.start(retryAfter);
            }

            toast.error(errorMessage(error));
          },
        });
      }}
    >
      {test.isPending ? <Spinner /> : null}
      {waiting ? `Send test (${cooldown.seconds}s)` : "Send test"}
    </Button>
  );
}
