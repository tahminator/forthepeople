import { useSettingsItems } from "@forthepeople/platform/components/settings/settings-items";
import { SettingsLayout } from "@forthepeople/platform/components/settings/settings-layout";

export function SettingsPage() {
  const settings = useSettingsItems();

  return (
    <SettingsLayout
      homeLabel="School login"
      suggestion="Try theme, apps, or account."
      groups={[
        settings.preferences([settings.appearance]),
        settings.workspace([settings.mcp, settings.admin]),
        settings.account,
      ]}
    />
  );
}
