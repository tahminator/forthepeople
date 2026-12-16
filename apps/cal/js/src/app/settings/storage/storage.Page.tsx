import { useState } from "react";

import { OfflineEventsSection } from "@/app/settings/_components/offline-events-section";
import { DetailPanel } from "@/components/detail-panel";
import { ListRow, ListRowLabel, ListSection } from "@/components/list-section";
import { Button } from "@/components/ui/button";
import { Spinner } from "@/components/ui/spinner";
import { formatBytes } from "@/lib/file-size";
import { useIsStandalone } from "@/lib/hooks/use-is-standalone";

interface StorageState {
  status: "idle" | "loading" | "ready" | "error";
  usage: number | null;
  quota: number | null;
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

  return "Check how much browser space cal uses";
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
      <OfflineEventsSection />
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
