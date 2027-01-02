/** 领域类型：dataj.cc 与腾讯官方公开源的真实响应形状（数值容错为可空）。 */

export interface GameVersion {
  gameVersion: string;
  startTime?: string;
  battleCount?: number;
}

export interface HeroRef {
  /** 阵容内行 id。 */
  id: string;
  /** dataj 英雄 id；官方 id 为 "1" + heroId。 */
  heroId: string;
  heroName: string;
  heroType?: number;
  isCarry?: boolean;
  isSubCarry?: boolean;
  isCore?: boolean;
  price?: number;
  heroStarNum?: number | null;
  /** 4×7 棋盘的真实站位，格式 row,col；仅详情接口返回。 */
  position?: string;
}

export interface TraitRef {
  id: string;
  name: string;
}

export interface EquipRef {
  heroId: string;
  equipId: string;
  compHeroId: string;
}

export interface PlaceDistEntry {
  ranking: number;
  count: number;
}

export interface CompSummary {
  compId: string;
  name: string;
  heroes: HeroRef[];
  traits: TraitRef[];
  equips: EquipRef[];
  conditions?: unknown[];
  top4Rate?: number | null;
  topRate?: number | null;
  pickRate?: number | null;
  avgPlacement?: number | null;
  sampleCount?: number | null;
  tier?: string | null;
  dataMode?: string;
}

export interface CompDetail extends CompSummary {
  desc?: string | null;
  gameCode?: string | null;
  placementDistribution?: PlaceDistEntry[] | null;
}

export interface StarBreakdown {
  starLevel: number;
  sampleCount?: number | null;
  playRate?: number | null;
  avgPlacement?: number | null;
}

export interface EquipCountBreakdown {
  equipCount: number;
  sampleCount?: number | null;
  playRate?: number | null;
  avgPlacement?: number | null;
}

export interface CompHeroStat extends HeroRef {
  sampleCount?: number | null;
  playRate?: number | null;
  avgPlacement?: number | null;
  top4Rate?: number | null;
  topRate?: number | null;
  starBreakdown?: StarBreakdown[];
  equipCountBreakdown?: EquipCountBreakdown[];
}

export interface CompHeroesPiece {
  compId?: string;
  heroes: CompHeroStat[];
}

export interface RoundStat {
  round?: number;
  roundLabel?: string;
  sampleCount?: number | null;
  playRate?: number | null;
  avgPlacement?: number | null;
  top4Rate?: number | null;
  topRate?: number | null;
  placementDelta?: number | null;
}

export interface CompHexStat {
  hexId: number | string;
  name: string;
  icon?: string | null;
  level?: number | null;
  sampleCount?: number | null;
  playRate?: number | null;
  avgPlacement?: number | null;
  top4Rate?: number | null;
  topRate?: number | null;
  rounds?: string[];
  roundStats?: RoundStat[];
  tier?: string | null;
  placementDelta?: number | null;
}

export interface CompHexesPiece {
  compId?: string;
  hexes: CompHexStat[];
}

export interface CompEquipStat {
  equipId: number | string;
  name: string;
  picture?: string | null;
  type?: string;
  sampleCount?: number | null;
  playRate?: number | null;
  avgPlacement?: number | null;
  top4Rate?: number | null;
  topRate?: number | null;
}

export interface CompEquipsPiece {
  compId?: string;
  equips: CompEquipStat[];
}

export interface BattleBuildHero {
  heroId: number | string;
  heroBaseId?: number | string;
  heroStarNum?: number | null;
  heroType?: number;
  position?: string;
}

export interface BattleBuild {
  id: string;
  gameVersion?: string;
  peopleNum?: number;
  sampleCount?: number | null;
  winRate?: number | null;
  avgPlacement?: number | null;
  topRate?: number | null;
  top4Rate?: number | null;
  buildKey?: string;
  heroes?: BattleBuildHero[];
  rank?: number;
  updatedAt?: string;
}

export interface BattleBuildGroup {
  peopleNum: number;
  playRate?: number | null;
  builds?: BattleBuild[];
}

export interface TrendPoint {
  date: string;
  playRate?: number | null;
  avgPlacement?: number | null;
  top4Rate?: number | null;
  topRate?: number | null;
  sampleCount?: number | null;
}

export interface CompTrendPiece {
  compId?: string;
  trend: TrendPoint[];
}

export type PieceKind = "heroes" | "hexes" | "equips" | "battle-builds" | "trend";

export type StatsKind = "hero" | "equip" | "hex" | "trait";

export interface RecommendedEquip {
  equipId: number | string;
  name: string;
  picture?: string | null;
  sampleCount?: number | null;
  playRate?: number | null;
}

export interface RecommendedHero {
  heroId: number | string;
  name: string;
  picture?: string | null;
  sampleCount?: number | null;
}

export interface HeroStatsRow {
  heroId: number | string;
  name: string;
  picture?: string | null;
  price?: number;
  heroType?: number;
  sampleCount?: number | null;
  playRate?: number | null;
  avgPlacement?: number | null;
  top4Rate?: number | null;
  topRate?: number | null;
  threeStarRate?: number | null;
  threeStarPlacement?: number | null;
  recommendedEquips?: RecommendedEquip[];
}

export interface EquipStatsRow {
  equipId: number | string;
  name: string;
  picture?: string | null;
  sampleCount?: number | null;
  playRate?: number | null;
  avgPlacement?: number | null;
  top4Rate?: number | null;
  topRate?: number | null;
  recommendedHeroes?: RecommendedHero[];
}

export interface HexCompHeroRow {
  heroId: string;
  name: string;
  price?: number;
  isCarry?: boolean;
  isCore?: boolean;
}

export interface HexCompRow {
  compId: string;
  name: string;
  sampleCount: number;
  avgPlacement?: number | null;
  top4Rate?: number | null;
  heroes: HexCompHeroRow[];
}

export interface HexStatsRow {
  hexId: number | string;
  name: string;
  augmentId?: string;
  rarity?: number;
  icon?: string | null;
  sampleCount?: number | null;
  playRate?: number | null;
  avgPlacement?: number | null;
  top4Rate?: number | null;
  topRate?: number | null;
  rounds?: string[];
  roundStats?: RoundStat[];
}

export interface TraitTierStatsRow {
  traitTierId: number | string;
  sampleCount?: number | null;
  playRate?: number | null;
  avgPlacement?: number | null;
  top4Rate?: number | null;
  topRate?: number | null;
}

export interface TraitStatsRow {
  traitTierId?: number | string;
  traitId: number | string;
  name: string;
  picture?: string | null;
  sampleCount?: number | null;
  playRate?: number | null;
  avgPlacement?: number | null;
  top4Rate?: number | null;
  topRate?: number | null;
  tiers?: TraitTierStatsRow[];
}

export interface StatsRowMap {
  hero: HeroStatsRow;
  equip: EquipStatsRow;
  hex: HexStatsRow;
  trait: TraitStatsRow;
}

/** 腾讯官方赛季资料（chess.js / equip.js / trait.js / hex.js 中的一行）。 */
export interface OfficialSeasonEntry {
  id: string;
  name: string;
  picture?: string;
  icon?: string;
  price?: number;
  skillName?: string;
  skillDesc?: string;
  skillIcon?: string;
  picture_little?: string;
  [key: string]: unknown;
}

export interface OfficialSeason {
  mode: string;
  season: string;
  channel: string;
  officialVersion: string;
  seasonName: string;
  /** 当前模式当前赛季最早版本的起始日期（YYYY-MM-DD），用于旧赛季视频门禁。 */
  seasonStartAt?: string;
  /** 版本文档里其它赛季的主题名，用于拒绝旧赛季内容。 */
  oldSeasonNames?: string[];
  heroes: Record<string, OfficialSeasonEntry>;
  equips: Record<string, OfficialSeasonEntry>;
  traits: Record<string, OfficialSeasonEntry>;
  hexes: Record<string, OfficialSeasonEntry>;
}

export interface OfficialLineupUnit {
  idInLineup?: number;
  chess_type?: string;
  equipment_id?: string;
  hero_id: string;
  is_carry_hero?: boolean;
  location?: string;
  numStar?: number;
}

export interface OfficialLineupHexBuff {
  recomm?: string;
  replace?: string;
}

export interface OfficialLineupDetail {
  line_name?: string;
  line_tag?: string;
  line_feature?: string;
  early_info?: string;
  d_time?: string;
  location_info?: string;
  enemy_info?: string;
  hex_info?: string;
  hexbuff?: OfficialLineupHexBuff;
  equipment_info?: string;
  equipment_order?: string;
  levelMap?: Record<string, OfficialLineupUnit[]>;
  hero_location?: OfficialLineupUnit[];
  y21_early_heros?: OfficialLineupUnit[];
  y21_metaphase_heros?: OfficialLineupUnit[];
  carry_hero_equip_replace?: { main?: string; backup?: string };
  task_info?: string;
  task_list?: { task_id?: number; chess_id?: string }[];
  card_list?: { recomm?: unknown[]; backup?: unknown[] };
  card_list_info?: string;
  hero_replace?: { hero_id?: string; replace_heros?: string }[];
  shareCode?: string;
  contact?: { id?: string; name?: string; type?: string; num?: number | null }[];
  [key: string]: unknown;
}

export interface OfficialLineup {
  id: string;
  name: string;
  author?: string;
  rel_time?: string;
  like?: string | number | null;
  mode_type?: string;
  channel?: string;
  quality?: string;
  shareCode: string;
  detail: OfficialLineupDetail;
}

/** 检索器条件目标（CLI 里由名称解析为 ID；界面直接使用下拉项）。 */
export interface ExplorerTarget {
  id: string;
  name: string;
}

/** dataj 检索器规则（与 CLI explorer 一致）。 */
export interface ExplorerRule {
  type: "hero" | "equip" | "trait" | "hex";
  targetId: string;
  targetName: string;
  starCount: string;
  equipCount: string;
  hexRound: string;
  equipCarry: string;
  nameMatch: boolean;
  enable: boolean;
  exclude: boolean;
}

export interface ExplorerOverview {
  battleCount?: number | null;
  avgPlacement?: number | null;
  top4Rate?: number | null;
  topRate?: number | null;
}

export interface ExplorerSelection {
  heroes: ExplorerTarget[];
  equips: ExplorerTarget[];
  traits: ExplorerTarget[];
  hexes: ExplorerTarget[];
}

export interface ExplorerResult {
  setId: number;
  gameVersion: string;
  overview: ExplorerOverview | null;
  comps: CompSummary[];
}

/** 腾讯官方公告列表条目。 */
export interface OfficialNewsItem {
  id: string;
  title: string;
  author?: string;
  created?: string;
  publishTime?: string;
}

export interface OfficialNewsResult {
  total?: number;
  start: number;
  limit: number;
  items: OfficialNewsItem[];
}

export interface OfficialNewsDetail {
  id: string;
  title: string;
  author?: string;
  created?: string;
  publishTime?: string;
  html: string;
  text: string;
}

export type ChangeCategory = "hero" | "equip" | "trait" | "augment" | "mechanic";
export type ChangeKind = "added" | "removed" | "adjusted";
export type ChangeDirection = "buff" | "nerf" | "mixed" | "unknown";

export interface VersionChange {
  label: string;
  old: string;
  new: string;
  text: string;
}

export interface VersionChangeSource {
  kind: "announcement" | "versionData";
  announcementId?: string;
  title?: string;
  version?: string;
  versionLabel?: string;
  date?: string;
  file?: string;
  url?: string;
}

export interface VersionChangeItem {
  id: string;
  category: ChangeCategory;
  change: ChangeKind;
  name: string;
  changes: VersionChange[];
  detail: string;
  direction: ChangeDirection;
  confidence: "confirmed" | "pending";
  numeric: boolean;
  unnamed?: boolean;
  /** 官方版本数据行自带的图片地址（头像/装备/羁绊/海克斯图标）。 */
  picture?: string;
  /** 英雄费用（六边形描边用）。 */
  price?: number;
  sources: VersionChangeSource[];
}

export interface VersionAnnouncement {
  id: string;
  title: string;
  label: string;
  date?: string;
}

export interface VersionInfo {
  version: string;
  season: string;
  seasonName: string;
  startDate: string;
  announcement: VersionAnnouncement | null;
}

export interface VersionChangesResult {
  from: VersionInfo;
  to: VersionInfo;
  items: VersionChangeItem[];
  warnings: string[];
  notes: string[];
}
