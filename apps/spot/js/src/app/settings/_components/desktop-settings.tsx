import {
  DownloadSettingsRow,
  downloadSettingsTerms,
} from "@/app/settings/_components/download-settings-row";
import {
  StartupSettingsRow,
  startupSettingsTerms,
} from "@/app/settings/_components/startup-settings-row";
import {
  UpdateSettingsRow,
  updateSettingsTerms,
} from "@/app/settings/_components/update-settings-row";
import { useDesktopDownload } from "@/lib/queries/desktop-download";
import { useDesktopStartup } from "@/lib/queries/desktop-startup";
import { useDesktopUpdate } from "@/lib/queries/desktop-update";

export function useDesktopSettings() {
  const update = useDesktopUpdate().data;
  const startup = useDesktopStartup().data;
  const downloadSystem = useDesktopDownload();

  return {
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
        key: "startup",
        terms: startupSettingsTerms,
        available: startup !== undefined,
        row: <StartupSettingsRow />,
      },
      {
        key: "update",
        terms: updateSettingsTerms,
        available: update !== undefined && update.status !== "unsupported",
        row: <UpdateSettingsRow />,
      },
    ],
  };
}
