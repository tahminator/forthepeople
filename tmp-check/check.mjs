import { chromium } from "playwright-core";
import fs from "node:fs";
let browser;
for (let i = 0; i < 40 && !browser; i++) {
  browser = await chromium.connectOverCDP("http://127.0.0.1:9222").catch(() => null);
  if (!browser) await new Promise((r) => setTimeout(r, 1000));
}
if (!browser) throw new Error("no webview on 9222");
const page = browser.contexts()[0].pages()[0];
page.on("console", (m) => console.log("console:", m.type(), m.text().slice(0, 300)));
await page.waitForTimeout(4000);
await page.screenshot({ path: "out/app.png" });
const step = async (name, fn) => {
  try { console.log(name, JSON.stringify(await fn())); } catch (e) { console.log(name, "FAILED", String(e).slice(0, 500)); }
};
await step("page", () => page.evaluate(async () => ({ url: location.href, ua: navigator.userAgent, secure: isSecureContext, version: await (await fetch("/version")).json(), signIn: await (await fetch("/api/desktop/sign-in")).json(), playerHtml: (await fetch("/spotify-player.html")).status, text: document.body.innerText.slice(0, 200) })));
await step("eme", () => page.evaluate(async () => {
  const a = await navigator.requestMediaKeySystemAccess("com.widevine.alpha", [{ initDataTypes: ["cenc"], audioCapabilities: [{ contentType: 'audio/mp4; codecs="mp4a.40.2"', robustness: "SW_SECURE_CRYPTO" }] }]);
  await a.createMediaKeys();
  return "widevine ok";
}));
await step("spotify sdk", () => page.evaluate(() => new Promise((resolve, reject) => {
  setTimeout(() => resolve("timeout"), 30000);
  globalThis.onSpotifyWebPlaybackSDKReady = () => {
    const player = new Spotify.Player({ name: "check", getOAuthToken: (cb) => cb("not-a-token") });
    for (const e of ["initialization_error", "authentication_error", "account_error", "ready"]) player.addListener(e, (d) => resolve({ event: e, ...d }));
    player.connect();
  };
  const s = document.createElement("script");
  s.src = "https://sdk.scdn.co/spotify-player.js";
  s.onerror = () => reject(new Error("sdk blocked"));
  document.head.append(s);
})));
console.log("frames", page.frames().map((f) => f.url()));
await step("widevine playback", async () => {
  await page.addScriptTag({ url: "https://cdn.jsdelivr.net/npm/shaka-player@4.15.8/dist/shaka-player.compiled.js" });
  return page.evaluate(async () => {
    const v = document.createElement("video");
    document.body.append(v);
    const p = new shaka.Player();
    await p.attach(v);
    p.configure({ drm: { servers: { "com.widevine.alpha": "https://cwip-shaka-proxy.appspot.com/no_auth" } } });
    await p.load("https://storage.googleapis.com/shaka-demo-assets/angel-one-widevine/dash.mpd");
    await v.play();
    await new Promise((r) => setTimeout(r, 8000));
    return { time: v.currentTime, keySystem: p.keySystem(), encrypted: !!v.mediaKeys, paused: v.paused };
  });
});
process.exit(0);
