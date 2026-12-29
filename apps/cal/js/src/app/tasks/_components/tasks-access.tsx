import { ListTodoIcon } from "lucide-react";

import { ListButtonRow, ListSection } from "@forthepeople/ui/components/list-section";

import type { Account } from "@/lib/types/api";

function allowTasks(account: Account) {
  globalThis.location.assign(
    `/accounts/google/start?account=${account.id}&email=${encodeURIComponent(account.email)}`,
  );
}

export function TasksAccess({ accounts }: { accounts: Account[] }) {
  return accounts.length === 0 ? null : (
    <ListSection
      header="Connect Google Tasks"
      footer="Google asks you to sign in again and allow tasks. Your calendars stay connected."
    >
      {accounts.map((account) => (
        <ListButtonRow
          key={account.id}
          leading={<ListTodoIcon aria-hidden="true" className="size-5.5 text-primary" />}
          title={`Allow tasks for ${account.displayName ?? account.email}`}
          subtitle={account.displayName === null ? undefined : account.email}
          chevron
          onClick={() => {
            allowTasks(account);
          }}
        />
      ))}
    </ListSection>
  );
}
