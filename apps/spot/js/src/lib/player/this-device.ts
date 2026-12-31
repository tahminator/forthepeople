import { z } from "zod";

import { isDesktopApp } from "@/lib/desktop";
import { desktopRequest } from "@/lib/queries/desktop-request";

const deviceSchema = z.object({ hostname: z.string().min(1) });

const agent = navigator.userAgent;
const isIPad = /iPad/u.test(agent) || (/Macintosh/u.test(agent) && navigator.maxTouchPoints > 1);
const isIPhone = /iPhone/u.test(agent);

const deviceNames: [boolean, string][] = [
  [isIPhone, "spot on iPhone"],
  [isIPad, "spot on iPad"],
  [/Android/u.test(agent), "spot on Android"],
  [/Macintosh/u.test(agent), "spot on Mac"],
  [/Windows/u.test(agent), "spot on Windows"],
];

const genericName = deviceNames.find(([matches]) => matches)?.[1] ?? "spot";

export async function thisDeviceName(): Promise<string> {
  if (!isDesktopApp) {
    return genericName;
  }

  try {
    const response = await desktopRequest("GET", "/api/desktop/device");

    return `spot on ${deviceSchema.parse(await response.json()).hostname}`;
  } catch {
    return genericName;
  }
}

export const thisDeviceIsHandheld = isIPhone || isIPad || /Android/u.test(agent);
export const thisDeviceHasVolume = !isIPhone && !isIPad;
