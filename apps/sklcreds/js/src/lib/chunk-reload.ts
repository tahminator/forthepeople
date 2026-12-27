const reloadKey = "sklcreds:chunk-reload";
const chunkErrors = [
  "Failed to fetch dynamically imported module",
  "Importing a module script failed",
  "error loading dynamically imported module",
];

export function isChunkLoadError(error: unknown): boolean {
  return error instanceof Error && chunkErrors.some((text) => error.message.includes(text));
}

export function reloadOnceForChunk(): boolean {
  try {
    if (globalThis.sessionStorage.getItem(reloadKey) !== null) {
      return false;
    }

    globalThis.sessionStorage.setItem(reloadKey, "1");
  } catch {
    return false;
  }

  globalThis.location.reload();

  return true;
}
