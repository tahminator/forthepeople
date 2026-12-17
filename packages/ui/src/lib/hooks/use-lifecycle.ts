import { useEffect, useEffectEvent } from "react";

interface Lifecycle {
  onHide: () => void;
  onUnmount: () => void;
}

export function useLifecycle({ onHide, onUnmount }: Lifecycle): void {
  const handleHide = useEffectEvent(onHide);
  const handleUnmount = useEffectEvent(onUnmount);

  useEffect(() => {
    const hide = () => {
      if (document.visibilityState === "hidden") {
        handleHide();
      }
    };

    document.addEventListener("visibilitychange", hide);
    globalThis.addEventListener("pagehide", handleHide);

    return () => {
      document.removeEventListener("visibilitychange", hide);
      globalThis.removeEventListener("pagehide", handleHide);
      handleUnmount();
    };
  }, []);
}
