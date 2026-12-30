import { LogOutIcon } from "lucide-react";

import { ThemeToggle } from "@forthepeople/ui/components/theme-provider";
import { Button } from "@forthepeople/ui/components/ui/button";

import { useSignOut } from "@/lib/queries/session";

export function PlayerToolbar() {
  const signOut = useSignOut();

  return (
    <div className="flex items-center rounded-full glass-sm">
      <ThemeToggle />
      <Button
        variant="ghost"
        size="icon-lg"
        className="text-foreground"
        aria-label="Sign out"
        disabled={signOut.isPending}
        onClick={() => {
          signOut.mutate();
        }}
      >
        <LogOutIcon />
      </Button>
    </div>
  );
}
