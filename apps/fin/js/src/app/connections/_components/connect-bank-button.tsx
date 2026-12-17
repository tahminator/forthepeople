import { PlusIcon } from "lucide-react";
import { toast } from "sonner";

import { Button } from "@forthepeople/ui/components/ui/button";
import { Spinner } from "@forthepeople/ui/components/ui/spinner";
import { errorMessage } from "@forthepeople/ui/lib/errors";

import { usePlaidLauncher } from "@/app/connections/_hooks/use-plaid-launcher";
import { useLinkToken } from "@/lib/queries/connections";

export function ConnectBankButton({ labeled = false }: { labeled?: boolean }) {
  const linkToken = useLinkToken();
  const launcher = usePlaidLauncher({
    linkToken: linkToken.data?.linkToken,
    flow: { kind: "connect" },
  });

  return (
    <Button
      size={labeled ? "default" : "icon"}
      aria-label="Connect bank"
      disabled={linkToken.isError ? false : !launcher.ready || launcher.busy}
      onClick={() => {
        if (linkToken.isError) {
          toast.error("Couldn’t start connecting a bank", {
            description: errorMessage(linkToken.error),
          });

          return;
        }

        launcher.launch();
      }}
    >
      {launcher.busy ? <Spinner /> : <PlusIcon />}
      {labeled ? "Connect bank" : null}
    </Button>
  );
}
