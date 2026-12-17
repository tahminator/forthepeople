import { CreditCardIcon } from "lucide-react";

import { ListLinkRow, ListSection } from "@forthepeople/ui/components/list-section";

import { accountEditCardPath } from "@/app/connections/_components/account-links";
import type { Account } from "@/lib/types/api";

function CardThumbnail({ url }: { url: string | null }) {
  if (url === null) {
    return (
      <span className="flex aspect-[1.586] w-10 shrink-0 items-center justify-center rounded-[3px] bg-muted text-muted-foreground">
        <CreditCardIcon className="size-4" aria-hidden="true" />
      </span>
    );
  }

  return (
    <img src={url} alt="" className="aspect-[1.586] w-10 shrink-0 rounded-[3px] object-cover" />
  );
}

export function AccountEditLogoSection({ account }: { account: Account }) {
  return (
    <ListSection header="Logo">
      <ListLinkRow
        to={accountEditCardPath(account.id)}
        leading={<CardThumbnail url={account.cardArtUrl} />}
        title="Change logo"
        chevron
      />
    </ListSection>
  );
}
