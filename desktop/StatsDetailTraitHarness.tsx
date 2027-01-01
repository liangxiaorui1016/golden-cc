import { mount, View } from "nsh";
import { StatsDetail } from "./src/components/StatsDetail";
import type { OfficialSeason, OfficialSeasonEntry, TraitStatsRow } from "./src/data/types";

const PICTURE = "https://game.gtimg.cn/images/lol/act/jkzlk/mode19s20/trait/s19_trait_icon_kda.png";
const ICON_DARK = "https://game.gtimg.cn/images/lol/act/jkzlk/mode19s20/trait/s19_trait_icon_kda_dark.png";
const DESC =
  "【K/DA】弈子会基于其总星级发布新歌。在战斗开始时以及8秒后，【K/DA】弈子从每首歌中获得强化。  (3)《POP/STARS》：施放技能所消耗的法力值降低8%。 (5)《DRUMGODUM》：8%【生命上限】护盾值，持续8秒。 (7)《VILLAIN》：在8秒内衰减的45%【攻击速度】攻击速度。 (10)《I'LLSHOWYOU》：之前的所有效果提升25%。 (13)《登场(WATCHME)》：晕眩所有敌人0.8秒。 (15)《燃(FIRESTARTER)》：敌人在8秒内受到相当于8%最大生命值的魔法伤害。";
const TIERS: [string, string, string][] = [
  ["1", "3", "1"],
  ["2", "5", "2"],
  ["3", "7", "2"],
  ["4", "10", "2"],
  ["5", "13", "2"],
  ["6", "15", "3"],
];

function traitEntry(level: string, threshold: string, color: string): OfficialSeasonEntry {
  return {
    id: String(85630100 + Number(level)),
    checkId: "507",
    name: "K/DA",
    level,
    maxLevel: "6",
    num: threshold,
    numList: "3|5|7|10|13|15",
    color,
    picture: PICTURE,
    icon_dark: ICON_DARK,
    prefix: DESC,
    desc: DESC,
    realDesc: DESC,
    desc2: DESC,
  };
}

const traits: Record<string, OfficialSeasonEntry> = {};
for (const [level, threshold, color] of TIERS) {
  const entry = traitEntry(level, threshold, color);
  traits[entry.id] = entry;
}

const season: OfficialSeason = {
  mode: "19",
  season: "S20",
  channel: "11",
  officialVersion: "19.19.4",
  seasonName: "棱彩音乐盛典",
  heroes: {},
  equips: {},
  traits,
  hexes: {},
};

const row: TraitStatsRow = {
  traitTierId: 85630101,
  traitId: "507",
  name: "K/DA",
  picture: PICTURE,
  sampleCount: 18240,
  playRate: 4.21,
  avgPlacement: 4.32,
  top4Rate: 54.86,
  topRate: 14.02,
};

mount(() => (
  <View class="flex-1 bg-background">
    <StatsDetail kind="trait" row={row} season={season} onBack={() => {}} />
  </View>
));
