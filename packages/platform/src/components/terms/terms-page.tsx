import { useAppConfig } from "@forthepeople/platform/lib/app-config";
import { DetailPanel } from "@forthepeople/ui/components/detail-panel";
import { Card, CardContent } from "@forthepeople/ui/components/ui/card";

interface TermsPanelProps {
  backLabel: string;
  backTo: string;
}

function TermsPanel({ backLabel, backTo }: TermsPanelProps) {
  const { terms } = useAppConfig();

  return (
    <DetailPanel title="Terms" backLabel={backLabel} backTo={backTo}>
      <Card>
        <CardContent>{terms}</CardContent>
      </Card>
    </DetailPanel>
  );
}

export function SettingsTermsPage() {
  return <TermsPanel backLabel="Settings" backTo="/settings" />;
}

export function AccountTermsPage() {
  return <TermsPanel backLabel="Account" backTo="/settings/account" />;
}
