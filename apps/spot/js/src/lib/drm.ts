const audio = 'audio/mp4; codecs="mp4a.40.2"';

const keySystems = [
  { name: "FairPlay", id: "com.apple.fps", initDataType: "sinf" },
  { name: "Widevine", id: "com.widevine.alpha", initDataType: "cenc" },
];

async function supports(id: string, initDataType: string): Promise<boolean> {
  try {
    await navigator.requestMediaKeySystemAccess(id, [
      { initDataTypes: [initDataType], audioCapabilities: [{ contentType: audio }] },
    ]);

    return true;
  } catch {
    return false;
  }
}

export async function detectDrm(): Promise<string | null> {
  const supported = await Promise.all(
    keySystems.map(({ id, initDataType }) => supports(id, initDataType)),
  );

  return keySystems.find((_system, index) => supported[index] === true)?.name ?? null;
}
