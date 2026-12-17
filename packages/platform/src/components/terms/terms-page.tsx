import { useAppConfig } from "@forthepeople/platform/lib/app-config";
import { PageHeader } from "@forthepeople/ui/components/page-header";
import { Card, CardContent } from "@forthepeople/ui/components/ui/card";

export function TermsPage() {
  const { terms } = useAppConfig();

  return (
    <>
      <PageHeader title="Terms" />
      <Card>
        <CardContent>{terms}</CardContent>
      </Card>
    </>
  );
}
