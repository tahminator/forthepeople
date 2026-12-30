import { useEffect, useState, useSyncExternalStore } from "react";

import { PlaybackTest } from "@/lib/playback-test";

export function usePlaybackTest() {
  const [test] = useState(() => new PlaybackTest());

  useEffect(() => {
    test.connect();

    return () => {
      test.close();
    };
  }, [test]);

  const snapshot = useSyncExternalStore(test.subscribe, test.getSnapshot);

  return { test, snapshot };
}
