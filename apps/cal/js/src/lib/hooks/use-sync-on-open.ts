import { useEffect, useEffectEvent } from "react";

let synced = false;

export function useSyncOnOpen(ready: boolean, sync: () => void): void {
  const run = useEffectEvent(sync);

  useEffect(() => {
    if (!ready || synced) {
      return;
    }

    synced = true;
    run();
  }, [ready]);
}
