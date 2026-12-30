/** dataj.cc 数据访问：版本、阵容梯队、阵容详情、阵容补充接口与四个统计页。 */

import type {
  BattleBuildGroup,
  CompDetail,
  CompEquipStat,
  CompEquipsPiece,
  CompHeroesPiece,
  CompHexesPiece,
  CompSummary,
  CompTrendPiece,
  GameVersion,
  PieceKind,
  StatsKind,
  StatsRowMap,
} from "./types";
import { fetchJson, fetchText } from "./http";

export const DATAJ_API = "https://www.dataj.cc/api/web";
export const DATAJ_SITE = "https://www.dataj.cc";
export const DEFAULT_SET_ID = 19;

interface Envelope<T> {
  code: number;
  message?: string;
  data: T;
}

export interface CompRankResult {
  setId: number;
  gameVersion: string;
  comps: CompSummary[];
}

interface VersionCache {
  setId: number;
  gameVersion: string;
  at: number;
}

let versionCache: VersionCache | null = null;
const VERSION_TTL = 5 * 60 * 1000;

function buildUrl(path: string, params: Record<string, string | number>): string {
  const query = Object.entries(params)
    .map(([key, value]) => `${encodeURIComponent(key)}=${encodeURIComponent(String(value))}`)
    .join("&");
  return `${DATAJ_API}${path}${query ? `?${query}` : ""}`;
}

async function getData<T>(
  path: string,
  params: Record<string, string | number>,
  signal?: AbortSignal,
): Promise<T> {
  const url = buildUrl(path, params);
  const payload = await fetchJson<Envelope<T>>(url, { signal });
  if (!payload || payload.code !== 200) {
    const message = payload?.message ? `：${payload.message}` : "";
    throw new Error(`dataj 业务错误 code=${payload?.code ?? "?"}${message}`);
  }
  return payload.data;
}

/** 当前 setId 下 startTime 最新的版本。 */
export async function resolveVersion(signal?: AbortSignal, setId = DEFAULT_SET_ID): Promise<string> {
  if (versionCache && versionCache.setId === setId && Date.now() - versionCache.at < VERSION_TTL) {
    return versionCache.gameVersion;
  }
  const versions = await getData<GameVersion[]>("/gamedata/gameVersion", { setId }, signal);
  if (!versions || versions.length === 0) throw new Error(`dataj 没有 setId=${setId} 的版本信息`);
  let newest = versions[0];
  for (const version of versions) {
    if (String(version.startTime ?? "") > String(newest.startTime ?? "")) newest = version;
  }
  const gameVersion = String(newest.gameVersion);
  versionCache = { setId, gameVersion, at: Date.now() };
  return gameVersion;
}

/** 当前版本完整梯队榜。刷新按钮会重新请求本接口。 */
export async function fetchCompRank(signal?: AbortSignal, setId = DEFAULT_SET_ID): Promise<CompRankResult> {
  const gameVersion = await resolveVersion(signal, setId);
  const comps = await getData<CompSummary[]>("/comp/rank", { setId, gameVersion }, signal);
  return { setId, gameVersion, comps: comps ?? [] };
}

export async function fetchCompDetail(
  compId: string,
  gameVersion: string,
  setId = DEFAULT_SET_ID,
  signal?: AbortSignal,
): Promise<CompDetail> {
  const comp = await getData<CompDetail>(
    `/comp/${encodeURIComponent(compId)}`,
    { setId, gameVersion },
    signal,
  );
  if (!comp) throw new Error(`未找到阵容 id=${compId}`);
  return comp;
}

export interface PieceResultMap {
  heroes: CompHeroesPiece;
  hexes: CompHexesPiece;
  equips: CompEquipsPiece;
  "battle-builds": BattleBuildGroup[];
  trend: CompTrendPiece;
}

export async function fetchCompPiece<K extends PieceKind>(
  compId: string,
  piece: K,
  gameVersion: string,
  setId = DEFAULT_SET_ID,
  signal?: AbortSignal,
): Promise<PieceResultMap[K]> {
  const path = `/comp/${encodeURIComponent(compId)}/${piece}`;
  const params: Record<string, string | number> = piece === "trend" ? {} : { setId, gameVersion };
  const data = await getData<PieceResultMap[K]>(path, params, signal);
  if (piece === "battle-builds") return (Array.isArray(data) ? data : []) as PieceResultMap[K];
  return ((data ?? (piece === "heroes" ? { heroes: [] } : piece === "hexes" ? { hexes: [] } : piece === "equips" ? { equips: [] } : { trend: [] })) as PieceResultMap[K]);
}

export async function fetchCompHeroes(compId: string, gameVersion: string, signal?: AbortSignal): Promise<CompHeroesPiece> {
  return fetchCompPiece(compId, "heroes", gameVersion, DEFAULT_SET_ID, signal);
}

export async function fetchCompHexes(compId: string, gameVersion: string, signal?: AbortSignal): Promise<CompHexesPiece> {
  return fetchCompPiece(compId, "hexes", gameVersion, DEFAULT_SET_ID, signal);
}

export async function fetchCompEquips(compId: string, gameVersion: string, signal?: AbortSignal): Promise<CompEquipsPiece> {
  return fetchCompPiece(compId, "equips", gameVersion, DEFAULT_SET_ID, signal);
}

export async function fetchCompBattleBuilds(
  compId: string,
  gameVersion: string,
  signal?: AbortSignal,
): Promise<BattleBuildGroup[]> {
  return fetchCompPiece(compId, "battle-builds", gameVersion, DEFAULT_SET_ID, signal);
}

export async function fetchCompTrend(compId: string, signal?: AbortSignal): Promise<CompTrendPiece> {
  return fetchCompPiece(compId, "trend", "", DEFAULT_SET_ID, signal);
}

/** 从 Next.js RSC payload 中取出 initialRows 的原始 JSON 数组。 */
export function extractInitialRows(html: string): unknown[] {
  const chunks: string[] = [];
  const re = /self\.__next_f\.push\((\[\s*[\s\S]*?\])\)<\/script>/g;
  let match: RegExpExecArray | null;
  while ((match = re.exec(html)) !== null) {
    try {
      const arr = JSON.parse(match[1]) as unknown[];
      if (Array.isArray(arr) && arr.length >= 2 && typeof arr[1] === "string") {
        chunks.push(arr[1]);
      }
    } catch {
      // 某一段不是 JSON（或只是注释）就跳过，与 Python 参考实现一致。
    }
  }
  const joined = chunks.join("");
  const marker = '"initialRows"';
  const index = joined.indexOf(marker);
  if (index < 0) throw new Error("dataj 页面响应里没有 initialRows，页面结构可能已变");
  const colon = joined.indexOf(":", index);
  if (colon < 0) throw new Error("dataj initialRows 缺少冒号");
  let pos = colon + 1;
  while (pos < joined.length && /\s/.test(joined[pos])) pos++;
  const end = scanJsonValue(joined, pos);
  if (end < 0) throw new Error("dataj initialRows 解析失败：括号不匹配");
  try {
    const rows = JSON.parse(joined.slice(pos, end + 1)) as unknown;
    if (!Array.isArray(rows)) throw new Error("dataj initialRows 不是数组");
    return rows;
  } catch (error) {
    const message = error instanceof Error ? error.message : String(error);
    throw new Error(`dataj initialRows 解析失败：${message}`);
  }
}

/** 从 pos 开始扫描一个 JSON 值，返回结束字符的下标；字符串转义与嵌套括号都处理。 */
function scanJsonValue(text: string, start: number): number {
  let depth = 0;
  let inString = false;
  let escaped = false;
  let began = false;
  for (let i = start; i < text.length; i++) {
    const ch = text[i];
    if (inString) {
      if (escaped) escaped = false;
      else if (ch === "\\") escaped = true;
      else if (ch === '"') inString = false;
      continue;
    }
    if (ch === '"') {
      inString = true;
      began = true;
      continue;
    }
    if (ch === "[" || ch === "{") {
      depth++;
      began = true;
      continue;
    }
    if (ch === "]" || ch === "}") {
      depth--;
      if (began && depth === 0) return i;
      continue;
    }
    if (!began) return -1;
  }
  return -1;
}

const STATS_URL: Record<StatsKind, string> = {
  hero: "hero",
  equip: "equip",
  hex: "hex",
  trait: "trait",
};

/** 统计页是 SSR，没有 JSON API；每次打开页面请求一次真实页面。 */
export async function fetchStats<K extends StatsKind>(
  kind: K,
  signal?: AbortSignal,
  setId = DEFAULT_SET_ID,
): Promise<StatsRowMap[K][]> {
  const gameVersion = await resolveVersion(signal, setId);
  const url = `${DATAJ_SITE}/${STATS_URL[kind]}?setId=${setId}&gameVersion=${encodeURIComponent(gameVersion)}`;
  const html = await fetchText(url, { signal, headers: { Accept: "text/html" } });
  const rows = extractInitialRows(html);
  return rows as StatsRowMap[K][];
}

export type { CompEquipStat };
