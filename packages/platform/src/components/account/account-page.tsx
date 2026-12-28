import { FileTextIcon, UserRoundIcon } from "lucide-react";
import { Outlet } from "react-router";

import { DeleteAccountCard } from "@forthepeople/platform/components/account/delete-account-card";
import { SignOutRow } from "@forthepeople/platform/components/account/sign-out-row";
import { SettingsLinkRow } from "@forthepeople/platform/components/settings/settings-link-row";
import { useMe } from "@forthepeople/platform/lib/queries/me";
import { ListRow, ListRowLabel, ListSection } from "@forthepeople/ui/components/list-section";
import { PanelPage } from "@forthepeople/ui/components/page";
import { DetailListSkeleton } from "@forthepeople/ui/components/skeletons";
import { Badge } from "@forthepeople/ui/components/ui/badge";

function ProfileSection({
  name,
  email,
  isAdmin,
}: {
  name: string | null;
  email: string;
  isAdmin: boolean;
}) {
  return (
    <ListSection header="Signed in">
      <ListRow>
        <span className="flex size-10 shrink-0 items-center justify-center rounded-full bg-chart-4/15 text-chart-4">
          <UserRoundIcon className="size-5" aria-hidden="true" />
        </span>
        <ListRowLabel title={name ?? email} subtitle={name === null ? undefined : email} />
        {isAdmin ? <Badge variant="secondary">Admin</Badge> : null}
      </ListRow>
    </ListSection>
  );
}

export function AccountPage() {
  const me = useMe();

  return (
    <PanelPage
      title="Account"
      backLabel="Settings"
      backTo="/settings"
      query={me}
      skeleton={<DetailListSkeleton />}
      errorTitle="Couldn’t load your account"
    >
      {(user) => (
        <>
          <ProfileSection name={user.name} email={user.email} isAdmin={user.isAdmin} />
          <ListSection>
            <SettingsLinkRow
              to="/settings/account/terms"
              icon={<FileTextIcon />}
              iconClassName="bg-muted text-muted-foreground"
              title="Terms"
            />
          </ListSection>
          <ListSection>
            <SignOutRow />
          </ListSection>
          <DeleteAccountCard />
          <Outlet />
        </>
      )}
    </PanelPage>
  );
}
