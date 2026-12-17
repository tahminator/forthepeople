import {
  plainRowClassName,
  SwitchRow,
} from "@forthepeople/platform/components/settings/switch-row";
import { useAppConfig } from "@forthepeople/platform/lib/app-config";
import { ListRow, ListSection } from "@forthepeople/ui/components/list-section";
import { useTextSize } from "@forthepeople/ui/components/text-size-provider";
import { Slider } from "@forthepeople/ui/components/ui/slider";
import { textScales } from "@forthepeople/ui/lib/hooks/use-text-size";
import type { TextScale } from "@forthepeople/ui/lib/hooks/use-text-size";

function TextScaleRow({ scale }: { scale: TextScale }) {
  const { setPreference } = useTextSize();

  return (
    <ListRow className={plainRowClassName}>
      <span aria-hidden="true" className="type-footnote">
        A
      </span>
      <Slider
        min={0}
        max={textScales.length - 1}
        step={1}
        value={[textScales.indexOf(scale)]}
        thumbLabel="Text size"
        thumbValueText={`${Math.round(scale * 100)}%`}
        onValueChange={([index]) => {
          const next = textScales[index ?? -1];

          if (next !== undefined) {
            setPreference(next);
          }
        }}
      />
      <span aria-hidden="true" className="type-title2">
        A
      </span>
    </ListRow>
  );
}

export function TextSizeSection() {
  const { name } = useAppConfig();
  const { preference, setPreference } = useTextSize();

  return (
    <ListSection
      header="Text size"
      footer={`Use system size follows your device’s text size. Turn it off to make text in ${name} larger or smaller than that.`}
    >
      <SwitchRow
        title="Use system size"
        checked={preference === "system"}
        disabled={false}
        onCheckedChange={(checked) => {
          setPreference(checked ? "system" : 1);
        }}
      />
      {preference === "system" ? null : <TextScaleRow scale={preference} />}
      <ListRow className={`${plainRowClassName} py-3`}>
        <div className="flex min-w-0 flex-1 flex-col gap-0.5">
          <span className="type-headline">Lunch on Friday?</span>
          <span className="type-subheadline text-muted-foreground">
            Your messages, lists and menus will use this text size.
          </span>
        </div>
      </ListRow>
    </ListSection>
  );
}
