import { mount, View } from "nsh";
import { StatsDetail } from "./src/components/StatsDetail";
import type { OfficialSeason, OfficialSeasonEntry, TraitStatsRow } from "./src/data/types";

const PICTURE = "https://game.gtimg.cn/images/lol/act/jkzlk/mode19s20/trait/s19_trait_icon_producer.png";
const ICON_DARK = "https://game.gtimg.cn/images/lol/act/jkzlk/mode19s20/trait/s19_trait_icon_producer_dark.png";
const DESC =
  "在【娑娜】登场时，选择一支要客串的乐队，从而获得该乐队的特质/职业。  【娑娜】会将所有额外物理加成和攻击速度转化为法术加成。  当前客串：当前客串：K/DA当前客串：五杀乐队当前客串：真实伤害当前客串：离子火花当前客串：心之钢";

const trait: OfficialSeasonEntry = {
  id: "86060101",
  checkId: "527",
  name: "音乐总监",
  level: "1",
  maxLevel: "1",
  num: "1",
  numList: "1",
  color: "5",
  picture: PICTURE,
  icon_dark: ICON_DARK,
  prefix: DESC,
  desc: DESC,
  realDesc: DESC,
  desc2: DESC,
};

const season: OfficialSeason = {
  mode: "19",
  season: "S20",
  channel: "11",
  officialVersion: "19.19.4",
  seasonName: "棱彩音乐盛典",
  heroes: {
    "1": {
      id: "1",
      name: "娑娜",
      price: "5",
      class: "527",
      species: "527",
      picture: "https://game.gtimg.cn/images/lol/act/jkzlk/mode19s20/hero/s19_hero_sona.png",
    },
  },
  equips: {},
  traits: { [trait.id]: trait },
  hexes: {},
};

const row: TraitStatsRow = {
  traitTierId: 86060101,
  traitId: "527",
  name: "音乐总监",
  picture: PICTURE,
  sampleCount: 8050,
  playRate: 0.4,
  avgPlacement: 3.26,
  top4Rate: 69.4,
  topRate: 42.9,
};

mount(() => (
  <View class="flex-1 bg-background">
    <StatsDetail kind="trait" row={row} season={season} onBack={() => {}} />
  </View>
));
