import { toast } from "sonner";

import { SwitchRow } from "@forthepeople/platform/components/settings/switch-row";
import { ListRow, ListSection } from "@forthepeople/ui/components/list-section";
import { SelectField } from "@forthepeople/ui/components/select-field";
import { SelectItem } from "@forthepeople/ui/components/ui/select";
import { errorMessage } from "@forthepeople/ui/lib/errors";

import { useAccounts } from "@/lib/queries/accounts";
import {
  useNotificationSettings,
  useSetAccountNotification,
  useUpdateNotificationSettings,
} from "@/lib/queries/notifications";

const reminderValues = [
  { value: "-1", label: "Off" },
  { value: "0", label: "At start time" },
  { value: "5", label: "5 minutes before" },
  { value: "10", label: "10 minutes before" },
  { value: "15", label: "15 minutes before" },
  { value: "30", label: "30 minutes before" },
  { value: "60", label: "1 hour before" },
] as const;

type ReminderInt = -1 | 0 | 5 | 10 | 15 | 30 | 60;

function parseReminder(value: string): ReminderInt {
  const num = Number(value);

  if (num === 0 || num === 5 || num === 10 || num === 15 || num === 30 || num === 60) {
    return num;
  }

  return -1;
}

export function RemindersRow() {
  const settings = useNotificationSettings();
  const update = useUpdateNotificationSettings();

  if (settings.data === undefined) {
    return null;
  }

  const current =
    settings.data.reminderMinutes === null ? "-1" : String(settings.data.reminderMinutes);

  return (
    <ListRow className="py-3">
      <div className="w-full">
        <SelectField
          label="Event reminders"
          name="reminderMinutes"
          defaultValue={current}
          onValueChange={(next) => {
            update.mutate(
              { body: { reminderMinutes: parseReminder(next) } },
              {
                onError: (error) => {
                  toast.error("Couldn’t update reminders", { description: errorMessage(error) });
                },
              },
            );
          }}
        >
          {reminderValues.map((option) => (
            <SelectItem key={option.value} value={option.value}>
              {option.label}
            </SelectItem>
          ))}
        </SelectField>
      </div>
    </ListRow>
  );
}

export function AccountNotificationSwitches() {
  const accounts = useAccounts();
  const settings = useNotificationSettings();
  const setAccountNotify = useSetAccountNotification();
  const list = accounts.data?.items ?? [];

  if (list.length === 0 || settings.data === undefined) {
    return null;
  }

  return (
    <ListSection
      header="Accounts"
      footer="Turn off an account to mute new invitations and event reminders from it."
    >
      {list.map((account) => {
        const setting = settings.data.accounts.find((item) => item.accountId === account.id);
        const notify = setting?.notify ?? account.notify;

        return (
          <SwitchRow
            key={account.id}
            title={account.displayName ?? account.email}
            checked={notify}
            disabled={setAccountNotify.isPending}
            onCheckedChange={(checked) => {
              setAccountNotify.mutate(
                { params: { path: { accountId: account.id } }, body: { notify: checked } },
                {
                  onError: (error) => {
                    toast.error("Couldn’t update account alerts", {
                      description: errorMessage(error),
                    });
                  },
                },
              );
            }}
          />
        );
      })}
    </ListSection>
  );
}
