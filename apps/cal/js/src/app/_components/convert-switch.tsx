import { EventTypeSwitch } from "@/app/_components/calendar/event-type-switch";

const convertTypes = ["default", "task"] as const;

export function ConvertSwitch({
  value,
  onConvert,
}: {
  value: (typeof convertTypes)[number];
  onConvert: () => void;
}) {
  return (
    <EventTypeSwitch
      value={value}
      types={convertTypes}
      onChange={(type) => {
        if (type !== value) {
          onConvert();
        }
      }}
    />
  );
}
