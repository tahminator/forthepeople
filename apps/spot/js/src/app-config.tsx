import type { AppConfig } from "@forthepeople/platform/lib/app-config";

import { DesktopSignIn } from "@/components/desktop-sign-in";
import { SpotifyPeople } from "@/components/spotify-people";
import { TermsText } from "@/components/terms-text";
import { WebSignIn } from "@/components/web-sign-in";
import { isDesktopApp } from "@/lib/desktop";
import { musicCache } from "@/lib/music-cache";
import { forgetPlays } from "@/lib/player/play-log";
import { forgetAccessToken } from "@/lib/spotify/token";
import { serverPaths } from "@/server-paths";

export const appConfig: AppConfig = {
  name: "spot",
  tagline: "Your Spotify, on your phone and computer.",
  serverPaths,
  terms: <TermsText />,
  signIn: isDesktopApp ? <DesktopSignIn /> : <WebSignIn />,
  account: {
    erasedOnDelete: [
      "Your Spotify connection (your Spotify library isn’t touched)",
      "Apps connected through MCP and their access",
    ],
    clearLocalData: () => {
      forgetAccessToken();
      forgetPlays();

      return musicCache.clearAll();
    },
  },
  apps: { mcpReads: "what you’re playing" },
  consent: {
    readScope: "spot:read",
    readTitle: "See the song you’re playing and the device it’s on",
    optionalScopes: [
      {
        scope: "spot:control",
        title: "Control what plays",
        subtitle: "Search Spotify, see your devices, and change the song, volume, queue and device",
        short: "control",
        defaultAllowed: true,
      },
    ],
    limits: (allowed) =>
      allowed.includes("spot:control")
        ? "It can’t see or change your Spotify library."
        : "It can’t change what plays, or see or change your Spotify library.",
    dataNotice:
      "What you’re playing and the names of your devices will be sent to this app and the AI model it uses.",
  },
  admin: {
    addUserHint:
      "They can sign in with this Google account. Add their Spotify account in Spotify’s developer dashboard too.",
    deleteUserWarning:
      "They lose access to spot, and their Spotify connection and connected apps are removed. This can’t be undone.",
    section: <SpotifyPeople />,
  },
};
