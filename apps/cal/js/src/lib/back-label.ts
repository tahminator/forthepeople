const tabTitles: Partial<Record<string, string>> = {
  "": "Schedule",
  day: "Day",
  "three-day": "3 Day",
  week: "Week",
  month: "Month",
};

export function tabTitle(pathname: string): string {
  return tabTitles[pathname.split("/")[1] ?? ""] ?? "Back";
}
