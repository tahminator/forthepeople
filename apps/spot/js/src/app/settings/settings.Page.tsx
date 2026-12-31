import { useSettingsItems } from "@forthepeople/platform/components/settings/settings-items";
import { SettingsLayout } from "@forthepeople/platform/components/settings/settings-layout";
import { useMe } from "@forthepeople/platform/lib/queries/me";

import {
  DownloadSettingsRow,
  downloadSettingsTerms,
} from "@/app/settings/_components/download-settings-row";
import {
  SpotifySettingsRow,
  spotifySettingsTerms,
} from "@/app/settings/_components/spotify-settings-row";
import {
  UpdateSettingsRow,
  updateSettingsTerms,
} from "@/app/settings/_components/update-settings-row";
import { isDesktopApp } from "@/lib/desktop";
import { useDesktopDownload } from "@/lib/queries/desktop-download";
import { useDesktopUpdate } from "@/lib/queries/desktop-update";

export function SettingsPage() {
  const me = useMe();
  const update = useDesktopUpdate().data;
  const downloadSystem = useDesktopDownload();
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
          ? "Try Spotify, theme, updates, or account."
          : "Try Spotify, theme, apps, or account."
      }
      groups={[
        preferences,
        settings.workspace(isDesktopApp ? [settings.admin] : [settings.mcp, settings.admin]),
        settings.account,
        {
          key: "desktop",
          header: "Desktop app",
          items: [
            {
              key: "download",
              terms: downloadSettingsTerms,
              available: downloadSystem !== null,
              row: <DownloadSettingsRow system={downloadSystem} />,
            },
            {
              key: "update",
              terms: updateSettingsTerms,
              available: update !== undefined && update.status !== "unsupported",
              row: <UpdateSettingsRow />,
            },
          ],
        },
      ]}
    />
  );
}
