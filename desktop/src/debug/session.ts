import { signal } from "nsh";
import type { MouseEvent, Point } from "nsh";
import { debugMode } from "./mode";
import { exporting } from "./export";

export interface Region {
  x: number;
  y: number;
  w: number;
  h: number;
}

export const DRAG_MIN = 6;

export const dragStart = signal<Point | null>(null);
export const dragPoint = signal<Point | null>(null);
export const pickedRegion = signal<Region | null>(null);
export const draft = signal("");

let lastHoverPoint: Point | null = null;

export function startDrag(p: Point) {
  dragStart.set(p);
  dragPoint.set(p);
}

export function updateDrag(p: Point) {
  if (dragStart() !== null) dragPoint.set(p);
}

export function endDrag(p: Point) {
  const s = dragStart();
  dragStart.set(null);
  dragPoint.set(null);
  if (!s) return;
  const x = Math.round(Math.min(s.x, p.x));
  const y = Math.round(Math.min(s.y, p.y));
  const w = Math.round(Math.abs(p.x - s.x));
  const h = Math.round(Math.abs(p.y - s.y));
  if (Math.hypot(w, h) < DRAG_MIN) return;
  draft.set("");
  pickedRegion.set({ x, y, w, h });
}

export function cancelDrag() {
  dragStart.set(null);
  dragPoint.set(null);
}

export function rootMouseMove(e: MouseEvent) {
  if (!debugMode() || exporting()) return;
  if (dragStart() !== null) {
    const last = dragPoint() ?? dragStart();
    if (e.pressedButton === "left") updateDrag(e.pagePosition);
    else if (last) endDrag(last);
    return;
  }
  if (e.pressedButton === "left") {
    startDrag(lastHoverPoint ?? e.pagePosition);
    updateDrag(e.pagePosition);
  } else {
    lastHoverPoint = e.pagePosition;
  }
}

export function rootMouseUp(e: MouseEvent) {
  if (!debugMode() || exporting()) return;
  if (dragStart() !== null && e.button === "left") endDrag(e.pagePosition);
}

export function rootMouseLeave() {
  if (!debugMode() || exporting()) return;
  cancelDrag();
}
