import { ChevronRightIcon, TriangleAlertIcon } from "lucide-react";
import { Link } from "react-router";
import type { To } from "react-router";

import { Alert, AlertDescription, AlertTitle } from "@forthepeople/ui/components/ui/alert";

export interface ReconnectItem {
  key: string;
  title: string;
  description: string;
  to: To;
}

interface ReconnectBannerProps {
  items: ReconnectItem[];
  backLabel?: string;
}

export function ReconnectBanner({ items, backLabel }: ReconnectBannerProps) {
  if (items.length === 0) {
    return null;
  }

  return (
    <div className="flex flex-col gap-2">
      {items.map((item) => (
        <Link
          key={item.key}
          to={item.to}
          state={backLabel === undefined ? undefined : { backLabel }}
          className="block rounded-[20px] transition-opacity outline-none focus-visible:ring-4 focus-visible:ring-ring/35 active:opacity-75"
        >
          <Alert variant="destructive" className="has-[>svg]:grid-cols-[auto_1fr_auto]">
            <TriangleAlertIcon aria-hidden="true" />
            <AlertTitle>{item.title}</AlertTitle>
            <ChevronRightIcon
              aria-hidden="true"
              className="row-span-2 size-4 self-center text-muted-foreground"
            />
            <AlertDescription className="col-start-2">{item.description}</AlertDescription>
          </Alert>
        </Link>
      ))}
    </div>
  );
}
