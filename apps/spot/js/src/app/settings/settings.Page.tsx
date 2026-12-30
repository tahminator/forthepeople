import { useSettingsItems } from "@forthepeople/platform/components/settings/settings-items";
import { SettingsLayout } from "@forthepeople/platform/components/settings/settings-layout";

import {
  SpotifySettingsRow,
  spotifySettingsTerms,
} from "@/app/settings/_components/spotify-settings-row";
import { isDesktopApp } from "@/lib/desktop";

export function SettingsPage() {
  const settings = useSettingsItems();
  const preferences = settings.preferences([
    { key: "spotify", terms: spotifySettingsTerms, row: <SpotifySettingsRow /> },
    settings.appearance,
  ]);

  return (
    <SettingsLayout
      homeLabel="Home"
      suggestion={isDesktopApp ? "Try Spotify or theme." : "Try Spotify, theme, apps, or account."}
      groups={
        isDesktopApp
          ? [preferences]
          : [preferences, settings.workspace([settings.mcp, settings.admin]), settings.account]
      }
    />
  );
}
