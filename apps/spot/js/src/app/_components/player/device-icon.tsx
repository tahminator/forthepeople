import {
  LaptopIcon,
  MonitorIcon,
  MonitorSpeakerIcon,
  SmartphoneIcon,
  SmartphoneNfcIcon,
  SpeakerIcon,
  TabletIcon,
  TvIcon,
} from "lucide-react";

import { thisDeviceIsHandheld } from "@/lib/player/this-device";

const typeIcons: Partial<Record<string, typeof LaptopIcon>> = {
  computer: MonitorIcon,
  smartphone: SmartphoneIcon,
  speaker: SpeakerIcon,
  tablet: TabletIcon,
  tv: TvIcon,
};

const nameIcons: [RegExp, typeof LaptopIcon][] = [
  [/^spot on (?:Android|iPhone)$/u, SmartphoneIcon],
  [/^spot on iPad$/u, TabletIcon],
];

const thisDeviceIcon = thisDeviceIsHandheld ? SmartphoneNfcIcon : LaptopIcon;

interface DeviceIconProps {
  device: { name: string; type: string } | null;
  local: boolean;
  className?: string;
}

export function DeviceIcon({ device, local, className }: DeviceIconProps) {
  const named = nameIcons.find(([pattern]) => pattern.test(device?.name ?? ""))?.[1];
  const other = named ?? typeIcons[device?.type.toLowerCase() ?? ""] ?? MonitorSpeakerIcon;
  const Icon = local ? thisDeviceIcon : other;

  return <Icon className={className} aria-hidden="true" />;
}
