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

export const thisDeviceName = deviceNames.find(([matches]) => matches)?.[1] ?? "spot";
export const thisDeviceIsHandheld = isIPhone || isIPad || /Android/u.test(agent);
export const thisDeviceHasVolume = !isIPhone && !isIPad;
