import { ListMusicIcon, MusicIcon } from "lucide-react";
import { Link, Outlet } from "react-router";

import { DetailPanel } from "@forthepeople/ui/components/detail-panel";
import { EmptyState } from "@forthepeople/ui/components/empty-state";
import { Button } from "@forthepeople/ui/components/ui/button";

import { NowPlaying } from "@/app/player/_components/now-playing";
import { usePlayerValue } from "@/lib/hooks/use-player";

export function PlayerPage() {
  const track = usePlayerValue((snapshot) => snapshot.track);

  return (
    <DetailPanel
      backLabel="Back"
      backTo="/"
      dismiss="close"
      motion="zoom"
      trailing={
        <Button
          variant="ghost"
          size="icon-lg"
          className="rounded-full glass-sm text-foreground"
          asChild
        >
          <Link to="/player/queue" aria-label="Up next" preventScrollReset>
            <ListMusicIcon className="size-5.5" />
          </Link>
        </Button>
      }
    >
      {track === null ? (
        <EmptyState
          icon={<MusicIcon />}
          title="Nothing playing"
          description="Pick a song and it shows up here."
        />
      ) : (
        <NowPlaying track={track} />
      )}
      <Outlet />
    </DetailPanel>
  );
}
