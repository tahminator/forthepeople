import { PlugIcon, ShieldIcon, UserRoundIcon } from "lucide-react";

import {
  ListLinkRow,
  ListRow,
  ListRowLabel,
  ListSection,
} from "@forthepeople/ui/components/list-section";
import { Badge } from "@forthepeople/ui/components/ui/badge";

import { AppRow } from "@/app/_components/app-row";
import { DeleteAccountCard } from "@/app/_components/delete-account-card";
import { SignOutRow } from "@/app/_components/sign-out-row";
import type { Me } from "@/lib/types/api";

export function AccountView({ me }: { me: Me }) {
  return (
    <>
      <ListSection header="Signed in">
        <ListRow>
          <span className="flex size-10 shrink-0 items-center justify-center rounded-full bg-chart-4/15 text-chart-4">
            <UserRoundIcon className="size-5" aria-hidden="true" />
          </span>
          <ListRowLabel
            title={me.name ?? me.email}
            subtitle={me.name === null ? undefined : me.email}
          />
          {me.isAdmin ? <Badge variant="secondary">Global admin</Badge> : null}
        </ListRow>
      </ListSection>

      <ListSection
        header="Your apps"
        footer="Signing in to one of them signs you in to the others on this device."
      >
        {me.apps.length === 0 ? (
          <ListRow>
            <ListRowLabel
              title="No apps yet"
              subtitle="Ask an admin to give you access to an app."
            />
          </ListRow>
        ) : (
          me.apps.map((app) => <AppRow key={app.app} app={app} />)
        )}
      </ListSection>

      {me.apps.length === 0 ? null : (
        <ListSection footer="AI apps such as Claude that can use your apps for you.">
          <ListLinkRow
            to="/apps"
            leading={
              <span className="flex size-10 items-center justify-center rounded-xl bg-chart-2/15 text-chart-2 [&_svg]:size-5">
                <PlugIcon />
              </span>
            }
            title="Connected apps"
            chevron
          />
        </ListSection>
      )}

      {me.manages.length === 0 ? null : (
        <ListSection>
          <ListLinkRow
            to="/admin"
            leading={
              <span className="flex size-10 items-center justify-center rounded-xl bg-chart-5/15 text-chart-5 [&_svg]:size-5">
                <ShieldIcon />
              </span>
            }
            title="People and access"
            value={me.isAdmin ? "All apps" : me.manages.join(", ")}
            chevron
          />
        </ListSection>
      )}

      <ListSection footer="Signs you out of every app on this device.">
        <SignOutRow />
      </ListSection>

      <DeleteAccountCard />
    </>
  );
}
