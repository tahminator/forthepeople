import { ThemePicker } from "@/app/_components/theme-provider";
import { TextSizeSection } from "@/app/settings/_components/text-size-section";
import { DetailPanel } from "@/components/detail-panel";
import { ListRow, ListSection } from "@/components/list-section";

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
