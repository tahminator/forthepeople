import { toast } from "sonner";

import { plainRowClassName, SwitchRow } from "@/app/settings/_components/switch-row";
import { ListRow } from "@/components/list-section";
import { Button } from "@/components/ui/button";
import { Spinner } from "@/components/ui/spinner";
import { errorMessage, retryAfterSeconds } from "@/lib/errors";
import { useIsStandalone } from "@/lib/hooks/use-is-standalone";
import { useTestPushCooldown } from "@/lib/hooks/use-test-push-cooldown";
import { detectPlatform } from "@/lib/pwa/platform";
import { useDisablePush, useEnablePush, useTestPush } from "@/lib/queries/push";

const testCooldownSeconds = 60;

export function PushSwitchRow({ on }: { on: boolean }) {
  const enable = useEnablePush();
  const disable = useDisablePush();

  return (
    <SwitchRow
      title="Notify me of invitations and reminders"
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

export function UnavailableRow({ status }: { status: "unsupported" | "denied" }) {
  const standalone = useIsStandalone();
  const platform = detectPlatform(navigator.userAgent, navigator.maxTouchPoints);
  const ios = platform === "ios-safari" || platform === "ios-other";

  let message = "Notifications for cal are blocked. Allow them in your device’s Settings.";

  if (status === "unsupported") {
    message =
      ios && !standalone
        ? "Notifications need the installed app. Open cal from your Home Screen to turn them on."
        : "This browser can’t receive push notifications.";
  }

  return (
    <ListRow className={plainRowClassName}>
      <p className="type-subheadline text-muted-foreground">{message}</p>
    </ListRow>
  );
}
