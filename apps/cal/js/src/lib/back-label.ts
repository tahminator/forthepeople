const tabTitles: Partial<Record<string, string>> = {
  "": "Week",
  schedule: "Schedule",
  day: "Day",
  "three-day": "3 Day",
  month: "Month",
};

export function tabTitle(pathname: string): string {
  return tabTitles[pathname.split("/")[1] ?? ""] ?? "Back";
}
