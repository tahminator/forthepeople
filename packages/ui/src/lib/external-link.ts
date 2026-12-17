const webProtocols = new Set(["http:", "https:"]);

interface LinkLike {
  readonly href: string;
}

interface ClosestTarget {
  closest: (selector: string) => LinkLike | null;
}

function hasClosest(target: unknown): target is ClosestTarget {
  return (
    typeof target === "object" &&
    target !== null &&
    "closest" in target &&
    typeof target.closest === "function"
  );
}

function parseURL(href: string): URL | null {
  try {
    return new URL(href, location.href);
  } catch {
    return null;
  }
}

export function opensInsideApp(): boolean {
  return navigator.standalone === true && globalThis.top === globalThis.self;
}

export function safariHref(href: string): string | null {
  const url = parseURL(href);

  if (url === null || !webProtocols.has(url.protocol) || url.origin === location.origin) {
    return null;
  }

  return `x-safari-${url.href}`;
}

export function openExternalInSafari(event: MouseEvent): void {
  if (event.defaultPrevented || event.button !== 0 || !opensInsideApp()) {
    return;
  }

  const link = hasClosest(event.target) ? event.target.closest("a[href]") : null;
  const target = link === null ? null : safariHref(link.href);

  if (target === null) {
    return;
  }

  event.preventDefault();
  location.assign(target);
}
