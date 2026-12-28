import { ListLinkRow } from "@forthepeople/ui/components/list-section";

import type { AppAccess } from "@/lib/types/api";

export function AppRow({ app }: { app: AppAccess }) {
  return (
    <ListLinkRow
      to={app.url}
      reloadDocument
      leading={
        <img
          src={`${app.url}/logo.svg`}
          alt=""
          width={40}
          height={40}
          className="size-10 rounded-[22%] bg-muted"
        />
      }
      title={app.app}
      subtitle={new URL(app.url).host}
      value={app.isAdmin ? "Admin" : undefined}
      chevron
    />
  );
}
