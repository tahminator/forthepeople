import { opensInsideApp, safariHref } from "@forthepeople/ui/lib/external-link";

export function routeFrameLinks(frame: HTMLIFrameElement | null): void {
  const document = frame?.contentDocument;

  if (!opensInsideApp() || document === null || document === undefined) {
    return;
  }

  for (const link of document.querySelectorAll<HTMLAnchorElement>("a[href]")) {
    const target = safariHref(link.href);

    if (target !== null) {
      link.href = target;
      link.target = "_top";
    }
  }
}
