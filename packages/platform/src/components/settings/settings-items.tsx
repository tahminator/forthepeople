import {
  BellIcon,
  BotIcon,
  HardDriveIcon,
  PaletteIcon,
  ShieldIcon,
  UserRoundIcon,
} from "lucide-react";

import type {
  SettingsItem,
  SettingsListGroup,
} from "@forthepeople/platform/components/settings/settings-layout";
import { SettingsLinkRow } from "@forthepeople/platform/components/settings/settings-link-row";
import { usePushStatus } from "@forthepeople/platform/lib/hooks/use-push-status";
import type { PushStatus } from "@forthepeople/platform/lib/hooks/use-push-status";
import { useMe } from "@forthepeople/platform/lib/queries/me";
import { useTextSize } from "@forthepeople/ui/components/text-size-provider";
import { useTheme } from "@forthepeople/ui/components/theme-provider";
import type { TextSizePreference } from "@forthepeople/ui/lib/hooks/use-text-size";

const notificationTerms = [
  "notifications",
  "push",
  "alerts",
  "previews",
  "reminders",
  "badge",
  "sound",
  "bell",
];

const appearanceTerms = [
  "appearance",
  "theme",
  "dark",
  "light",
  "system",
  "text",
  "size",
  "font",
  "scale",
  "display",
];

const storageTerms = ["storage", "cache", "offline", "data", "device", "space", "shell"];

const mcpTerms = ["mcp", "apps", "ai", "claude", "oauth", "connected", "endpoint", "bot"];

const adminTerms = [
  "admin",
  "people",
  "users",
  "allow",
  "access",
  "permissions",
  "shield",
  "workspace",
];

const accountTerms = [
  "account",
  "profile",
  "email",
  "sign out",
  "logout",
  "delete",
  "erase",
  "terms",
];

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

function NotificationsRow() {
  const pushStatus = usePushStatus();

  return (
    <SettingsLinkRow
      to="/settings/notifications"
      icon={<BellIcon />}
      iconClassName="bg-destructive/15 text-destructive"
      title="Notifications"
      value={pushStatus === null ? undefined : pushLabels[pushStatus]}
    />
  );
}

function AppearanceRow() {
  const theme = useTheme();
  const textSize = useTextSize();

  return (
    <SettingsLinkRow
      to="/settings/appearance"
      icon={<PaletteIcon />}
      iconClassName="bg-primary/15 text-primary"
      title="Appearance & Text"
      value={appearanceSummary(theme.preference, textSize.preference)}
    />
  );
}

function AccountRow() {
  const me = useMe();

  return (
    <SettingsLinkRow
      to="/settings/account"
      icon={<UserRoundIcon />}
      iconClassName="bg-chart-4/15 text-chart-4"
      title="Account"
      value={me.data?.isAdmin === true ? "Admin" : undefined}
    />
  );
}

export function useSettingsItems() {
  const me = useMe();

  return {
    notifications: {
      key: "notifications",
      terms: notificationTerms,
      row: <NotificationsRow />,
    } satisfies SettingsItem,
    appearance: {
      key: "appearance",
      terms: appearanceTerms,
      row: <AppearanceRow />,
    } satisfies SettingsItem,
    storage: {
      key: "storage",
      terms: storageTerms,
      row: (
        <SettingsLinkRow
          to="/settings/storage"
          icon={<HardDriveIcon />}
          iconClassName="bg-chart-3/15 text-chart-3"
          title="Storage & Cache"
          value="On device"
        />
      ),
    } satisfies SettingsItem,
    mcp: {
      key: "mcp",
      terms: mcpTerms,
      row: (
        <SettingsLinkRow
          to="/auth/apps"
          icon={<BotIcon />}
          iconClassName="bg-warning/15 text-warning"
          title="MCP"
          value="In auth"
        />
      ),
    } satisfies SettingsItem,
    admin: {
      key: "admin",
      terms: adminTerms,
      available: me.data?.isAdmin === true,
      row: (
        <SettingsLinkRow
          to="/auth/admin"
          icon={<ShieldIcon />}
          iconClassName="bg-chart-5/15 text-chart-5"
          title="People and access"
        />
      ),
    } satisfies SettingsItem,
    preferences: (items: SettingsItem[]): SettingsListGroup => ({
      key: "preferences",
      header: "Preferences",
      items,
    }),
    workspace: (items: SettingsItem[]): SettingsListGroup => ({
      key: "workspace",
      header: "Workspace",
      items,
    }),
    account: {
      key: "account",
      header: "Account",
      items: [
        {
          key: "account",
          terms: [...accountTerms, me.data?.email ?? "", me.data?.name ?? ""],
          row: <AccountRow />,
        },
      ],
    } satisfies SettingsListGroup,
  };
}
