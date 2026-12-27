import { useEffect } from "react";

import { useContinueSignIn } from "@/lib/queries/requests";

const started = new Set<string>();

export function useAutoContinue(requestId: string) {
  const proceed = useContinueSignIn();
  const { mutate } = proceed;

  useEffect(() => {
    if (started.has(requestId)) {
      return;
    }

    started.add(requestId);
    mutate(
      { params: { path: { requestId } } },
      {
        onSuccess: ({ redirectTo }) => {
          globalThis.location.replace(redirectTo);
        },
      },
    );
  }, [mutate, requestId]);

  return proceed;
}
