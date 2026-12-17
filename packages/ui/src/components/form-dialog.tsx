import { useState } from "react";
import type { ReactNode } from "react";

import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@forthepeople/ui/components/ui/dialog";

interface FormDialogProps {
  trigger: ReactNode;
  title: string;
  description?: ReactNode;
  onOpenChange?: (open: boolean) => void;
  children: (close: () => void) => ReactNode;
}

export function FormDialog({
  trigger,
  title,
  description,
  onOpenChange,
  children,
}: FormDialogProps) {
  const [open, setOpen] = useState(false);

  return (
    <Dialog
      open={open}
      onOpenChange={(next) => {
        setOpen(next);
        onOpenChange?.(next);
      }}
    >
      <DialogTrigger asChild>{trigger}</DialogTrigger>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{title}</DialogTitle>
          {description === undefined ? null : <DialogDescription>{description}</DialogDescription>}
        </DialogHeader>
        {children(() => {
          setOpen(false);
        })}
      </DialogContent>
    </Dialog>
  );
}
