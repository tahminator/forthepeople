import { Outlet } from "react-router";

import { ThemePicker } from "@/app/_components/theme-provider";
import { AccountSections } from "@/app/settings/_components/account-sections";
import { MailboxSection } from "@/app/settings/_components/mailbox-section";
import { NotificationsSection } from "@/app/settings/_components/notifications-section";
import { SettingsFooter } from "@/app/settings/_components/settings-footer";
import { TextSizeSection } from "@/app/settings/_components/text-size-section";
import { DetailPanel } from "@/components/detail-panel";
import { ListRow, ListSection } from "@/components/list-section";
import { useBackLabel } from "@/lib/hooks/use-back-label";

export function SettingsPage() {
  const backLabel = useBackLabel("Inbox");

  return (
    <DetailPanel title="Settings" backLabel={backLabel} backTo="/">
      <MailboxSection />
      <NotificationsSection />
      <ListSection header="Appearance">
        <ListRow className="py-2">
          <ThemePicker />
        </ListRow>
      </ListSection>
      <TextSizeSection />
      <AccountSections />
      <SettingsFooter />
      <Outlet />
    </DetailPanel>
  );
}
