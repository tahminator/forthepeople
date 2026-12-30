import { CopyIcon } from "lucide-react";
import type { ComponentProps } from "react";
import { toast } from "sonner";

import { Button } from "@forthepeople/ui/components/ui/button";
import { errorMessage } from "@forthepeople/ui/lib/errors";

import { useCopyText } from "@/lib/queries/clipboard";

type CopyButtonProps = Omit<ComponentProps<typeof Button>, "onClick"> & {
  getText: () => string;
  copied: string;
};

export function CopyButton({ getText, copied, children, ...props }: CopyButtonProps) {
  const copy = useCopyText();

  return (
    <Button
      type="button"
      disabled={copy.isPending}
      {...props}
      onClick={() => {
        copy.mutate(getText(), {
          onSuccess: () => {
            toast.success(copied);
          },
          onError: (error) => {
            toast.error(errorMessage(error));
          },
        });
      }}
    >
      <CopyIcon />
      {children}
    </Button>
  );
}
