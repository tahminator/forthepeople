import { useState } from "react";
import type { ReactNode } from "react";

import { useAppConfig } from "@forthepeople/platform/lib/app-config";
import { DetailPanel } from "@forthepeople/ui/components/detail-panel";
import { ListRow, ListRowLabel, ListSection } from "@forthepeople/ui/components/list-section";
import { Button } from "@forthepeople/ui/components/ui/button";
import { Spinner } from "@forthepeople/ui/components/ui/spinner";
import { formatBytes } from "@forthepeople/ui/lib/file-size";
import { useIsStandalone } from "@forthepeople/ui/lib/hooks/use-is-standalone";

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

function formatStorageSummary(state: StorageState, appName: string): string {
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

  return `Check how much browser space ${appName} uses`;
}

export function StoragePage({ children }: { children?: ReactNode }) {
  const { name } = useAppConfig();
  const standalone = useIsStandalone();
  const [storage, setStorage] = useState<StorageState>(initialState);

  const checkStorage = async () => {
    setStorage((current) => ({ ...current, status: "loading" }));
    setStorage(await readStorageEstimate());
  };

  return (
    <DetailPanel title="Storage & Cache" backLabel="Settings" backTo="/settings">
      <ListSection header="On-device cache" footer="App assets are cached for fast launch.">
        <ListRow className="not-first:before:left-4">
          <ListRowLabel title="App shell" subtitle="Static assets and offline fallback" />
          <span className="shrink-0 type-subheadline text-muted-foreground">
            {standalone ? "Installed" : "Browser"}
          </span>
        </ListRow>
      </ListSection>
      {children}
      <ListSection header="Device storage">
        <ListRow className="not-first:before:left-4">
          <ListRowLabel title="Browser storage" subtitle={formatStorageSummary(storage, name)} />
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
    </DetailPanel>
  );
}
