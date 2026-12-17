import { toast } from "sonner";

import { useQueryCacheStats } from "@forthepeople/platform/lib/hooks/use-query-cache-stats";
import type { OfflineQueryCache, QueryCacheStats } from "@forthepeople/platform/lib/query-cache";
import { ListRow, ListRowLabel, ListSection } from "@forthepeople/ui/components/list-section";
import { Button } from "@forthepeople/ui/components/ui/button";
import { Skeleton } from "@forthepeople/ui/components/ui/skeleton";
import { Spinner } from "@forthepeople/ui/components/ui/spinner";
import { formatBytes } from "@forthepeople/ui/lib/file-size";

function isCacheEmpty<Kind extends string>(stats: QueryCacheStats<Kind> | null): boolean {
  return (
    stats === null || (stats.totalBytes === 0 && stats.counts.every(({ count }) => count === 0))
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

function OfflineCacheRows<Kind extends string>({
  cache,
  stats,
  clearing,
  onClear,
}: {
  cache: OfflineQueryCache<Kind>;
  stats: QueryCacheStats<Kind> | null;
  clearing: boolean;
  onClear: () => void;
}) {
  const rows =
    stats?.counts ??
    Object.values<{ label: string }>(cache.kinds).map(({ label }) => ({ label, count: null }));

  return (
    <>
      {rows.map(({ label, count }) => (
        <CacheStatRow key={label} label={label} value={count} />
      ))}
      <ListRow className="not-first:before:left-4">
        <ListRowLabel
          title="Cache size"
          subtitle={stats === null ? "Calculating…" : formatBytes(stats.totalBytes)}
        />
        <Button
          variant="secondary"
          size="sm"
          disabled={isCacheEmpty(stats) || clearing}
          onClick={onClear}
        >
          {clearing ? <Spinner /> : null}
          Clear cache
        </Button>
      </ListRow>
    </>
  );
}

interface OfflineCacheSectionProps<Kind extends string> {
  cache: OfflineQueryCache<Kind>;
  name: string;
  header: string;
  footer: string;
}

export function OfflineCacheSection<Kind extends string>({
  cache,
  name,
  header,
  footer,
}: OfflineCacheSectionProps<Kind>) {
  const cacheStats = useQueryCacheStats(cache);

  const handleClear = async () => {
    try {
      await cacheStats.clear();
      toast.success(`Offline ${name} cleared`);
    } catch {
      toast.error("Couldn’t clear cache");
    }
  };

  const rows = (
    <OfflineCacheRows
      cache={cache}
      stats={cacheStats.stats}
      clearing={cacheStats.clearing}
      onClear={() => {
        void handleClear();
      }}
    />
  );

  return (
    <ListSection header={header} footer={footer}>
      {cacheStats.stats === null ? (
        <output aria-busy="true" aria-label={`Loading ${name}`} className="contents">
          {rows}
        </output>
      ) : (
        rows
      )}
    </ListSection>
  );
}
