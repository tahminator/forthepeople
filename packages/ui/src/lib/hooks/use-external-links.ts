import { useEffect } from "react";

import { openExternalInSafari } from "@forthepeople/ui/lib/external-link";

export function useExternalLinks(): void {
  useEffect(() => {
    document.addEventListener("click", openExternalInSafari);

    return () => {
      document.removeEventListener("click", openExternalInSafari);
    };
  }, []);
}
