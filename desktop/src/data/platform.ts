import {
  DEFAULT_SET_ID,
  fetchCompDetail,
  fetchCompPiece,
  fetchCompRank,
  fetchExplorer,
  fetchHexComps,
  fetchStats,
  resolveVersion,
  statsEntityId,
  statsRowKey,
  type CompRankResult,
  type PieceResultMap,
} from "./dataj";
import { fetchCompTrends, type CompTrendsResult } from "./trends";
import {
  CHANGE_CATEGORIES,
  CATEGORY_LABELS,
  CHANGE_LABELS,
  DIRECTION_LABELS,
  filterChangeItems,
  groupChangeItems,
  loadVersionChanges,
  type ChangeGroup,
} from "./changes";
import {
  equipPicture,
  fetchOfficialNews,
  fetchOfficialNewsDetail,
  heroPicture,
  hexPicture,
  loadOfficialLineups,
  loadOfficialSeason,
  traitPicture,
  type LineupResult,
} from "./official";
import { AI_SKILLS, MCP_CONFIG, MCP_GROUPS, MCP_TOOL_COUNT, type AiSkill, type McpGroup } from "./ai";
import {
  resolveVideoPlayback,
  searchVideos,
  type MediaKind,
  type VideoHit,
  type VideoPlayback,
} from "./media";
import type {
  BattleBuildGroup,
  ChangeCategory,
  ChangeDirection,
  ChangeKind,
  CompDetail,
  CompEquipsPiece,
  CompHeroesPiece,
  CompHexesPiece,
  CompTrendPiece,
  ExplorerResult,
  ExplorerSelection,
  HexCompRow,
  OfficialLineup,
  OfficialNewsDetail,
  OfficialNewsResult,
  OfficialSeason,
  OfficialSeasonEntry,
  PieceKind,
  StatsKind,
  StatsRowMap,
  VersionChangesResult,
} from "./types";
import { currentRoute, goComps, onPlatformChange, platform, setStatsKindFallback, type Platform } from "../store";
import {
  TftError,
  resetTftCaches,
  tftAugmentBoard,
  tftAugmentCache,
  tftAugmentRarityLabel,
  tftAugmentTask,
  tftCompDetail,
  tftCompPosition,
  tftCompRank,
  tftCompTrends,
  tftEquipStats,
  tftExplorer,
  tftExplorerChoices,
  tftGroupList,
  tftHeroStats,
  tftNewsDetail,
  tftNewsList,
  tftOfficialLineup,
  tftOfficialLineups,
  tftOverview,
  tftResolveWindow,
  tftSeason,
  tftSeasonEntry,
  tftSeasonEquipPicture,
  tftSeasonHeroPicture,
  tftSeasonHexPicture,
  tftSeasonTraitPicture,
  tftTraitStats,
  tftVersions,
  type TftAugmentBoard,
  type TftAugmentTask,
  type TftCompDetailResult,
  type TftCompPieces,
  type TftCompPositionResult,
  type TftCompRankResult,
  type TftExplorerChoices,
  type TftGroupListResult,
  type TftOverviewResult,
  type TftSeasonResult,
  type TftVersion,
  type TftWindow,
} from "./tft";

export type { Platform };

export const PLATFORM_LABELS: Record<Platform, string> = {
  jcc: "金铲铲",
  tft: "云顶之弈",
};

export interface PlatformUnsupported {
  supported: false;
  platform: Platform;
  reason: string;
}

export interface PlatformOk<T> {
  supported: true;
  platform: Platform;
  data: T;
}

export type PlatformOutcome<T> = PlatformOk<T> | PlatformUnsupported;

function ok<T>(data: T): PlatformOutcome<T> {
  return { supported: true, platform: platform(), data };
}

function unsupported<T>(reason: string): PlatformOutcome<T> {
  return { supported: false, platform: platform(), reason };
}

function requireTftDetail(result: TftCompDetailResult): TftCompDetailResult {
  if (!result.found) {
    throw new TftError("云顶数据里查不到这套阵容，可能阵容已下线或链接已过期");
  }
  return result;
}

export function isSupported<T>(outcome: PlatformOutcome<T>): outcome is PlatformOk<T> {
  return outcome.supported;
}

export function unsupportedReason<T>(outcome: PlatformOutcome<T>): string {
  return outcome.supported ? "" : outcome.reason;
}

export type PlatformFeature =
  | "overview"
  | "comps"
  | "compDetail"
  | "trends"
  | "statsHero"
  | "statsEquip"
  | "statsTrait"
  | "statsHex"
  | "explorer"
  | "officialLineups"
  | "changes"
  | "news"
  | "equipQuick"
  | "favorites"
  | "profile"
  | "aiSkills"
  | "overlay"
  | "videos";

export const PLATFORM_FEATURES: Record<Platform, Record<PlatformFeature, boolean>> = {
  jcc: {
    overview: true,
    comps: true,
    compDetail: true,
    trends: true,
    statsHero: true,
    statsEquip: true,
    statsTrait: true,
    statsHex: true,
    explorer: true,
    officialLineups: true,
    changes: true,
    news: true,
    equipQuick: true,
    favorites: true,
    profile: true,
    aiSkills: true,
    overlay: true,
    videos: true,
  },
  tft: {
    overview: true,
    comps: true,
    compDetail: true,
    trends: true,
    statsHero: true,
    statsEquip: true,
    statsTrait: true,
    statsHex: true,
    explorer: true,
    officialLineups: true,
    changes: false,
    news: true,
    equipQuick: true,
    favorites: true,
    profile: false,
    aiSkills: true,
    overlay: true,
    videos: false,
  },
};

export function activePlatform(): Platform {
  return platform();
}

export function platformSupports(feature: PlatformFeature, target: Platform = activePlatform()): boolean {
  return PLATFORM_FEATURES[target][feature];
}

export function platformFeatures(target: Platform = activePlatform()): Record<PlatformFeature, boolean> {
  return PLATFORM_FEATURES[target];
}

export function platformLabel(target: Platform = activePlatform()): string {
  return PLATFORM_LABELS[target];
}

export async function platformCompRank(
  signal?: AbortSignal,
  force = false,
): Promise<PlatformOutcome<CompRankResult>> {
  if (activePlatform() === "jcc") {
    return ok(await fetchCompRank(signal, DEFAULT_SET_ID, force));
  }
  const result = await tftCompRank({ signal });
  return ok({
    setId: 0,
    gameVersion: result.version,
    comps: result.comps,
  });
}

export async function platformCompDetail(
  compId: string,
  gameVersion: string,
  signal?: AbortSignal,
  force = false,
): Promise<PlatformOutcome<CompDetail>> {
  if (activePlatform() === "jcc") {
    return ok(await fetchCompDetail(compId, gameVersion, DEFAULT_SET_ID, signal, force));
  }
  const result = requireTftDetail(await tftCompDetail(compId, signal, true));
  return ok(result.detail);
}

export async function platformCompPiece<K extends PieceKind>(
  compId: string,
  piece: K,
  gameVersion: string,
  signal?: AbortSignal,
  force = false,
): Promise<PlatformOutcome<PieceResultMap[K]>> {
  if (activePlatform() === "jcc") {
    return ok(await fetchCompPiece(compId, piece, gameVersion, DEFAULT_SET_ID, signal, force));
  }
  const pieces: TftCompPieces = requireTftDetail(await tftCompDetail(compId, signal, true)).pieces;
  return ok(pieces[piece as keyof TftCompPieces] as unknown as PieceResultMap[K]);
}

export async function platformCompTrends(
  signal?: AbortSignal,
  force = false,
): Promise<PlatformOutcome<CompTrendsResult>> {
  if (activePlatform() === "jcc") {
    return ok(await fetchCompTrends(signal, force));
  }
  return ok(await tftCompTrends({ signal, force }));
}

export async function platformCompPosition(
  compId: string,
  signal?: AbortSignal,
): Promise<PlatformOutcome<TftCompPositionResult | null>> {
  if (activePlatform() === "jcc") {
    return unsupported("金铲铲的站位随阵容详情返回，没有独立站位接口");
  }
  return ok(await tftCompPosition(compId, signal, true));
}

export async function platformCompPositionData(
  compId: string,
  signal?: AbortSignal,
): Promise<TftCompPositionResult | null> {
  const outcome = await platformCompPosition(compId, signal);
  return isSupported(outcome) ? outcome.data : null;
}

export async function platformCompDetailFull(
  compId: string,
  gameVersion: string,
  signal?: AbortSignal,
  force = false,
): Promise<PlatformOutcome<TftCompDetailResult | CompDetail>> {
  if (activePlatform() === "jcc") {
    return ok(await fetchCompDetail(compId, gameVersion, DEFAULT_SET_ID, signal, force));
  }
  return ok(requireTftDetail(await tftCompDetail(compId, signal, true)));
}

export async function platformStats<K extends StatsKind>(
  kind: K,
  signal?: AbortSignal,
): Promise<PlatformOutcome<StatsRowMap[K][]>> {
  if (activePlatform() === "jcc") {
    return ok(await fetchStats(kind, signal));
  }
  if (kind === "hex") {
    return ok((await tftAugmentCache()) as unknown as StatsRowMap[K][]);
  }
  const rows =
    kind === "hero"
      ? await tftHeroStats({ signal })
      : kind === "equip"
        ? await tftEquipStats({ signal })
        : await tftTraitStats({ signal });
  return ok(rows as unknown as StatsRowMap[K][]);
}

export async function platformSeason(
  signal?: AbortSignal,
  force = false,
): Promise<PlatformOutcome<OfficialSeason>> {
  if (activePlatform() === "jcc") {
    return ok(await loadOfficialSeason(signal, force));
  }
  return ok(await tftSeason(signal, force));
}

export async function platformTftSeason(
  signal?: AbortSignal,
  force = false,
): Promise<TftSeasonResult> {
  return tftSeason(signal, force);
}

export async function platformHexComps(
  hexId: string | number,
  signal?: AbortSignal,
): Promise<PlatformOutcome<HexCompRow[]>> {
  if (activePlatform() === "jcc") {
    return ok(await fetchHexComps(hexId, signal, DEFAULT_SET_ID));
  }
  return unsupported("云顶没有海克斯推荐英雄统计");
}

export async function platformExplorer(
  selection: ExplorerSelection,
  signal?: AbortSignal,
): Promise<PlatformOutcome<ExplorerResult>> {
  if (activePlatform() === "jcc") {
    return ok(await fetchExplorer(selection, signal));
  }
  return ok(await tftExplorer(selection, { signal }));
}

export function platformExplorerChoices(season: OfficialSeason | null): TftExplorerChoices {
  return tftExplorerChoices(season);
}

export async function platformChanges(
  signal?: AbortSignal,
): Promise<PlatformOutcome<VersionChangesResult>> {
  if (activePlatform() === "jcc") {
    return ok(await loadVersionChanges(signal));
  }
  return unsupported("版本变动来自金铲铲官方版本数据与公告，云顶模式隐藏");
}

export async function platformNews(
  start = 0,
  limit = 10,
  signal?: AbortSignal,
): Promise<PlatformOutcome<OfficialNewsResult>> {
  if (activePlatform() === "jcc") {
    return ok(await fetchOfficialNews(start, limit, signal));
  }
  return ok(await tftNewsList(start, limit, signal));
}

export async function platformNewsDetail(
  docId: string,
  signal?: AbortSignal,
): Promise<PlatformOutcome<OfficialNewsDetail>> {
  if (activePlatform() === "jcc") {
    return ok(await fetchOfficialNewsDetail(docId, signal));
  }
  return ok(await tftNewsDetail(docId, signal));
}

export async function platformOfficialLineups(
  signal?: AbortSignal,
): Promise<PlatformOutcome<LineupResult>> {
  if (activePlatform() === "jcc") {
    return ok(await loadOfficialLineups(signal));
  }
  return ok(await tftOfficialLineups(signal));
}

export async function platformOfficialLineup(
  lineupId: string,
  signal?: AbortSignal,
): Promise<PlatformOutcome<OfficialLineup | null>> {
  if (activePlatform() !== "jcc") {
    return ok(await tftOfficialLineup(String(lineupId ?? ""), signal));
  }
  const result = await loadOfficialLineups(signal);
  const id = String(lineupId ?? "").trim();
  const hit = result.items.find((item) => item.id === id) ?? null;
  return ok(hit);
}

export async function platformVersion(signal?: AbortSignal): Promise<PlatformOutcome<string>> {
  if (activePlatform() === "jcc") {
    return ok(await resolveVersion(signal));
  }
  const window = await tftResolveWindow({ signal });
  return ok(window.version);
}

export async function platformVersions(signal?: AbortSignal): Promise<PlatformOutcome<TftVersion[] | string[]>> {
  if (activePlatform() === "jcc") {
    return ok([await resolveVersion(signal)]);
  }
  return ok(await tftVersions(signal));
}

export async function platformWindow(
  options: { version?: string; date?: string; signal?: AbortSignal } = {},
): Promise<PlatformOutcome<TftWindow | null>> {
  if (activePlatform() === "jcc") {
    return unsupported("金铲铲统计窗口由 dataj 版本决定，没有日期窗口的概念");
  }
  return ok(await tftResolveWindow(options));
}

export async function platformOverview(
  signal?: AbortSignal,
): Promise<PlatformOutcome<TftOverviewResult | null>> {
  if (activePlatform() === "jcc") {
    return unsupported("金铲铲总览由阵容排行与官方公告拼出，没有对局概览接口");
  }
  return ok(await tftOverview({ signal }));
}

export async function platformGroupList(
  signal?: AbortSignal,
): Promise<PlatformOutcome<TftGroupListResult | null>> {
  if (activePlatform() === "jcc") {
    return unsupported("金铲铲没有分组阵容榜");
  }
  return ok(await tftGroupList(signal));
}

export function platformHeroImage(season: OfficialSeason | null, heroId: string | number): string | undefined {
  if (!season) return undefined;
  if (activePlatform() === "jcc") return heroPicture(season, heroId);
  return tftSeasonHeroPicture(season, heroId);
}

export function platformEquipImage(season: OfficialSeason | null, equipId: string | number): string | undefined {
  if (!season) return undefined;
  if (activePlatform() === "jcc") return equipPicture(season, equipId);
  return tftSeasonEquipPicture(season, equipId);
}

export function platformTraitImage(season: OfficialSeason | null, traitId: string | number): string | undefined {
  if (!season) return undefined;
  if (activePlatform() === "jcc") return traitPicture(season, traitId);
  return tftSeasonTraitPicture(season, traitId);
}

export function platformHexImage(season: OfficialSeason | null, hexId: string | number): string | undefined {
  if (!season) return undefined;
  if (activePlatform() === "jcc") return hexPicture(season, hexId);
  return tftSeasonHexPicture(season, hexId);
}

export function platformHexQuality(
  season: OfficialSeason | null,
  hexId: string | number | null | undefined,
  rarity?: unknown,
  name?: string,
): string {
  if (activePlatform() === "jcc") {
    const entry = platformHexEntry(season, hexId, name);
    const level = entry ? entry["level"] : undefined;
    return level !== undefined && level !== "" ? `强化等级 ${level}` : "海克斯";
  }
  const direct = tftAugmentRarityLabel(rarity);
  if (direct) return direct;
  const entry = platformHexEntry(season, hexId, name);
  return tftAugmentRarityLabel(entry ? entry["level"] : null) || "强化符文";
}

export const platformAugmentTask = tftAugmentTask;

export function platformAugmentBoard(signal?: AbortSignal): Promise<TftAugmentBoard> {
  return tftAugmentBoard(signal);
}

export function platformEntryName(
  season: OfficialSeason | null,
  kind: "hero" | "equip" | "trait" | "hex",
  id: string | number,
  fallback = "",
): string {
  if (!season) return fallback || String(id ?? "");
  if (activePlatform() === "jcc") {
    const map = kind === "hero" ? season.heroes : kind === "equip" ? season.equips : kind === "trait" ? season.traits : season.hexes;
    const entry = map[String(id)];
    return entry?.name || fallback || String(id ?? "");
  }
  const entry = tftSeasonEntry(season, kind, id);
  return entry?.name || fallback || String(id ?? "");
}

export function resetPlatformCaches(): void {
  resetTftCaches();
}

function need<T>(outcome: PlatformOutcome<T>): T {
  if (!outcome.supported) throw new Error(outcome.reason);
  return outcome.data;
}

export async function platformSeasonData(signal?: AbortSignal, force = false): Promise<OfficialSeason> {
  return need(await platformSeason(signal, force));
}

export async function platformCompRankData(signal?: AbortSignal, force = false): Promise<CompRankResult> {
  return need(await platformCompRank(signal, force));
}

export async function platformCompDetailData(
  compId: string,
  gameVersion: string,
  signal?: AbortSignal,
  force = false,
): Promise<CompDetail> {
  return need(await platformCompDetail(compId, gameVersion, signal, force));
}

export async function platformCompPieceData<K extends PieceKind>(
  compId: string,
  piece: K,
  gameVersion: string,
  signal?: AbortSignal,
  force = false,
): Promise<PieceResultMap[K]> {
  return need(await platformCompPiece(compId, piece, gameVersion, signal, force));
}

export async function platformCompHeroesData(
  compId: string,
  gameVersion: string,
  signal?: AbortSignal,
  force = false,
): Promise<CompHeroesPiece> {
  return platformCompPieceData(compId, "heroes", gameVersion, signal, force);
}

export async function platformCompHexesData(
  compId: string,
  gameVersion: string,
  signal?: AbortSignal,
  force = false,
): Promise<CompHexesPiece> {
  return platformCompPieceData(compId, "hexes", gameVersion, signal, force);
}

export async function platformCompEquipsData(
  compId: string,
  gameVersion: string,
  signal?: AbortSignal,
  force = false,
): Promise<CompEquipsPiece> {
  return platformCompPieceData(compId, "equips", gameVersion, signal, force);
}

export async function platformCompBattleBuildsData(
  compId: string,
  gameVersion: string,
  signal?: AbortSignal,
  force = false,
): Promise<BattleBuildGroup[]> {
  return platformCompPieceData(compId, "battle-builds", gameVersion, signal, force);
}

export async function platformCompTrendData(
  compId: string,
  signal?: AbortSignal,
  force = false,
): Promise<CompTrendPiece> {
  return platformCompPieceData(compId, "trend", "", signal, force);
}

export async function platformCompTrendsData(signal?: AbortSignal, force = false): Promise<CompTrendsResult> {
  return need(await platformCompTrends(signal, force));
}

export async function platformStatsData<K extends StatsKind>(
  kind: K,
  signal?: AbortSignal,
): Promise<StatsRowMap[K][]> {
  return need(await platformStats(kind, signal));
}

export async function platformHexCompsData(
  hexId: string | number,
  signal?: AbortSignal,
): Promise<HexCompRow[]> {
  return need(await platformHexComps(hexId, signal));
}

export async function platformExplorerData(
  selection: ExplorerSelection,
  signal?: AbortSignal,
): Promise<ExplorerResult> {
  return need(await platformExplorer(selection, signal));
}

export async function platformVersionData(signal?: AbortSignal): Promise<string> {
  return need(await platformVersion(signal));
}

export async function platformNewsData(
  start = 0,
  limit = 10,
  signal?: AbortSignal,
): Promise<OfficialNewsResult> {
  return need(await platformNews(start, limit, signal));
}

export async function platformNewsDetailData(
  docId: string,
  signal?: AbortSignal,
): Promise<OfficialNewsDetail> {
  return need(await platformNewsDetail(docId, signal));
}

export async function platformLineupsData(signal?: AbortSignal): Promise<LineupResult> {
  return need(await platformOfficialLineups(signal));
}

export async function platformChangesData(signal?: AbortSignal): Promise<VersionChangesResult> {
  return need(await platformChanges(signal));
}

export function platformStatsRowKey(kind: StatsKind, row: StatsRowMap[StatsKind]): string {
  return statsRowKey(kind, row);
}

export function platformStatsEntityId(kind: StatsKind, row: StatsRowMap[StatsKind]): string {
  return statsEntityId(kind, row);
}

export {
  CATEGORY_LABELS,
  CHANGE_CATEGORIES,
  CHANGE_LABELS,
  DIRECTION_LABELS,
  filterChangeItems,
  groupChangeItems,
};

export type { AiSkill, ChangeCategory, ChangeDirection, ChangeGroup, ChangeKind, McpGroup, MediaKind, VideoHit, VideoPlayback };

export async function platformVideos(
  kind: MediaKind,
  name: string,
  season: OfficialSeason | null = null,
  signal?: AbortSignal,
): Promise<PlatformOutcome<VideoHit[]>> {
  if (!platformSupports("videos")) {
    return unsupported("视频讲解检索的是金铲铲对局视频，云顶模式不展示");
  }
  return ok(await searchVideos(kind, name, season, signal));
}

export async function platformVideoPlayback(
  bvid: string,
  signal?: AbortSignal,
): Promise<PlatformOutcome<VideoPlayback>> {
  if (!platformSupports("videos")) {
    return unsupported("视频讲解检索的是金铲铲对局视频，云顶模式不展示");
  }
  return ok(await resolveVideoPlayback(bvid, signal));
}

const TFT_MCP_CONFIG = `{
  "mcpServers": {
    "tft": {
      "command": "python",
      "args": ["-X", "utf8", "-m", "tft_cli.mcp"],
      "env": { "PYTHONPATH": "E:\\\\workspace\\\\golden-cc\\\\src" }
    }
  }
}`;

const TFT_MCP_GROUPS: McpGroup[] = [
  {
    id: "overview",
    name: "对局概览",
    summary: "场次、名次分布与等级分布",
    art: { kind: "hero", name: "烬" },
    tools: ["tft_overview"],
  },
  {
    id: "comps",
    name: "阵容",
    summary: "梯队与阵容详情",
    art: { kind: "hero", name: "烬" },
    tools: ["tft_comps", "tft_comp"],
  },
  {
    id: "groups",
    name: "阵容分组",
    summary: "全量分组与转职数据",
    art: { kind: "trait", name: "爵士乐" },
    tools: ["tft_groups"],
  },
  {
    id: "stats",
    name: "统计",
    summary: "英雄 / 装备 / 羁绊排行",
    art: { kind: "hero", name: "蕾欧娜" },
    tools: ["tft_hero_stats", "tft_equip_stats", "tft_trait_stats"],
  },
  {
    id: "data",
    name: "官方资料",
    summary: "弈子、装备、强化符文与羁绊",
    art: { kind: "equip", name: "死亡之刃" },
    tools: ["tft_champions", "tft_equips", "tft_hexes", "tft_traits"],
  },
  {
    id: "system",
    name: "系统",
    summary: "版本、状态与缓存信息",
    art: { kind: "hex", name: "金蛋" },
    tools: ["tft_info", "tft_status", "tft_versions"],
  },
];

const TFT_AI_SKILLS: AiSkill[] = [
  {
    id: "meta-comps",
    name: "版本强势阵容",
    summary: "挑出当前最值得练的阵容",
    prompt:
      "查一下当前版本最强势的 5 套阵容，按平均排名排序，分别告诉我：核心弈子、主C装备、成型人口，以及各自的强度理由。",
    art: { kind: "hero", name: "烬" },
  },
  {
    id: "equip-plan",
    name: "装备分配",
    summary: "主C / 副C / 前排装备优先级",
    prompt:
      "根据当前版本的数据，为这套阵容排出主C、副C和前排的装备优先级，并说明每件装备适合谁、为什么。",
    art: { kind: "equip", name: "死亡之刃" },
  },
  {
    id: "hex-plan",
    name: "强化符文选择",
    summary: "2-1 / 3-2 / 4-2 拿什么",
    prompt:
      "这套阵容在 2-1、3-2、4-2 三个强化符文节点分别该拿什么？请按通用、装备、经济三类给出优先级和备选。",
    art: { kind: "hex", name: "金蛋" },
  },
  {
    id: "pacing",
    name: "过渡与节奏",
    summary: "过渡、D 牌与上人口节奏",
    prompt:
      "帮我拆解这套阵容的前期过渡、D 牌时机和上人口节奏，用不超过 3 条要点说明。",
    art: { kind: "trait", name: "爵士乐" },
  },
  {
    id: "reverse-comp",
    name: "手牌反查",
    summary: "按手牌反查命中率最高的阵容",
    prompt:
      "我手上有【弈子】和【装备】，帮我找出命中率最高的阵容，并说明这些棋子为什么能凑在一起。",
    art: { kind: "hero", name: "蕾欧娜" },
  },
  {
    id: "review",
    name: "对局复盘",
    summary: "找出反复掉分的共同原因",
    prompt:
      "这是我最近 10 局的名次和阵容：……请找出反复掉分的共同原因，并给出下一阶段最该练的 3 件事。",
    art: { kind: "hero", name: "卢锡安" },
  },
];

export function platformAiSkills(): AiSkill[] {
  return activePlatform() === "tft" ? TFT_AI_SKILLS : AI_SKILLS;
}

export function platformMcpGroups(): McpGroup[] {
  return activePlatform() === "tft" ? TFT_MCP_GROUPS : MCP_GROUPS;
}

export function platformMcpToolCount(): number {
  if (activePlatform() !== "tft") return MCP_TOOL_COUNT;
  return TFT_MCP_GROUPS.reduce((sum, group) => sum + group.tools.length, 0);
}

export function platformMcpConfig(): string {
  return activePlatform() === "tft" ? TFT_MCP_CONFIG : MCP_CONFIG;
}

export function platformMcpService(): string {
  return activePlatform() === "tft" ? "tft" : "jcc";
}

export function platformMcpName(): string {
  return activePlatform() === "tft" ? "tft MCP" : "jcc MCP";
}

export function platformMcpSummary(): string {
  return activePlatform() === "tft"
    ? "阵容、分组、统计与官方资料，一个服务全部接通。"
    : "阵容、统计、推荐阵容、公告与资料，一个服务全部接通。";
}

export interface PlatformTraitHero {
  name: string;
  picture?: string;
  price?: number;
}

export function platformHeroEntry(
  season: OfficialSeason | null,
  heroId: string | number | null | undefined,
  name?: string,
): OfficialSeasonEntry | undefined {
  if (!season) return undefined;
  const id = String(heroId ?? "").trim();
  if (id) {
    if (activePlatform() === "jcc") {
      const direct = season.heroes[id] ?? season.heroes[`1${id}`];
      if (direct) return direct;
    } else {
      const hit = tftSeasonEntry(season, "hero", id);
      if (hit) return hit;
    }
  }
  const target = (name ?? "").trim();
  if (target) return Object.values(season.heroes).find((entry) => entry.name === target);
  return undefined;
}

export function platformEquipEntry(
  season: OfficialSeason | null,
  equipId: string | number | null | undefined,
  name?: string,
): OfficialSeasonEntry | undefined {
  if (!season) return undefined;
  const id = String(equipId ?? "").trim();
  if (id) {
    if (activePlatform() === "jcc") {
      const direct = season.equips[id];
      if (direct) return direct;
    } else {
      const hit = tftSeasonEntry(season, "equip", id);
      if (hit) return hit;
    }
  }
  const target = (name ?? "").trim();
  if (target) return Object.values(season.equips).find((entry) => entry.name === target);
  return undefined;
}

export function platformHexEntry(
  season: OfficialSeason | null,
  hexId: string | number | null | undefined,
  name?: string,
): OfficialSeasonEntry | undefined {
  if (!season) return undefined;
  const id = String(hexId ?? "").trim();
  if (id) {
    if (activePlatform() === "jcc") {
      const direct = season.hexes[id];
      if (direct) return direct;
    } else {
      const hit = tftSeasonEntry(season, "hex", id);
      if (hit) return hit;
    }
  }
  const target = (name ?? "").trim();
  if (target) return Object.values(season.hexes).find((entry) => entry.name === target);
  return undefined;
}

export function platformTraitRow(
  season: OfficialSeason | null,
  traitId: string | number | null | undefined,
  name?: string,
): OfficialSeasonEntry | undefined {
  if (!season) return undefined;
  const key = String(traitId ?? "").trim();
  if (key) {
    if (activePlatform() === "jcc") {
      const direct = season.traits[key];
      if (direct) return direct;
      const found = Object.values(season.traits).find((entry) => String(entry["checkId"] ?? "") === key);
      if (found) return found;
    } else {
      const hit = tftSeasonEntry(season, "trait", key);
      if (hit) return hit;
      const found = Object.values(season.traits).find(
        (entry) =>
          String(entry["checkId"] ?? "") === key ||
          String(entry.id ?? "") === key ||
          String(entry["characterid"] ?? "") === key,
      );
      if (found) return found;
    }
  }
  const target = (name ?? "").trim();
  if (target) return Object.values(season.traits).find((entry) => entry.name === target);
  return undefined;
}

export function platformTraitEntries(
  season: OfficialSeason | null,
  traitId: string | number | undefined,
  name?: string,
): OfficialSeasonEntry[] {
  if (!season) return [];
  const id = String(traitId ?? "").trim();
  const entries = Object.values(season.traits);
  let rows: OfficialSeasonEntry[] = [];
  if (id) {
    if (activePlatform() === "jcc") {
      rows = entries.filter((entry) => String(entry["checkId"] ?? "") === id || String(entry.id ?? "") === id);
    } else {
      rows = entries.filter(
        (entry) =>
          String(entry["checkId"] ?? "") === id ||
          String(entry.id ?? "") === id ||
          String(entry["traitId"] ?? "") === id ||
          String(entry["characterid"] ?? "") === id,
      );
      if (rows.length === 0) {
        const hit = tftSeasonEntry(season, "trait", id);
        const core = hit ? String(hit["checkId"] ?? hit["traitId"] ?? "") : "";
        if (core) rows = entries.filter((entry) => String(entry["checkId"] ?? "") === core);
      }
    }
  }
  if (rows.length === 0 && name) rows = entries.filter((entry) => entry.name === name);
  return rows.sort((left, right) => Number(left["level"] ?? 0) - Number(right["level"] ?? 0));
}

export function platformTraitName(
  season: OfficialSeason | null,
  traitId: string | number | undefined,
): string {
  if (!season) return "";
  const key = String(traitId ?? "").trim();
  if (!key) return "";
  if (activePlatform() === "jcc") {
    const direct = season.traits[key];
    if (direct?.name) return direct.name;
    const found = Object.values(season.traits).find((entry) => String(entry["checkId"] ?? "") === key);
    return found?.name ?? "";
  }
  const hit = tftSeasonEntry(season, "trait", key);
  if (hit?.name) return hit.name;
  const found = Object.values(season.traits).find(
    (entry) => String(entry["checkId"] ?? "") === key || String(entry["characterid"] ?? "") === key,
  );
  return found?.name ?? "";
}

function sortTraitHeroes(items: PlatformTraitHero[]): PlatformTraitHero[] {
  return items.sort(
    (left, right) => (left.price ?? 0) - (right.price ?? 0) || left.name.localeCompare(right.name, "zh"),
  );
}

export function platformTraitHeroes(
  season: OfficialSeason | null,
  traitId: string | number | undefined,
): PlatformTraitHero[] {
  if (!season) return [];
  const id = String(traitId ?? "").trim();
  if (!id) return [];
  if (activePlatform() === "jcc") {
    const seen = new Map<string, PlatformTraitHero>();
    for (const entry of Object.values(season.heroes)) {
      const cls = String(entry["class"] ?? "");
      const species = String(entry["species"] ?? "");
      if (cls !== id && species !== id) continue;
      const price = Number(entry["price"] ?? 0);
      if (!(price > 0) || price > 5) continue;
      if (seen.has(entry.name)) continue;
      seen.set(entry.name, { name: entry.name, picture: entry.picture || entry.icon, price });
    }
    return sortTraitHeroes([...seen.values()]);
  }
  const heroIds: string[] = [];
  for (const row of platformTraitEntries(season, id)) {
    const list = Array.isArray(row["heroIds"]) ? (row["heroIds"] as unknown[]) : [];
    for (const raw of list) {
      const value = String(raw ?? "").trim();
      if (value && !heroIds.includes(value)) heroIds.push(value);
    }
  }
  const seen = new Map<string, PlatformTraitHero>();
  for (const heroId of heroIds) {
    const entry = season.heroes[heroId] ?? tftSeasonEntry(season, "hero", heroId);
    if (!entry?.name) continue;
    if (seen.has(entry.name)) continue;
    const price = Number(entry["price"] ?? 0);
    const item: PlatformTraitHero = { name: entry.name, picture: entry.picture || entry.icon };
    if (Number.isFinite(price) && price > 0) item.price = price;
    seen.set(entry.name, item);
  }
  return sortTraitHeroes([...seen.values()]);
}

export function platformHeroTraits(
  season: OfficialSeason | null,
  heroId: string | number | undefined,
): string[] {
  const entry = platformHeroEntry(season, heroId);
  if (!entry) return [];
  const marks: string[] = [];
  const separator = activePlatform() === "jcc" ? "|" : ",";
  for (const value of [entry["class"], entry["species"]]) {
    for (const part of String(value ?? "").split(separator)) {
      const mark = part.trim();
      if (mark && !marks.includes(mark)) marks.push(mark);
    }
  }
  return marks;
}

export function platformTraitMatches(
  season: OfficialSeason | null,
  traitId: string | number | undefined,
  marks: readonly string[],
): boolean {
  if (marks.length === 0) return false;
  const keys = new Set<string>();
  const id = String(traitId ?? "").trim();
  if (id) keys.add(id);
  const row = platformTraitRow(season, traitId);
  if (row) {
    for (const field of ["checkId", "traitId", "characterid", "id"]) {
      const value = String(row[field] ?? "").trim();
      if (value) keys.add(value);
    }
  }
  return marks.some((mark) => keys.has(mark.trim()));
}

export function platformEntry(
  season: OfficialSeason | null,
  kind: "hero" | "equip" | "trait" | "hex",
  id: string | number | null | undefined,
  name?: string,
): OfficialSeasonEntry | undefined {
  if (kind === "hero") return platformHeroEntry(season, id, name);
  if (kind === "equip") return platformEquipEntry(season, id, name);
  if (kind === "hex") return platformHexEntry(season, id, name);
  return platformTraitRow(season, id, name);
}

function routeAllowed(target: Platform): boolean {
  const features = PLATFORM_FEATURES[target];
  const route = currentRoute();
  if (route.name === "explorer") return features.explorer;
  if (route.name === "official" || route.name === "official-detail") return features.officialLineups;
  if (route.name === "changes") return features.changes;
  if (route.name === "news" || route.name === "news-detail") return features.news;
  if (route.name === "profile") return features.profile;
  if (route.name === "hex-detail") return features.statsHex;
  if (route.name === "trend") return features.trends;
  if (route.name === "stats") return route.kind !== "hex" || features.statsHex;
  return true;
}

onPlatformChange((next) => {
  resetPlatformCaches();
  if (!routeAllowed(next)) goComps();
});

setStatsKindFallback((kind) => (kind === "hex" && !platformSupports("statsHex") ? "hero" : kind));
