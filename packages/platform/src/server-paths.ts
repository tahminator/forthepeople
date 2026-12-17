const sharedServerPaths = [
  "/api/*",
  "/auth/*",
  "/oauth/*",
  "/.well-known/*",
  "/mcp",
  "/openapi*",
  "/swagger*",
  "/version",
  "/healthz",
  "/readyz",
  "/metrics",
];

function serverPathPattern(serverPath: string): RegExp {
  const prefix = serverPath.endsWith("*");
  const literal = (prefix ? serverPath.slice(0, -1) : serverPath).replaceAll(
    /[.*+?^${}()|[\]\\/]/gu,
    String.raw`\$&`,
  );

  return new RegExp(`^${literal}${prefix ? "" : String.raw`(?:\?|$)`}`, "u");
}

export function serverPathPatterns(appServerPaths: readonly string[]): RegExp[] {
  return [...sharedServerPaths, ...appServerPaths].map((serverPath) =>
    serverPathPattern(serverPath),
  );
}
