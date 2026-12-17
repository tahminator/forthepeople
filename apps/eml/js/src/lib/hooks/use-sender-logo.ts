import { useSyncExternalStore } from "react";

import { senderLogoStatus, subscribeSenderLogos } from "@/lib/sender-logos";
import type { SenderLogoStatus } from "@/lib/sender-logos";

export function useSenderLogoStatus(domain: string): SenderLogoStatus {
  return useSyncExternalStore(subscribeSenderLogos, () =>
    domain === "" ? "none" : senderLogoStatus(domain, Date.now()),
  );
}
