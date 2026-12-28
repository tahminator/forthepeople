const serverPathPrefixes = [
  "/api/",
  "/auth/",
  "/sso/",
  "/oauth/",
  "/.well-known/",
  "/openapi",
  "/swagger",
  "/version",
];

export const serverPaths = serverPathPrefixes.map(
  (prefix) => new RegExp(`^${prefix.replaceAll("/", String.raw`\/`)}`, "u"),
);
