import { createContext } from "react";

export interface SwipeTouchPoint {
  clientX: number;
  clientY: number;
}

export interface SwipeTouch {
  touches: { readonly length: number; item: (index: number) => SwipeTouchPoint | null };
  target: EventTarget | null;
}

export interface SwipeTouchHandlers {
  onTouchStart: (event: SwipeTouch) => void;
  onTouchMove: (event: SwipeTouch) => void;
  onTouchEnd: () => void;
}

export const SwipeTouchContext = createContext<SwipeTouchHandlers | null>(null);
