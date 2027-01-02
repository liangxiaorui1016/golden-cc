/** 展示格式：dataj 的百分比字段本身已是百分数，不再乘 100。 */

import { platform } from "./store";

export function formatPercent(value: number | null | undefined, digits = 1): string {
  if (value === null || value === undefined || Number.isNaN(value)) return "—";
  return `${value.toFixed(digits)}%`;
}

export function formatPickRate(value: number | null | undefined): string {
  if (value === null || value === undefined || Number.isNaN(value)) return "—";
  return `${value.toFixed(2)}/8`;
}

export function formatPlayRate(value: number | null | undefined): string {
  if (platform() === "tft") return formatPercent(value);
  return formatPickRate(value);
}

export function pickRateMeter(value: number | null | undefined): number | null {
  if (value === null || value === undefined || Number.isNaN(value)) return null;
  if (platform() === "tft") return Math.max(0, Math.min(100, value));
  return (Math.max(0, Math.min(8, value)) / 8) * 100;
}

export function formatNumber(value: number | null | undefined, digits = 2): string {
  if (value === null || value === undefined || Number.isNaN(value)) return "—";
  return value.toFixed(digits);
}

export function formatInt(value: number | null | undefined): string {
  if (value === null || value === undefined || Number.isNaN(value)) return "—";
  return Math.round(value).toLocaleString("en-US");
}

export function formatCompact(value: number | null | undefined): string {
  if (value === null || value === undefined || Number.isNaN(value)) return "—";
  if (Math.abs(value) >= 10000) return `${(value / 10000).toFixed(1)}万`;
  return value.toLocaleString("en-US");
}

export function formatDelta(value: number | null | undefined, digits = 2): string {
  if (value === null || value === undefined || Number.isNaN(value)) return "—";
  return `${value > 0 ? "+" : ""}${value.toFixed(digits)}`;
}

export function dateShort(value: string | undefined | null): string {
  if (!value) return "—";
  const text = String(value);
  return text.length >= 10 ? text.slice(0, 10) : text;
}

export function timeShort(value: string | undefined | null): string {
  if (!value) return "—";
  const text = String(value);
  return text.length >= 16 ? text.slice(0, 16) : text;
}

/** 本地时钟 HH:mm，用于页头「更新于」。 */
export function clockShort(date: Date = new Date()): string {
  return `${String(date.getHours()).padStart(2, "0")}:${String(date.getMinutes()).padStart(2, "0")}`;
}

export function firstChar(name: string): string {
  const trimmed = name.trim();
  return trimmed ? Array.from(trimmed)[0] : "?";
}
