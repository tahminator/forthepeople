const lockDistance = 8;
const edgeWidth = 32;
const restMs = 100;

export interface PanEnd {
  delta: number;
  velocity: number;
}

export interface PanOptions {
  axis: "x" | "y";
  canStart?: (target: Element) => boolean;
  canLock?: (delta: number) => boolean;
  onStart?: () => void;
  onMove: (delta: number) => void;
  onEnd: (end: PanEnd) => void;
}

interface Pan {
  startX: number;
  startY: number;
  active: boolean;
  delta: number;
  last: number;
  lastTime: number;
  velocity: number;
}

function beginPan(event: TouchEvent, { axis, canStart }: PanOptions): Pan | null {
  const touch = event.touches.item(0);

  if (touch === null || event.touches.length !== 1 || !(event.target instanceof Element)) {
    return null;
  }

  if ((axis === "x" && touch.clientX <= edgeWidth) || canStart?.(event.target) === false) {
    return null;
  }

  return {
    startX: touch.clientX,
    startY: touch.clientY,
    active: false,
    delta: 0,
    last: axis === "x" ? touch.clientX : touch.clientY,
    lastTime: event.timeStamp,
    velocity: 0,
  };
}

function lock(
  pan: Pan,
  touch: Touch,
  { axis, canLock }: PanOptions,
): "locked" | "lost" | "waiting" {
  const dx = touch.clientX - pan.startX;
  const dy = touch.clientY - pan.startY;
  const [along, across] = axis === "x" ? [dx, dy] : [dy, dx];

  if (Math.abs(along) < lockDistance && Math.abs(across) < lockDistance) {
    return "waiting";
  }

  return Math.abs(along) > Math.abs(across) && canLock?.(along) !== false ? "locked" : "lost";
}

function track(pan: Pan, position: number, time: number) {
  const elapsed = time - pan.lastTime;

  if (elapsed > 0) {
    pan.velocity = pan.velocity * 0.3 + ((position - pan.last) / elapsed) * 0.7;
    pan.last = position;
    pan.lastTime = time;
  }
}

class PanTracker {
  private pan: Pan | null = null;
  private readonly options: PanOptions;

  constructor(options: PanOptions) {
    this.options = options;
  }

  readonly start = (event: TouchEvent): void => {
    this.cancel();
    this.pan = beginPan(event, this.options);
  };

  readonly move = (event: TouchEvent): void => {
    const touch = event.touches.item(0);
    const { pan } = this;

    if (pan === null || touch === null || !this.isLocked(pan, touch)) {
      return;
    }

    if (event.cancelable) {
      event.preventDefault();
    }

    const { axis, onMove } = this.options;
    const position = axis === "x" ? touch.clientX : touch.clientY;
    const moved = position - (axis === "x" ? pan.startX : pan.startY);

    track(pan, position, event.timeStamp);
    pan.delta = moved - Math.sign(moved) * lockDistance;
    onMove(pan.delta);
  };

  readonly end = (event: TouchEvent): void => {
    if (this.pan !== null) {
      const { delta, lastTime, velocity } = this.pan;

      this.finish({ delta, velocity: event.timeStamp - lastTime > restMs ? 0 : velocity });
    }
  };

  readonly cancel = (): void => {
    this.finish({ delta: 0, velocity: 0 });
  };

  private isLocked(pan: Pan, touch: Touch): boolean {
    if (pan.active) {
      return true;
    }

    const result = lock(pan, touch, this.options);

    if (result === "lost") {
      this.pan = null;
    }

    if (result !== "locked") {
      return false;
    }

    pan.active = true;
    this.options.onStart?.();

    return true;
  }

  private finish(end: PanEnd): void {
    const active = this.pan?.active === true;

    this.pan = null;

    if (active) {
      this.options.onEnd(end);
    }
  }
}

export function attachPan(element: HTMLElement, options: PanOptions): () => void {
  const { start, move, end, cancel } = new PanTracker(options);

  element.addEventListener("touchstart", start, { passive: true });
  element.addEventListener("touchmove", move, { passive: false });
  element.addEventListener("touchend", end);
  element.addEventListener("touchcancel", cancel);

  return () => {
    element.removeEventListener("touchstart", start);
    element.removeEventListener("touchmove", move);
    element.removeEventListener("touchend", end);
    element.removeEventListener("touchcancel", cancel);
  };
}
