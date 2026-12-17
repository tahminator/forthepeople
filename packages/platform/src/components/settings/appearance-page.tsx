import { TextSizeSection } from "@forthepeople/platform/components/settings/text-size-section";
import { DetailPanel } from "@forthepeople/ui/components/detail-panel";
import { ListRow, ListSection } from "@forthepeople/ui/components/list-section";
import { ThemePicker } from "@forthepeople/ui/components/theme-provider";

export function AppearancePage() {
  return (
    <DetailPanel title="Appearance & Text" backLabel="Settings" backTo="/settings">
      <ListSection header="Theme">
        <ListRow className="py-2">
          <ThemePicker />
        </ListRow>
      </ListSection>
      <TextSizeSection />
    </DetailPanel>
  );
}
