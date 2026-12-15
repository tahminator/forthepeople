import { Outlet } from "react-router";

import { ThemePicker } from "@/app/_components/theme-provider";
import { AccountSections } from "@/app/settings/_components/account-sections";
import { MailboxSection } from "@/app/settings/_components/mailbox-section";
import { SettingsFooter } from "@/app/settings/_components/settings-footer";
import { DetailPanel } from "@/components/detail-panel";
import { ListRow, ListSection } from "@/components/list-section";
import { useBackLabel } from "@/lib/hooks/use-back-label";

export function SettingsPage() {
  const backLabel = useBackLabel("Inbox");

  return (
    <DetailPanel title="Settings" backLabel={backLabel} backTo="/">
      <MailboxSection />
      <ListSection header="Appearance">
        <ListRow className="py-2">
          <ThemePicker />
        </ListRow>
      </ListSection>
      <AccountSections />
      <SettingsFooter />
      <Outlet />
    </DetailPanel>
  );
}
