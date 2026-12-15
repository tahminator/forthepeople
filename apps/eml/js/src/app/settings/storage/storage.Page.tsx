import { useState } from "react";
import { toast } from "sonner";

import { DetailPanel } from "@/components/detail-panel";
import { ListRow, ListRowLabel, ListSection } from "@/components/list-section";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { Spinner } from "@/components/ui/spinner";
import { formatBytes } from "@/lib/file-size";
import { useIsStandalone } from "@/lib/hooks/use-is-standalone";
import { useMailCacheStats } from "@/lib/hooks/use-mail-cache-stats";

interface StorageState {
  status: "idle" | "loading" | "ready" | "error";
  usage: number | null;
  quota: number | null;
}

interface CacheCounts {
  listCount: number;
  threadCount: number;
  bodyCount: number;
  totalBytes: number;
}

const initialState: StorageState = {
  status: "idle",
  usage: null,
  quota: null,
};

async function readStorageEstimate(): Promise<StorageState> {
  try {
    const estimate = await navigator.storage.estimate();

    return {
      status: "ready",
      usage: estimate.usage ?? null,
      quota: estimate.quota ?? null,
    };
  } catch {
    return { status: "error", usage: null, quota: null };
  }
}

function formatStorageSummary(state: StorageState): string {
  if (state.status === "error") {
    return "Storage estimate unavailable in this browser";
  }

  if (state.status === "ready" && state.usage !== null && state.quota !== null) {
    return `${formatBytes(state.usage)} used of ${formatBytes(state.quota)}`;
  }

  if (state.status === "ready" && state.usage !== null) {
    return `${formatBytes(state.usage)} used on this device`;
  }

  if (state.status === "ready") {
    return "No usage details reported";
  }

  return "Check how much browser space eml uses";
}

function isCacheEmpty(stats: CacheCounts | null): boolean {
  if (stats === null) {
    return true;
  }

  return (
    stats.listCount === 0 &&
    stats.threadCount === 0 &&
    stats.bodyCount === 0 &&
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

function OfflineMailRows({
  stats,
  clearing,
  onClear,
}: {
  stats: CacheCounts | null;
  clearing: boolean;
  onClear: () => void;
}) {
  const empty = isCacheEmpty(stats);

  return (
    <>
      <CacheStatRow label="Email lists" value={stats?.listCount ?? null} />
      <CacheStatRow label="Threads" value={stats?.threadCount ?? null} />
      <CacheStatRow label="Message bodies" value={stats?.bodyCount ?? null} />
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

function OfflineMailSection() {
  const cache = useMailCacheStats();

  const handleClear = async () => {
    try {
      await cache.clear();
      toast.success("Offline mail cache cleared");
    } catch {
      toast.error("Couldn’t clear cache");
    }
  };

  const rows = (
    <OfflineMailRows
      stats={cache.stats}
      clearing={cache.clearing}
      onClear={() => {
        void handleClear();
      }}
    />
  );

  return (
    <ListSection
      header="Offline mail"
      footer="Cached email lists, threads, and message bodies stored on this device."
    >
      {cache.stats === null ? (
        <output aria-busy="true" aria-label="Loading mail cache" className="contents">
          {rows}
        </output>
      ) : (
        rows
      )}
    </ListSection>
  );
}

function OfflineStorageSection() {
  const standalone = useIsStandalone();
  const [storage, setStorage] = useState<StorageState>(initialState);

  const checkStorage = async () => {
    setStorage((current) => ({ ...current, status: "loading" }));
    setStorage(await readStorageEstimate());
  };

  return (
    <>
      <ListSection header="On-device cache" footer="App assets are cached for fast launch.">
        <ListRow className="not-first:before:left-4">
          <ListRowLabel title="App shell" subtitle="Static assets and offline fallback" />
          <span className="shrink-0 type-subheadline text-muted-foreground">
            {standalone ? "Installed" : "Browser"}
          </span>
        </ListRow>
      </ListSection>
      <OfflineMailSection />
      <ListSection header="Device storage">
        <ListRow className="not-first:before:left-4">
          <ListRowLabel title="Browser storage" subtitle={formatStorageSummary(storage)} />
          <Button
            variant="secondary"
            size="sm"
            disabled={storage.status === "loading"}
            onClick={() => {
              void checkStorage();
            }}
          >
            {storage.status === "loading" ? <Spinner /> : null}
            {storage.status === "ready" ? "Refresh" : "Check"}
          </Button>
        </ListRow>
      </ListSection>
    </>
  );
}

export function StoragePage() {
  return (
    <DetailPanel title="Storage & Cache" backLabel="Settings" backTo="/settings">
      <OfflineStorageSection />
    </DetailPanel>
  );
}
