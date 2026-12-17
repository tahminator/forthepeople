import { use, useEffect } from "react";

import { ShellContext } from "@forthepeople/ui/lib/shell-context";

export function useShellPanel() {
  const shell = use(ShellContext);
  const register = shell?.registerPanel;

  useEffect(() => register?.(), [register]);
}
