import { mount, View } from "nsh";
import { StatsDetail } from "./src/components/StatsDetail";
import type { HexStatsRow, OfficialSeason } from "./src/data/types";

const heroPic = (name: string) =>
  `https://game.gtimg.cn/images/lol/act/jkzlk/mode19s20/hero/${name}.png`;

const season: OfficialSeason = {
  mode: "19",
  season: "S20",
  channel: "11",
  officialVersion: "19.19.4",
  seasonName: "棱彩音乐盛典",
  heroes: {
    "13558": { id: "13558", name: "奎桑提", price: 3, picture: heroPic("s19_head_ksante") },
    "12567": { id: "12567", name: "萨勒芬妮", price: 2, picture: heroPic("s19_head_seraphine") },
    "12563": { id: "12563", name: "烈娜塔·戈拉斯克", price: 2, picture: heroPic("s19_head_renata") },
  },
  equips: {},
  traits: {},
  hexes: {
    "3137": {
      id: "3137",
      name: "金蛋",
      level: "3",
      icon: "https://game.gtimg.cn/images/lol/act/jkzlk/gamedata/hex/thegoldenegg3.png",
      desc: "获得1个大金蛋，需要11个回合来孵化，在孵化时提供大量战利品。赢下玩家对战回合后会使孵化倒计时加快1个额外的回合。",
    },
  },
};

const row: HexStatsRow = {
  hexId: 3137,
  name: "金蛋",
  icon: "https://game.gtimg.cn/images/lol/act/jkzlk/gamedata/hex/thegoldenegg3.png",
  sampleCount: 269,
  playRate: 0.01,
  avgPlacement: 3.07,
  top4Rate: 71.75,
  topRate: 32.34,
  rounds: ["4-2"],
  roundStats: [
    { round: 2, roundLabel: "4-2", sampleCount: 267, playRate: 0.01, avgPlacement: 3.08, top4Rate: 71.54, topRate: 31.84 },
  ],
};

mount(() => (
  <View class="flex-1 bg-background">
    <StatsDetail kind="hex" row={row} season={season} hexInfoId="3137" onBack={() => {}} />
  </View>
));
