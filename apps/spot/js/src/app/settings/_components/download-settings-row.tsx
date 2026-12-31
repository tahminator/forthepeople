import { DownloadIcon } from "lucide-react";

import { ListLinkRow } from "@forthepeople/ui/components/list-section";

import { desktopDownloadUrl } from "@/lib/desktop-download";
import type { DesktopSystem } from "@/lib/desktop-download";

export const downloadSettingsTerms = ["desktop", "app", "download", "install", "mac", "windows"];

export function DownloadSettingsRow({ system }: { system: DesktopSystem | null }) {
  return (
    <ListLinkRow
      to={desktopDownloadUrl}
      target="_blank"
      rel="noopener noreferrer"
      leading={
        <span className="flex size-10 items-center justify-center rounded-xl bg-primary/15 text-primary [&_svg]:size-5">
          <DownloadIcon />
        </span>
      }
      title={`Get spot for ${system ?? "desktop"}`}
      value={system === "Mac" ? "Apple silicon" : undefined}
      chevron
    />
  );
}
