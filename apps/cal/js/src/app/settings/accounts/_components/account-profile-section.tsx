import { CheckIcon, StarIcon } from "lucide-react";
import { useState } from "react";
import { toast } from "sonner";

import { ListRow, ListRowLabel, ListSection } from "@forthepeople/ui/components/list-section";
import { Button } from "@forthepeople/ui/components/ui/button";
import { Input } from "@forthepeople/ui/components/ui/input";
import { errorMessage } from "@forthepeople/ui/lib/errors";

import { accountColorClass } from "@/lib/account-colors";
import { useUpdateAccount } from "@/lib/queries/accounts";
import type { Account, AccountColor } from "@/lib/types/api";

const colors: AccountColor[] = ["blue", "gray", "indigo", "teal", "pink"];

export function AccountProfileSection({ account }: { account: Account }) {
  const update = useUpdateAccount();
  const [name, setName] = useState(account.displayName ?? "");

  return (
    <ListSection header="Account">
      <ListRow className="justify-between gap-3 py-2.5">
        <Input
          aria-label="Account nickname"
          placeholder={account.email}
          value={name}
          onChange={(event) => {
            setName(event.target.value);
          }}
          className="h-9 flex-1"
        />
        <Button
          size="sm"
          variant="secondary"
          disabled={update.isPending}
          onClick={() => {
            update.mutate(
              { params: { path: { accountId: account.id } }, body: { displayName: name.trim() } },
              {
                onSuccess: () => {
                  toast.success("Account updated");
                },
                onError: (error) => {
                  toast.error("Couldn’t save name", { description: errorMessage(error) });
                },
              },
            );
          }}
        >
          Save
        </Button>
      </ListRow>

      <ListRow className="justify-between py-3">
        <span className="type-body">Color</span>
        <div className="flex items-center gap-2">
          {colors.map((color) => (
            <button
              key={color}
              type="button"
              aria-label={`Color ${color}`}
              onClick={() => {
                update.mutate({ params: { path: { accountId: account.id } }, body: { color } });
              }}
              className={`flex size-7 items-center justify-center rounded-full ${accountColorClass[color]} ${account.color === color ? "ring-2 ring-foreground ring-offset-2" : ""}`}
            >
              {account.color === color ? <CheckIcon className="size-3.5 text-white" /> : null}
            </button>
          ))}
        </div>
      </ListRow>

      <ListRow className="justify-between py-2.5">
        <ListRowLabel title="Default account" subtitle="Used first when creating new events" />
        <Button
          size="sm"
          variant={account.isDefault ? "secondary" : "outline"}
          disabled={account.isDefault || update.isPending}
          onClick={() => {
            update.mutate({
              params: { path: { accountId: account.id } },
              body: { isDefault: true },
            });
          }}
        >
          <StarIcon className="size-3.5" />
          {account.isDefault ? "Default" : "Make default"}
        </Button>
      </ListRow>
    </ListSection>
  );
}
