import { keymap, signal, Storage } from "nsh";
import { displays, GlobalShortcut, isAvailable, Window, type WindowRef } from "nsh/desktop";
import type { CompSummary } from "./data/types";
import type { FavoriteComp } from "./favorites";
import { OverlayContent } from "./components/overlay/OverlayContent";

export type OverlaySource = "rank" | "favorites";
export type OverlayStyle = "strip" | "panel";

interface OverlayOrigin {
  x: number;
  y: number;
}

export interface OverlayComp {
  compId: string;
  gameVersion: string;
  name: string;
}

export interface OverlayHotkeys {
  toggle: boolean | null;
  next: boolean | null;
}

export const OVERLAY_WINDOW_ID = "overlay";
export const TOGGLE_SHORTCUT = "mod+shift+o";
export const NEXT_SHORTCUT = "mod+shift+i";
export const OVERLAY_SIZE = { width: 520, height: 244 };

const RANK_LIMIT = 6;
const MARGIN_RIGHT = 24;
const MARGIN_TOP = 80;
const STYLE_KEY = "golden-cc.overlay-style";
const ORIGIN_KEY = "golden-cc.overlay-origin";

export const overlayOn = signal(false);
export const overlayVisible = signal(false);
export const overlaySource = signal<OverlaySource>("rank");
export const overlayStyle = signal<OverlayStyle>("strip");
export const overlayIndex = signal(0);
export const overlayCount = signal(0);
export const overlayContentHeight = signal(0);
export const overlayWindowOk = signal(true);
export const overlayHotkeys = signal<OverlayHotkeys>({ toggle: null, next: null });

let overlayWindow: WindowRef | null = null;
let appliedHeight = 0;
let styleChosen = false;
let savedOrigin: OverlayOrigin | null = null;

export function setOverlayStyle(style: OverlayStyle): void {
  styleChosen = true;
  overlayStyle.set(style);
  void Storage.setItem(STYLE_KEY, style).catch(() => {});
}

async function readStyle(): Promise<string | null> {
  try {
    return await Storage.getItem(STYLE_KEY);
  } catch {
    return null;
  }
}

async function readOrigin(): Promise<OverlayOrigin | null> {
  try {
    return parseOrigin(await Storage.getItem(ORIGIN_KEY));
  } catch {
    return null;
  }
}

export function initOverlayStyle(): void {
  void (async () => {
    const stored = await readStyle();
    if (styleChosen) return;
    if (stored === "panel" || stored === "strip") overlayStyle.set(stored);
  })();
}

function parseOrigin(raw: string | null): OverlayOrigin | null {
  if (!raw) return null;
  try {
    const value = JSON.parse(raw);
    const x = Number(value?.x);
    const y = Number(value?.y);
    if (!Number.isFinite(x) || !Number.isFinite(y)) return null;
    return { x, y };
  } catch {
    return null;
  }
}

function clampOrigin(origin: OverlayOrigin, size: { width: number; height: number }): OverlayOrigin {
  const list = displays();
  const primary = list.find((item) => item.primary) ?? list[0];
  if (!primary) return origin;
  const bounds = primary.visibleBounds;
  const maxX = bounds.origin.x + Math.max(0, bounds.size.width - size.width);
  const maxY = bounds.origin.y + Math.max(0, bounds.size.height - size.height);
  return {
    x: Math.min(Math.max(origin.x, bounds.origin.x), maxX),
    y: Math.min(Math.max(origin.y, bounds.origin.y), maxY),
  };
}

function rememberOrigin(origin: OverlayOrigin): void {
  const next = { x: Math.round(origin.x), y: Math.round(origin.y) };
  if (savedOrigin && savedOrigin.x === next.x && savedOrigin.y === next.y) return;
  savedOrigin = next;
  void Storage.setItem(ORIGIN_KEY, JSON.stringify(next)).catch(() => {});
}

function persistOrigin(ref: WindowRef): void {
  try {
    const state = ref.state();
    if (!state) return;
    rememberOrigin(state.bounds.origin);
  } catch {
    return;
  }
}

function restoreOrigin(): void {
  void (async () => {
    const saved = await readOrigin();
    if (!saved) return;
    savedOrigin = saved;
    const current = overlayWindow;
    if (!current) return;
    try {
      current.setBounds({ origin: clampOrigin(saved, overlaySize()) });
    } catch {
      return;
    }
  })();
}

export function overlaySize(): { width: number; height: number } {
  const height = overlayContentHeight();
  return {
    width: OVERLAY_SIZE.width,
    height: height > 0 ? height : OVERLAY_SIZE.height,
  };
}

export function applyOverlayHeight(height: number): void {
  if (!(height > 0)) return;
  overlayContentHeight.set(height);
  const current = overlayWindow;
  if (!current || height === appliedHeight) return;
  try {
    current.setBounds({ size: { height } });
    appliedHeight = height;
  } catch {
    appliedHeight = 0;
  }
}

export function rankComps(comps: CompSummary[], gameVersion: string): OverlayComp[] {
  return comps.slice(0, RANK_LIMIT).map((comp) => ({
    compId: comp.compId,
    gameVersion,
    name: comp.name,
  }));
}

export function favoriteComps(comps: FavoriteComp[]): OverlayComp[] {
  return comps.map((comp) => ({
    compId: comp.compId,
    gameVersion: comp.gameVersion,
    name: comp.name,
  }));
}

export function overlayComps(
  source: OverlaySource,
  rank: OverlayComp[],
  favorites: OverlayComp[],
): OverlayComp[] {
  return source === "favorites" ? favorites : rank;
}

export function shortcutCaps(shortcut: string): string[] {
  let label = shortcut;
  try {
    label = keymap.label(shortcut);
  } catch {
    label = shortcut;
  }
  const caps = label.split("+").filter((part) => part.length > 0);
  return caps.length > 0 ? caps : [label];
}

function overlayOrigin() {
  const list = displays();
  const primary = list.find((item) => item.primary) ?? list[0];
  if (!primary) return undefined;
  const bounds = primary.visibleBounds;
  return {
    x: bounds.origin.x + bounds.size.width - OVERLAY_SIZE.width - MARGIN_RIGHT,
    y: bounds.origin.y + MARGIN_TOP,
  };
}

function startOrigin() {
  if (savedOrigin) return clampOrigin(savedOrigin, overlaySize());
  return overlayOrigin();
}

function openOverlayWindow(): boolean {
  try {
    const existing = Window.get(OVERLAY_WINDOW_ID);
    if (existing) {
      overlayWindow = existing;
      existing.show();
      return true;
    }
    const opened = Window.open(OverlayContent, {
      id: OVERLAY_WINDOW_ID,
      kind: "overlay",
      title: "悬浮窗",
      defaultSize: OVERLAY_SIZE,
      defaultPosition: startOrigin(),
      restoreBounds: false,
      titleBar: { style: "hidden", controls: "app" },
      frame: "none",
      level: "floating",
      resizable: false,
      movable: true,
      minimizable: false,
      maximizable: false,
      focusable: true,
      activate: false,
      pointerEvents: "auto",
      taskbar: false,
      transparent: true,
      shadow: false,
      closable: true,
      closeOnPress: false,
      closeOnEscape: false,
      closeOnBlur: false,
      workspaces: "all",
    });
    opened.on("closePress", () => stopOverlay());
    opened.on("boundsChange", (event) => {
      if (!event?.bounds) return;
      rememberOrigin(event.bounds.origin);
    });
    opened.on("close", () => {
      overlayWindow = null;
      overlayOn.set(false);
      overlayVisible.set(false);
    });
    overlayWindow = opened;
    appliedHeight = 0;
    applyOverlayHeight(overlayContentHeight());
    restoreOrigin();
    return true;
  } catch {
    overlayWindow = null;
    return false;
  }
}

export function showOverlay(): boolean {
  if (!isAvailable) {
    overlayWindowOk.set(false);
    overlayVisible.set(false);
    return false;
  }
  let shown = false;
  if (overlayWindow) {
    try {
      overlayWindow.show();
      shown = true;
    } catch {
      overlayWindow = null;
    }
  }
  if (!shown) shown = openOverlayWindow();
  overlayWindowOk.set(shown);
  overlayVisible.set(shown);
  return shown;
}

export function hideOverlay(): void {
  overlayVisible.set(false);
  const current = overlayWindow;
  if (!current) return;
  persistOrigin(current);
  try {
    current.hide();
  } catch {
    overlayWindow = null;
  }
}

export function startOverlay(): void {
  const shown = showOverlay();
  if (!shown) return;
  overlayOn.set(true);
  void registerHotkeys();
}

export function stopOverlay(): void {
  overlayOn.set(false);
  overlayVisible.set(false);
  overlayIndex.set(0);
  overlayHotkeys.set({ toggle: null, next: null });
  clearHotkeys();
  const current = overlayWindow;
  overlayWindow = null;
  appliedHeight = 0;
  if (!current) return;
  persistOrigin(current);
  try {
    current.close();
  } catch {
    return;
  }
}

export function toggleOverlay(): void {
  if (!overlayOn()) {
    startOverlay();
    return;
  }
  if (overlayVisible()) hideOverlay();
  else showOverlay();
}

export function setOverlaySource(source: OverlaySource): void {
  overlaySource.set(source);
  overlayIndex.set(0);
}

export function nextComp(): void {
  const total = overlayCount();
  if (total < 2) return;
  overlayIndex.set((overlayIndex() + 1) % total);
}

export function prevComp(): void {
  const total = overlayCount();
  if (total < 2) return;
  overlayIndex.set(((overlayIndex() - 1) % total + total) % total);
}

function clearHotkeys(): void {
  try {
    GlobalShortcut.unregisterAll();
  } catch {
    return;
  }
}

export async function registerHotkeys(): Promise<void> {
  if (!isAvailable) {
    overlayHotkeys.set({ toggle: null, next: null });
    return;
  }
  let toggle = false;
  let next = false;
  try {
    toggle = (await GlobalShortcut.register(TOGGLE_SHORTCUT, toggleOverlay)) === true;
    next = (await GlobalShortcut.register(NEXT_SHORTCUT, nextComp)) === true;
  } catch {
    toggle = false;
    next = false;
  }
  overlayHotkeys.set({ toggle, next });
}

initOverlayStyle();
void readOrigin().then((saved) => {
  if (saved && !savedOrigin) savedOrigin = saved;
});
