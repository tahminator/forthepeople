import { useEffect } from "react";

export function useAppBadge(total: number | undefined): void {
  useEffect(() => {
    if (total === undefined || !("setAppBadge" in navigator)) {
      return;
    }

    const update = total === 0 ? navigator.clearAppBadge() : navigator.setAppBadge(total);

    void update.catch(() => null);
  }, [total]);
}
