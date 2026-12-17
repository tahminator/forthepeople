import { OfflineCacheSection } from "@forthepeople/platform/components/settings/offline-cache-section";
import { StoragePage as SharedStoragePage } from "@forthepeople/platform/components/settings/storage-page";

import { mailCache } from "@/lib/mail-cache";

export function StoragePage() {
  return (
    <SharedStoragePage>
      <OfflineCacheSection
        cache={mailCache}
        name="mail cache"
        header="Offline mail"
        footer="Cached email lists, threads, and message bodies stored on this device."
      />
    </SharedStoragePage>
  );
}
