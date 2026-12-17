import { toast } from "sonner";

import {
  plainRowClassName,
  SwitchRow,
} from "@forthepeople/platform/components/settings/switch-row";
import { useTestPushCooldown } from "@forthepeople/platform/lib/hooks/use-test-push-cooldown";
import {
  useDisablePush,
  useEnablePush,
  useTestPush,
} from "@forthepeople/platform/lib/queries/push";
import { ListRow } from "@forthepeople/ui/components/list-section";
import { Button } from "@forthepeople/ui/components/ui/button";
import { Spinner } from "@forthepeople/ui/components/ui/spinner";
import { errorMessage, retryAfterSeconds } from "@forthepeople/ui/lib/errors";

const testCooldownSeconds = 60;

export function PushSwitchRow({ on, title }: { on: boolean; title: string }) {
  const enable = useEnablePush();
  const disable = useDisablePush();

  return (
    <SwitchRow
      title={title}
      checked={on}
      disabled={enable.isPending || disable.isPending}
      onCheckedChange={(checked) => {
        const mutation = checked ? enable : disable;

        mutation.mutate(undefined, {
          onError: (error) => {
            toast.error(
              checked ? "Couldn’t turn on notifications" : "Couldn’t turn off notifications",
              { description: errorMessage(error) },
            );
          },
        });
      }}
    />
  );
}

export function SendTestRow() {
  const test = useTestPush();
  const cooldown = useTestPushCooldown();
  const waiting = cooldown.seconds > 0;

  return (
    <ListRow className={plainRowClassName}>
      <span className="flex-1 type-body">Send test notification</span>
      <Button
        variant="secondary"
        size="sm"
        className="tabular-nums"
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
        {waiting ? `Send (${cooldown.seconds}s)` : "Send"}
      </Button>
    </ListRow>
  );
}
