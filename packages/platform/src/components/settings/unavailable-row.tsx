import { plainRowClassName } from "@forthepeople/platform/components/settings/switch-row";
import { useAppConfig } from "@forthepeople/platform/lib/app-config";
import { detectPlatform } from "@forthepeople/platform/lib/pwa/platform";
import { ListRow } from "@forthepeople/ui/components/list-section";
import { useIsStandalone } from "@forthepeople/ui/lib/hooks/use-is-standalone";

export function UnavailableRow({ status }: { status: "unsupported" | "denied" }) {
  const { name } = useAppConfig();
  const standalone = useIsStandalone();
  const platform = detectPlatform(navigator.userAgent, navigator.maxTouchPoints);
  const ios = platform === "ios-safari" || platform === "ios-other";

  let message = `Notifications for ${name} are blocked. Allow them in your device’s Settings.`;

  if (status === "unsupported") {
    message =
      ios && !standalone
        ? `Notifications need the installed app. Open ${name} from your Home Screen to turn them on.`
        : "This browser can’t receive push notifications.";
  }

  return (
    <ListRow className={plainRowClassName}>
      <p className="type-subheadline text-muted-foreground">{message}</p>
    </ListRow>
  );
}
