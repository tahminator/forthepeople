import { use } from "react";

import { ShellContext } from "@forthepeople/ui/lib/shell-context";
import type { ShellState } from "@forthepeople/ui/lib/shell-context";

type ShellView = Omit<ShellState, "registerPanel">;

function untitled(): string {
  return "Back";
}

const detached: ShellView = { pathname: "", wide: false, covered: false, titleFor: untitled };

export function useShell(): ShellView {
  return use(ShellContext) ?? detached;
}
