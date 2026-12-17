import { LogOutIcon } from "lucide-react";
import { toast } from "sonner";

import { useLogout } from "@forthepeople/platform/lib/queries/me";
import { ListRow } from "@forthepeople/ui/components/list-section";
import { Button } from "@forthepeople/ui/components/ui/button";
import { errorMessage } from "@forthepeople/ui/lib/errors";

export function SignOutRow() {
  const logout = useLogout();

  return (
    <ListRow className="p-0">
      <Button
        variant="ghost"
        className="h-13 w-full rounded-none text-destructive hover:bg-transparent active:bg-fill"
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
        Sign out
      </Button>
    </ListRow>
  );
}
