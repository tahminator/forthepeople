import { MusicIcon } from "lucide-react";

import { SettingsLinkRow } from "@forthepeople/platform/components/settings/settings-link-row";

import { useSpotifyStatus } from "@/lib/queries/spotify";

export const spotifySettingsTerms = ["spotify", "music", "connect", "disconnect", "premium"];

export function SpotifySettingsRow() {
  const status = useSpotifyStatus();

  return (
    <SettingsLinkRow
      to="/settings/spotify"
      icon={<MusicIcon />}
      iconClassName="bg-chart-5/15 text-chart-5"
      title="Spotify"
      value={
        status.data === undefined
          ? undefined
          : (status.data.account?.displayName ?? "Not connected")
      }
    />
  );
}
