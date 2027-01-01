export type NewsKind = "version" | "fix" | "event" | "notice";

export interface NewsBadge {
  kind: NewsKind;
  label: string;
  rootClass: string;
  labelClass: string;
}

const VERSION_WITH_SUFFIX = /(\d+\.\d+[a-z]?)\s*版本/i;
const VERSION_AFTER_WORD = /版本\s*(\d+\.\d+[a-z]?)/i;
const VERSION_ANY = /\d+\.\d+[a-z]?/i;

const FIX_PATTERN = /问题修复|修复/;
const EVENT_PATTERN = /活动|福利|商城|登录|庆典|开启/;

const KIND_ROOT: Record<NewsKind, string> = {
  version: "border-chart-2/40 bg-chart-2/10",
  fix: "border-up/40 bg-up/10",
  event: "border-gold/40 bg-gold/10",
  notice: "border-border bg-muted",
};

const KIND_INK: Record<NewsKind, string> = {
  version: "text-chart-2",
  fix: "text-up",
  event: "text-gold",
  notice: "text-muted-foreground",
};

const KIND_LABEL: Record<NewsKind, string> = {
  version: "版本更新",
  fix: "问题修复",
  event: "活动",
  notice: "公告",
};

export function newsVersion(title: string): string {
  const matched = VERSION_WITH_SUFFIX.exec(title) ?? VERSION_AFTER_WORD.exec(title);
  if (matched) return matched[1];
  const loose = VERSION_ANY.exec(title);
  return loose ? loose[0] : "";
}

export function newsKind(title: string): NewsKind {
  if (VERSION_WITH_SUFFIX.test(title) || VERSION_AFTER_WORD.test(title)) return "version";
  if (title.includes("版本") && title.includes("更新")) return "version";
  if (FIX_PATTERN.test(title)) return "fix";
  if (EVENT_PATTERN.test(title)) return "event";
  return "notice";
}

export function newsBadge(title: string): NewsBadge {
  const kind = newsKind(title);
  const version = kind === "version" ? newsVersion(title) : "";
  const label = version ? `${KIND_LABEL[kind]} ${version}` : KIND_LABEL[kind];
  return { kind, label, rootClass: KIND_ROOT[kind], labelClass: KIND_INK[kind] };
}
