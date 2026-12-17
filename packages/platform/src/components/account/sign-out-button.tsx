import { LogOutIcon } from "lucide-react";
import { toast } from "sonner";

import { useLogout } from "@forthepeople/platform/lib/queries/me";
import { Button } from "@forthepeople/ui/components/ui/button";
import { errorMessage } from "@forthepeople/ui/lib/errors";

export function SignOutButton() {
  const logout = useLogout();

  return (
    <Button
      variant="ghost"
      size="icon-lg"
      className="text-foreground"
      aria-label="Sign out"
      disabled={logout.isPending}
      onClick={() => {
        logout.mutate(
          {},
          {
            onError: (error) => {
              toast.error("Sign out failed", { description: errorMessage(error) });
            },
          },
        );
      }}
    >
      <LogOutIcon />
    </Button>
  );
}
