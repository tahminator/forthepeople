import { useEffect, useState } from "react";

export function useDwell(key: string, delayMs: number): boolean {
  const [dwelled, setDwelled] = useState<string | null>(null);

  useEffect(() => {
    const timer = globalThis.setTimeout(() => {
      setDwelled(key);
    }, delayMs);

    return () => {
      clearTimeout(timer);
    };
  }, [key, delayMs]);

  return dwelled === key;
}
