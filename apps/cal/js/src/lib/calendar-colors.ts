import type { CSSProperties } from "react";

import type { Calendar } from "@/lib/types/calendar";

declare module "react" {
  interface CSSProperties {
    "--event-color"?: string;
    "--event-on"?: string;
    "--hour-height"?: string;
  }
}

const hexColor = /^#(?<hex>[\da-f]{6})$/iu;
const darkText = "#202124";
const lightText = "#ffffff";

function channel(value: number): number {
  const ratio = value / 255;

  return ratio <= 0.03928 ? ratio / 12.92 : ((ratio + 0.055) / 1.055) ** 2.4;
}

export function readableTextOn(color: string): string {
  const hex = hexColor.exec(color.trim())?.groups?.["hex"];

  if (hex === undefined) {
    return lightText;
  }

  const value = Number.parseInt(hex, 16);
  const luminance =
    0.2126 * channel((value >> 16) & 255) +
    0.7152 * channel((value >> 8) & 255) +
    0.0722 * channel(value & 255);

  return luminance > 0.4 ? darkText : lightText;
}

export function eventColorStyle(color: string | undefined): CSSProperties {
  if (color === undefined || color === "") {
    return {};
  }

  return { "--event-color": color, "--event-on": readableTextOn(color) };
}

export function calendarColorMap(calendars: readonly Calendar[]): ReadonlyMap<string, string> {
  return new Map(calendars.map((calendar) => [calendar.id, calendar.color]));
}
