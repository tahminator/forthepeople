const serverPaths = [
  /^\/oauth\//u,
  /^\/\.well-known\//u,
  /^\/mcp$/u,
  /^\/auth\//u,
  /^\/accounts\//u,
  /^\/embed\//u,
  /^\/api\//u,
];

export function isServerPath(pathname: string): boolean {
  return serverPaths.some((path) => path.test(pathname));
}

async function updatedWorker(): Promise<ServiceWorker | null> {
  if (!("serviceWorker" in navigator)) {
    return null;
  }

  const registration = await navigator.serviceWorker.getRegistration();

  await registration?.update();

  return registration?.waiting ?? registration?.installing ?? null;
}

export async function reachServer(url: URL): Promise<void> {
  const key = `cal-server-retry:${url.pathname}`;
  const target = `${url.pathname}${url.search}`;

  if (sessionStorage.getItem(key) !== null) {
    sessionStorage.removeItem(key);

    return;
  }

  sessionStorage.setItem(key, "1");

  const worker = await updatedWorker().catch(() => null);

  if (worker === null) {
    globalThis.location.replace(target);

    return;
  }

  navigator.serviceWorker.addEventListener(
    "controllerchange",
    () => {
      globalThis.location.replace(target);
    },
    { once: true },
  );
  worker.postMessage({ type: "SKIP_WAITING" }, []);
}
