import { useCallback, useState } from "react";

export function usePanelCount() {
  const [count, setCount] = useState(0);
  const register = useCallback(() => {
    setCount((current) => current + 1);

    return () => {
      setCount((current) => current - 1);
    };
  }, []);

  return [count, register] as const;
}
