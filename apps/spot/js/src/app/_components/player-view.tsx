import { FormError } from "@forthepeople/ui/components/form-error";
import { PageHeader } from "@forthepeople/ui/components/page-header";

import { CheckList } from "@/app/_components/check-list";
import { CopyButton } from "@/app/_components/copy-button";
import { NowPlaying } from "@/app/_components/now-playing";
import { PlayerToolbar } from "@/app/_components/player-toolbar";
import { SongForm } from "@/app/_components/song-form";
import { toReport } from "@/lib/checks";
import { usePlaybackTest } from "@/lib/hooks/use-playback-test";

export function PlayerView() {
  const { test, snapshot } = usePlaybackTest();

  return (
    <main className="mx-auto flex w-full max-w-2xl flex-col gap-6 px-4 pt-4 pb-8">
      <PageHeader title="Playback test" actions={<PlayerToolbar />} />
      {snapshot.song === null ? null : (
        <NowPlaying
          song={snapshot.song}
          onToggle={() => {
            void test.togglePlay();
          }}
        />
      )}
      <SongForm
        ready={snapshot.readyMs !== null}
        starting={snapshot.starting}
        onPlay={(track) => {
          void test.play(track);
        }}
      />
      {snapshot.errors.length === 0 ? null : (
        <FormError title="Playback failed" error={new Error(snapshot.errors.join("\n"))} />
      )}
      <CheckList snapshot={snapshot} />
      <CopyButton
        variant="secondary"
        size="lg"
        getText={() => toReport(snapshot)}
        copied="Results copied"
      >
        Copy results
      </CopyButton>
    </main>
  );
}
