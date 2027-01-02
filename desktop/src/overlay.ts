import { keymap, signal, Storage } from "nsh";
import { displays, GlobalShortcut, isAvailable, Window, type WindowRef } from "nsh/desktop";
import { compVisible } from "./data/dataj";
import type { CompSummary } from "./data/types";
import type { FavoriteComp } from "./favorites";
import { OverlayContent } from "./components/overlay/OverlayContent";

export type OverlaySource = "rank" | "favorites";
export type OverlayStyle = "strip" | "panel";
export type OverlayTab = "quick" | "items" | "units" | "comps" | "conditions";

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
export const OVERLAY_PANEL_WIDTH = 780;

const RANK_LIMIT = 6;
const MARGIN_RIGHT = 24;
const MARGIN_TOP = 80;
const STYLE_KEY = "golden-cc.overlay-style";
const ORIGIN_KEY = "golden-cc.overlay-origin";

export const overlayOn = signal(false);
export const overlayVisible = signal(false);
export const overlaySource = signal<OverlaySource>("rank");
export const overlayStyle = signal<OverlayStyle>("strip");
export const overlayTab = signal<OverlayTab>("quick");
export const overlayIndex = signal(0);
export const overlayCount = signal(0);
export const overlayContentHeight = signal(0);
export const overlayWindowOk = signal(true);
export const overlayHotkeys = signal<OverlayHotkeys>({ toggle: null, next: null });

let overlayWindow: WindowRef | null = null;
let appliedSize: { width: number; height: number } | null = null;
let styleChosen = false;
let savedOrigin: OverlayOrigin | null = null;
let compList: OverlayComp[] = [];
let selectedCompId = "";

export function overlayWidth(style: OverlayStyle): number {
  return style === "panel" ? OVERLAY_PANEL_WIDTH : OVERLAY_SIZE.width;
}

export function setOverlayTab(tab: OverlayTab): void {
  overlayTab.set(tab);
}

export function setOverlayStyle(style: OverlayStyle): void {
  styleChosen = true;
  overlayStyle.set(style);
  void Storage.setItem(STYLE_KEY, style).catch(() => {});
  applyOverlayMode();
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

function displayBounds(origin: OverlayOrigin) {
  const list = displays();
  if (list.length === 0) return null;
  const hit = list.find((item) => {
    const bounds = item.visibleBounds;
    return (
      origin.x >= bounds.origin.x &&
      origin.x < bounds.origin.x + bounds.size.width &&
      origin.y >= bounds.origin.y &&
      origin.y < bounds.origin.y + bounds.size.height
    );
  });
  const target = hit ?? list.find((item) => item.primary) ?? list[0];
  return target ? target.visibleBounds : null;
}

function clampOrigin(origin: OverlayOrigin, size: { width: number; height: number }): OverlayOrigin {
  const bounds = displayBounds(origin);
  if (!bounds) return origin;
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
    width: overlayWidth(overlayStyle()),
    height: height > 0 ? height : OVERLAY_SIZE.height,
  };
}

function fitWindow(current: WindowRef, size: { width: number; height: number }): void {
  let origin: OverlayOrigin | null = null;
  try {
    origin = current.state()?.bounds.origin ?? null;
  } catch {
    origin = null;
  }
  try {
    current.setBounds({ size: { width: size.width, height: size.height } });
  } catch {
    appliedSize = null;
    return;
  }
  if (!origin) return;
  const clamped = clampOrigin(origin, size);
  if (Math.round(clamped.x) === Math.round(origin.x) && Math.round(clamped.y) === Math.round(origin.y)) {
    return;
  }
  try {
    current.setBounds({ origin: { x: Math.round(clamped.x), y: Math.round(clamped.y) } });
  } catch {
    return;
  }
  rememberOrigin(clamped);
}

export function applyOverlayHeight(height: number): void {
  if (!(height > 0)) return;
  overlayContentHeight.set(height);
  const current = overlayWindow;
  if (!current) return;
  const size = overlaySize();
  if (appliedSize && appliedSize.width === size.width && appliedSize.height === size.height) return;
  appliedSize = size;
  fitWindow(current, size);
}

function applyOverlayChrome(): void {
  const current = overlayWindow;
  if (!current) return;
  try {
    current.set({ activate: overlayStyle() === "panel" });
  } catch {
    return;
  }
  appliedSize = null;
  applyOverlayHeight(overlayContentHeight());
}

function applyOverlayMode(): void {
  if (!overlayVisible()) {
    appliedSize = null;
    return;
  }
  applyOverlayChrome();
}

export function rankComps(comps: CompSummary[], gameVersion: string): OverlayComp[] {
  return compVisible(comps)
    .slice(0, RANK_LIMIT)
    .map((comp) => ({
      compId: comp.compId,
      gameVersion,
      name: comp.name,
    }));
}

export function favoriteComps(comps: FavoriteComp[]): OverlayComp[] {
  return compVisible(comps).map((comp) => ({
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
    x: bounds.origin.x + bounds.size.width - overlayWidth(overlayStyle()) - MARGIN_RIGHT,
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
      defaultSize: overlaySize(),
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
      activate: overlayStyle() === "panel",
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
      const clamped = clampOrigin(event.bounds.origin, overlaySize());
      const moved =
        Math.round(clamped.x) !== Math.round(event.bounds.origin.x) ||
        Math.round(clamped.y) !== Math.round(event.bounds.origin.y);
      if (moved) {
        try {
          opened.setBounds({ origin: { x: Math.round(clamped.x), y: Math.round(clamped.y) } });
        } catch {
          return;
        }
        rememberOrigin(clamped);
        return;
      }
      rememberOrigin(event.bounds.origin);
    });
    opened.on("close", () => {
      overlayWindow = null;
      appliedSize = null;
      overlayOn.set(false);
      overlayVisible.set(false);
    });
    overlayWindow = opened;
    appliedSize = null;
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
  if (shown) applyOverlayChrome();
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
  overlayHotkeys.set({ toggle: null, next: null });
  clearHotkeys();
  const current = overlayWindow;
  overlayWindow = null;
  appliedSize = null;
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
  selectedCompId = "";
  overlayIndex.set(0);
}

export function syncOverlayComps(comps: OverlayComp[]): void {
  compList = comps;
  overlayCount.set(comps.length);
  if (comps.length === 0) return;
  const keep = selectedCompId ? comps.findIndex((comp) => comp.compId === selectedCompId) : -1;
  const current = overlayIndex();
  const next = keep >= 0 ? keep : Math.min(Math.max(current, 0), comps.length - 1);
  overlayIndex.set(next);
  selectedCompId = comps[next]?.compId ?? "";
}

export function selectOverlayComp(index: number): void {
  const count = compList.length;
  if (count === 0) {
    selectedCompId = "";
    overlayIndex.set(Math.max(index, 0));
    return;
  }
  const next = Math.min(Math.max(index, 0), count - 1);
  overlayIndex.set(next);
  selectedCompId = compList[next]?.compId ?? "";
}

export function nextComp(): void {
  const total = compList.length || overlayCount();
  if (total < 2) return;
  selectOverlayComp((overlayIndex() + 1) % total);
}

export function prevComp(): void {
  const total = compList.length || overlayCount();
  if (total < 2) return;
  selectOverlayComp(((overlayIndex() - 1) % total + total) % total);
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
