export function tabTitle(titles: Partial<Record<string, string>>, pathname: string): string {
  return titles[pathname.split("/")[1] ?? ""] ?? "Back";
}
