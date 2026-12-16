import { toast } from "sonner";

import { ListRow, ListRowLabel, ListSection } from "@/components/list-section";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { Spinner } from "@/components/ui/spinner";
import type { EventCacheStats } from "@/lib/event-cache";
import { formatBytes } from "@/lib/file-size";
import { useEventCacheStats } from "@/lib/hooks/use-event-cache-stats";

function isCacheEmpty(stats: EventCacheStats | null): boolean {
  if (stats === null) {
    return true;
  }

  return (
    stats.rangeCount === 0 &&
    stats.eventCount === 0 &&
    stats.calendarCount === 0 &&
    stats.totalBytes === 0
  );
}

function CacheStatRow({ label, value }: { label: string; value: number | null }) {
  return (
    <ListRow className="not-first:before:left-4">
      <ListRowLabel title={label} />
      {value === null ? (
        <Skeleton className="h-4 w-10 shrink-0" />
      ) : (
        <span className="shrink-0 type-subheadline text-muted-foreground tabular-nums">
          {value}
        </span>
      )}
    </ListRow>
  );
}

function OfflineEventsRows({
  stats,
  clearing,
  onClear,
}: {
  stats: EventCacheStats | null;
  clearing: boolean;
  onClear: () => void;
}) {
  const empty = isCacheEmpty(stats);

  return (
    <>
      <CacheStatRow label="Date ranges" value={stats?.rangeCount ?? null} />
      <CacheStatRow label="Events" value={stats?.eventCount ?? null} />
      <CacheStatRow label="Calendar lists" value={stats?.calendarCount ?? null} />
      <ListRow className="not-first:before:left-4">
        <ListRowLabel
          title="Cache size"
          subtitle={stats === null ? "Calculating…" : formatBytes(stats.totalBytes)}
        />
        <Button variant="secondary" size="sm" disabled={empty || clearing} onClick={onClear}>
          {clearing ? <Spinner /> : null}
          Clear cache
        </Button>
      </ListRow>
    </>
  );
}

export function OfflineEventsSection() {
  const cache = useEventCacheStats();

  const handleClear = async () => {
    try {
      await cache.clear();
      toast.success("Offline event cache cleared");
    } catch {
      toast.error("Couldn’t clear cache");
    }
  };

  const rows = (
    <OfflineEventsRows
      stats={cache.stats}
      clearing={cache.clearing}
      onClear={() => {
        void handleClear();
      }}
    />
  );

  return (
    <ListSection
      header="Offline events"
      footer="Cached date ranges, events, and calendar lists stored on this device."
    >
      {cache.stats === null ? (
        <output aria-busy="true" aria-label="Loading event cache" className="contents">
          {rows}
        </output>
      ) : (
        rows
      )}
    </ListSection>
  );
}
