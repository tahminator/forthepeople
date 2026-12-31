import { useSettingsItems } from "@forthepeople/platform/components/settings/settings-items";
import { SettingsLayout } from "@forthepeople/platform/components/settings/settings-layout";
import { useMe } from "@forthepeople/platform/lib/queries/me";

import { useDesktopSettings } from "@/app/settings/_components/desktop-settings";
import {
  SpotifySettingsRow,
  spotifySettingsTerms,
} from "@/app/settings/_components/spotify-settings-row";
import { isDesktopApp } from "@/lib/desktop";

export function SettingsPage() {
  const me = useMe();
  const desktop = useDesktopSettings();
  const settings = useSettingsItems();
  const preferences = settings.preferences([
    { key: "spotify", terms: spotifySettingsTerms, row: <SpotifySettingsRow /> },
    ...(isDesktopApp || me.data?.isAdmin !== true ? [] : [settings.notifications]),
    settings.appearance,
  ]);

  return (
    <SettingsLayout
      homeLabel="Home"
      suggestion={
        isDesktopApp
          ? "Try Spotify, theme, startup, or account."
          : "Try Spotify, theme, apps, or account."
      }
      groups={[
        preferences,
        settings.workspace(isDesktopApp ? [settings.admin] : [settings.mcp, settings.admin]),
        settings.account,
        desktop,
      ]}
    />
  );
}
