import { MusicIcon } from "lucide-react";
import { useNavigate } from "react-router";

import { EmptyState } from "@forthepeople/ui/components/empty-state";
import { ListRow, ListRowLabel, ListSection } from "@forthepeople/ui/components/list-section";
import { PanelPage } from "@forthepeople/ui/components/page";
import { DetailListSkeleton } from "@forthepeople/ui/components/skeletons";
import { Button } from "@forthepeople/ui/components/ui/button";

import { isDesktopApp } from "@/lib/desktop";
import { useDisconnectSpotify, useSpotifyStatus } from "@/lib/queries/spotify";

const footer = isDesktopApp
  ? "Disconnecting signs this computer out of Spotify. Your library stays as it is."
  : "Disconnecting removes your Spotify sign-in from spot. Your library stays as it is.";

export function SpotifySettingsPage() {
  const status = useSpotifyStatus();
  const disconnect = useDisconnectSpotify();
  const navigate = useNavigate();

  return (
    <PanelPage
      title="Spotify"
      backLabel="Settings"
      backTo="/settings"
      query={status}
      skeleton={<DetailListSkeleton />}
      errorTitle="Couldn’t load your Spotify account"
    >
      {({ account }) =>
        account === undefined ? (
          <EmptyState
            icon={<MusicIcon />}
            title="Not connected"
            description="Go back and connect Spotify to play your music."
          />
        ) : (
          <ListSection header="Connected as" footer={footer}>
            <ListRow>
              <span className="flex size-10 shrink-0 items-center justify-center rounded-full bg-chart-5/15 text-chart-5">
                <MusicIcon className="size-5" aria-hidden="true" />
              </span>
              <ListRowLabel title={account.displayName} subtitle={account.id} />
              <Button
                variant="destructive"
                size="sm"
                disabled={disconnect.isPending}
                onClick={() => {
                  disconnect.mutate(
                    {},
                    {
                      onSuccess: () => {
                        void navigate("/", { replace: true });
                      },
                    },
                  );
                }}
              >
                Disconnect
              </Button>
            </ListRow>
          </ListSection>
        )
      }
    </PanelPage>
  );
}
