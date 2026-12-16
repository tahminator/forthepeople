import {
  BellIcon,
  BotIcon,
  HardDriveIcon,
  PaletteIcon,
  PenLineIcon,
  ShieldIcon,
  UserRoundIcon,
} from "lucide-react";

import { useTextSize } from "@/app/_components/text-size-provider";
import { useTheme } from "@/app/_components/theme-provider";
import { CalSettingsRow } from "@/app/settings/_components/cal-settings-row";
import { SettingsLinkRow } from "@/app/settings/_components/settings-link-row";
import {
  adminTerms,
  appearanceTerms,
  mcpTerms,
  notificationTerms,
  signatureTerms,
  storageTerms,
} from "@/app/settings/_hooks/use-settings-search";
import type { SettingsMatchFn } from "@/app/settings/_hooks/use-settings-search";
import { ListSection } from "@/components/list-section";
import { usePushStatus } from "@/lib/hooks/use-push-status";
import type { PushStatus } from "@/lib/hooks/use-push-status";
import type { TextSizePreference } from "@/lib/hooks/use-text-size";
import { useMe } from "@/lib/queries/me";

export { SettingsFooter } from "@/app/settings/_components/settings-footer";

const themeLabels: Record<"dark" | "light" | "system", string> = {
  light: "Light",
  dark: "Dark",
  system: "System",
};

const pushLabels: Record<PushStatus, string> = {
  on: "On",
  off: "Off",
  denied: "Blocked",
  unsupported: "Unavailable",
  disabled: "Unavailable",
};

function appearanceSummary(
  themePreference: "dark" | "light" | "system",
  textPreference: TextSizePreference,
): string {
  const themeLabel = themeLabels[themePreference];
  const scalePercent = textPreference === "system" ? 100 : Math.round(textPreference * 100);

  return `${themeLabel} · ${scalePercent}%`;
}

export function PreferencesSection({ matches }: { matches?: SettingsMatchFn }) {
  const pushStatus = usePushStatus();
  const theme = useTheme();
  const textSize = useTextSize();
  const isMatch = matches ?? (() => true);
  const showNotifications = isMatch(notificationTerms);
  const showAppearance = isMatch(appearanceTerms);
  const showStorage = isMatch(storageTerms);
  const showSignatures = isMatch(signatureTerms);

  if (!showNotifications && !showAppearance && !showStorage && !showSignatures) {
    return null;
  }

  return (
    <ListSection header="Preferences">
      {showNotifications ? (
        <SettingsLinkRow
          to="/settings/notifications"
          icon={<BellIcon />}
          iconClassName="bg-destructive/15 text-destructive"
          title="Notifications"
          subtitle="Push alerts and previews"
          value={pushStatus === null ? undefined : pushLabels[pushStatus]}
        />
      ) : null}
      {showAppearance ? (
        <SettingsLinkRow
          to="/settings/appearance"
          icon={<PaletteIcon />}
          iconClassName="bg-primary/15 text-primary"
          title="Appearance & Text"
          subtitle="Theme and text size"
          value={appearanceSummary(theme.preference, textSize.preference)}
        />
      ) : null}
      {showSignatures ? (
        <SettingsLinkRow
          to="/settings/signatures"
          icon={<PenLineIcon />}
          iconClassName="bg-chart-2/15 text-chart-2"
          title="Signatures"
          subtitle="Per-mailbox email signatures"
        />
      ) : null}
      {showStorage ? (
        <SettingsLinkRow
          to="/settings/storage"
          icon={<HardDriveIcon />}
          iconClassName="bg-chart-3/15 text-chart-3"
          title="Storage & Cache"
          subtitle="On-device mail cache"
          value="On device"
        />
      ) : null}
    </ListSection>
  );
}

export function AccountSections({ matches }: { matches?: SettingsMatchFn }) {
  const me = useMe();
  const isMatch = matches ?? (() => true);
  const showMcp = isMatch(mcpTerms);
  const showAdmin = me.data?.isAdmin === true && isMatch(adminTerms);
  const showAccount = isMatch([
    "account",
    "profile",
    "email",
    "sign out",
    "logout",
    "delete",
    "erase",
    "terms",
    me.data?.email ?? "",
    me.data?.name ?? "",
  ]);

  return (
    <>
      {showMcp || showAdmin ? (
        <ListSection header="Workspace">
          {showMcp ? (
            <SettingsLinkRow
              to="/settings/apps"
              icon={<BotIcon />}
              iconClassName="bg-warning/15 text-warning"
              title="MCP"
              subtitle="Connected AI apps"
            />
          ) : null}
          <CalSettingsRow {...(matches === undefined ? {} : { matches })} />
          {showAdmin ? (
            <SettingsLinkRow
              to="/settings/admin"
              icon={<ShieldIcon />}
              iconClassName="bg-chart-5/15 text-chart-5"
              title="Admin"
              subtitle="Allowed users"
            />
          ) : null}
        </ListSection>
      ) : null}
      {showAccount ? (
        <ListSection header="Account">
          <SettingsLinkRow
            to="/settings/account"
            icon={<UserRoundIcon />}
            iconClassName="bg-chart-4/15 text-chart-4"
            title="Account"
            subtitle={me.data?.email ?? "Profile, sign out & delete"}
            value={me.data?.isAdmin === true ? "Admin" : undefined}
          />
        </ListSection>
      ) : null}
    </>
  );
}
