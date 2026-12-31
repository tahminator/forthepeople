import { positionInSeconds } from "@/lib/player/position-state";

const sdkOrigin = "https://sdk.scdn.co";
const send = globalThis.window.postMessage.bind(globalThis.window);

function sendToThisFrame(message: unknown, target?: WindowPostMessageOptions | string): void {
  const elsewhere = typeof target === "string" && !target.startsWith(sdkOrigin);

  send(message, elsewhere ? target : globalThis.location.origin);
}

globalThis.window.postMessage = sendToThisFrame;

if ("MediaSession" in globalThis) {
  const { prototype } = MediaSession;
  const report = Reflect.get(prototype, "setPositionState");

  prototype.setPositionState = function setPositionState(state) {
    Reflect.apply(report, this, [positionInSeconds(state)]);
  };
}
