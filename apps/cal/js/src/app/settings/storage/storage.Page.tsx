import { OfflineCacheSection } from "@forthepeople/platform/components/settings/offline-cache-section";
import { StoragePage as SharedStoragePage } from "@forthepeople/platform/components/settings/storage-page";

import { eventCache } from "@/lib/event-cache";

export function StoragePage() {
  return (
    <SharedStoragePage>
      <OfflineCacheSection cache={eventCache} name="event cache" header="Offline events" />
    </SharedStoragePage>
  );
}
