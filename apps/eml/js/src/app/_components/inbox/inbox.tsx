import { FilterChips } from "@/app/_components/inbox/filter-chips";
import { InboxHeader } from "@/app/_components/inbox/inbox-header";
import { ReauthBanner } from "@/app/_components/inbox/reauth-banner";
import { ThreadList } from "@/app/_components/inbox/thread-list";
import { PullIndicator } from "@/components/pull-indicator";
import { SearchField } from "@/components/search-field";
import { useMailboxScope } from "@/lib/hooks/use-mailbox-scope";
import { usePullToRefresh } from "@/lib/hooks/use-pull-to-refresh";
import { useSync } from "@/lib/queries/sync";

export function Inbox() {
  const scope = useMailboxScope();
  const sync = useSync();
  const [pullRef, pull] = usePullToRefresh(() =>
    sync.mutateAsync({ mailboxId: scope.mailboxId }).catch(() => null),
  );

  return (
    <div
      ref={pullRef}
      className="relative flex flex-1 flex-col gap-4"
      style={{
        transform: pull.distance === 0 ? undefined : `translateY(${pull.distance}px)`,
        transition: pull.settling && !pull.reducedMotion ? "transform 220ms ease-out" : undefined,
      }}
    >
      <PullIndicator progress={pull.progress} refreshing={pull.phase === "refreshing"} />
      <InboxHeader scope={scope} />
      <SearchField
        committed={scope.q}
        onCommit={scope.setQuery}
        label="Search mail"
        placeholder="Search mail"
      />
      <FilterChips scope={scope} />
      <ReauthBanner mailboxes={scope.mailboxes} />
      <ThreadList scope={scope} />
    </div>
  );
}
