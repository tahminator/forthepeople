const tabTitles: Partial<Record<string, string>> = {
  "": "Inbox",
};

export function tabTitle(pathname: string): string {
  return tabTitles[pathname.split("/")[1] ?? ""] ?? "Back";
}
