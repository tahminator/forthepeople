import { useEffect } from "react";

import { isWindowsApp } from "@/lib/desktop";
import { player } from "@/lib/player/player";
import { connectTaskbar } from "@/lib/player/taskbar";

export function useTaskbar(): void {
  useEffect(() => (isWindowsApp ? connectTaskbar(player) : () => {}), []);
}
