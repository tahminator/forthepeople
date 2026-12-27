import { LogOutIcon } from "lucide-react";
import { toast } from "sonner";

import { ListRow } from "@forthepeople/ui/components/list-section";
import { Button } from "@forthepeople/ui/components/ui/button";
import { Spinner } from "@forthepeople/ui/components/ui/spinner";
import { errorMessage } from "@forthepeople/ui/lib/errors";

import { useLogout } from "@/lib/queries/me";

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
        {logout.isPending ? <Spinner /> : <LogOutIcon />}
        Sign out
      </Button>
    </ListRow>
  );
}
