import { useLayoutEffect, useRef, useState } from "react";

import type { SwipeTouchHandlers } from "@forthepeople/ui/lib/swipe-touch";

export function useTouchForwarder(handlers: SwipeTouchHandlers): SwipeTouchHandlers {
  const latest = useRef(handlers);
  const [forwarder] = useState<SwipeTouchHandlers>(() => ({
    onTouchStart: (event) => {
      latest.current.onTouchStart(event);
    },
    onTouchMove: (event) => {
      latest.current.onTouchMove(event);
    },
    onTouchEnd: () => {
      latest.current.onTouchEnd();
    },
  }));

  useLayoutEffect(() => {
    latest.current = handlers;
  });

  return forwarder;
}
