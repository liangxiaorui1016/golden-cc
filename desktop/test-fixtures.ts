/** 测试夹具：dataj 与腾讯官方源的真实形状（含 tier:null、图片字段、SSR initialRows、官方阵容明细）。 */

export const DATAJ = "https://www.dataj.cc/api/web";
export const DATAJ_SITE = "https://www.dataj.cc";
export const GTIMG_JS = "https://game.gtimg.cn/images/lol/act/jkzlk/js";
export const LINEUP_URL = "https://game.gtimg.cn/images/lol/act/jkzlkauto/json/lineupJson/m20/11/19/lineup_detail_total.json";

const heroPic = (name: string) => `https://game.gtimg.cn/images/lol/act/jkzlk/mode19s20/hero/${name}.png`;
const equipPic = (name: string) => `https://game.gtimg.cn/images/lol/act/jkzlk/gamedata/equip/${name}.png`;
const hexPic = (name: string) => `https://game.gtimg.cn/images/lol/act/jkzlk/gamedata/hex/${name}.png`;

const sona = { id: "2631", heroId: "7553", heroName: "娑娜", heroType: 0, isCarry: true, isSubCarry: false, isCore: true, price: 5, heroStarNum: null };
const garen = { id: "2632", heroId: "5563", heroName: "盖伦", heroType: 0, isCarry: false, isSubCarry: false, isCore: true, price: 4, heroStarNum: 2 };
const rell = { id: "2419", heroId: "2563", heroName: "蕾欧娜", heroType: 0, isCarry: true, isSubCarry: false, isCore: true, price: 2, heroStarNum: 3 };

export const compS = {
  compId: "150",
  name: "琴女17",
  heroes: [sona, garen],
  traits: [{ id: "85760102", name: "爵士乐" }],
  equips: [{ heroId: "7553", equipId: "2022", compHeroId: "2631" }],
  conditions: [],
  top4Rate: 60.7,
  topRate: 42.27,
  pickRate: 0.26,
  avgPlacement: 3.7,
  sampleCount: 4471,
  tier: "S",
  dataMode: "stats",
};

export const compA = {
  compId: "126",
  name: "6护卫",
  heroes: [rell],
  traits: [{ id: "84770103", name: "护卫" }],
  equips: [{ heroId: "2563", equipId: "2010", compHeroId: "2419" }],
  conditions: [],
  top4Rate: 57.94,
  topRate: 11.54,
  pickRate: 1.03,
  avgPlacement: 4.15,
  sampleCount: 17707,
  tier: "A",
  dataMode: "stats",
};

export const compNull = {
  compId: "777",
  name: "未定级样本",
  heroes: [sona],
  traits: [{ id: "85760102", name: "爵士乐" }],
  equips: [],
  conditions: [],
  top4Rate: 51.2,
  topRate: 8.3,
  pickRate: 0.12,
  avgPlacement: 4.49,
  sampleCount: 96,
  tier: null,
  dataMode: "stats",
};

export const detailS = {
  ...compS,
  gameCode: "【阵容码】#琴女17#TEST",
  desc: "测试阵容说明",
  placementDistribution: [
    { ranking: 1, count: 1890 },
    { ranking: 2, count: 363 },
    { ranking: 3, count: 229 },
    { ranking: 4, count: 232 },
    { ranking: 5, count: 206 },
    { ranking: 6, count: 302 },
    { ranking: 7, count: 514 },
    { ranking: 8, count: 735 },
  ],
  heroes: [{ ...sona, position: "4,7" }, { ...garen, position: "1,2" }],
};

export const detailA = {
  ...compA,
  gameCode: "【阵容码】#6护卫#TEST",
  desc: null,
  placementDistribution: [{ ranking: 1, count: 10 }, { ranking: 8, count: 90 }],
  heroes: [{ ...rell, position: "2,4" }],
};

export const detailNull = {
  ...compNull,
  gameCode: null,
  desc: null,
  placementDistribution: [],
  heroes: [{ ...sona, position: "3,5" }],
};

export const compHeroStats = {
  compId: "150",
  heroes: [
    {
      ...sona,
      position: "4,7",
      sampleCount: 3268,
      playRate: 73.09,
      avgPlacement: 3.44,
      top4Rate: 64.63,
      topRate: 45.99,
      starBreakdown: [{ starLevel: 1, sampleCount: 1216, playRate: 37.21, avgPlacement: 5.44 }],
      equipCountBreakdown: [{ equipCount: 2, sampleCount: 100, playRate: 2.2, avgPlacement: 3.2 }],
    },
    { ...garen, position: "1,2", sampleCount: 1500, playRate: 34.1, avgPlacement: 3.9, top4Rate: 58.1, topRate: 20.2 },
  ],
};

export const compHexes = {
  compId: "150",
  hexes: [
    {
      hexId: 3008,
      name: "升级咯！",
      icon: hexPic("levelup3"),
      level: 3,
      sampleCount: 1123,
      playRate: 25.12,
      avgPlacement: 3.74,
      top4Rate: 61.44,
      topRate: 40.61,
      rounds: ["2-1"],
      roundStats: [{ round: 0, roundLabel: "2-1", sampleCount: 1123, avgPlacement: 3.74 }],
      tier: "S",
      placementDelta: 0.05,
    },
  ],
};

export const compEquips = {
  compId: "150",
  equips: [
    {
      equipId: 2022,
      name: "蓝霸符",
      picture: equipPic("2222"),
      type: "成型装备",
      sampleCount: 2675,
      playRate: 59.83,
      avgPlacement: 3.53,
      top4Rate: 63.4,
      topRate: 45.35,
    },
  ],
};

export const compBuilds = [
  {
    peopleNum: 4,
    playRate: null,
    builds: [
      {
        id: "b1",
        gameVersion: "19.2d",
        peopleNum: 4,
        sampleCount: 103,
        winRate: 79.61,
        avgPlacement: null,
        topRate: null,
        top4Rate: null,
        buildKey: "17553|15563",
        heroes: [
          { heroId: 17553, heroBaseId: 7553, heroStarNum: 1, heroType: 0, position: "4,7" },
          { heroId: 15563, heroBaseId: 5563, heroStarNum: 2, heroType: 0, position: "1,2" },
        ],
        rank: 1,
        updatedAt: "2026-12-29T21:25:44.802Z",
      },
    ],
  },
];

export const compTrend = {
  compId: "150",
  trend: [
    { date: "2026-12-28", playRate: 0.27, avgPlacement: 3.56, top4Rate: 63.36, topRate: 43.94, sampleCount: 726 },
    { date: "2026-12-29", playRate: 0.29, avgPlacement: 3.56, top4Rate: 63.64, topRate: 42.76, sampleCount: 704 },
  ],
};

export const heroRows = [
  {
    heroId: 7553,
    name: "娑娜",
    picture: heroPic("s19_head_sona"),
    price: 5,
    heroType: 0,
    sampleCount: 55045,
    playRate: 3.21,
    avgPlacement: 3.39,
    top4Rate: 62.73,
    topRate: 22.84,
    threeStarRate: 0.43,
    threeStarPlacement: 2.78,
    recommendedEquips: [{ equipId: 2022, name: "蓝霸符", picture: equipPic("2222"), sampleCount: 2460, playRate: 11.57 }],
  },
  {
    heroId: 2563,
    name: "蕾欧娜",
    picture: heroPic("s19_head_leona"),
    price: 2,
    sampleCount: 48000,
    playRate: 2.9,
    avgPlacement: 4.39,
    top4Rate: 52.73,
    topRate: 12.84,
    recommendedEquips: [{ equipId: 2010, name: "鬼索的狂暴之刃", picture: equipPic("2010"), sampleCount: 1400, playRate: 6.62 }],
  },
  {
    heroId: 5563,
    name: "盖伦",
    picture: heroPic("s19_head_garen"),
    price: 4,
    sampleCount: 40000,
    playRate: 2.3,
    avgPlacement: 4.2,
    top4Rate: 55.0,
    topRate: 14.0,
    recommendedEquips: [],
  },
];

export const equipRows = [
  {
    equipId: 2022,
    name: "蓝霸符",
    picture: equipPic("2222"),
    sampleCount: 100231,
    playRate: 5.06,
    avgPlacement: 4.46,
    top4Rate: 50.52,
    topRate: 12.85,
    recommendedHeroes: [{ heroId: 7553, name: "娑娜", picture: heroPic("s19_head_sona"), sampleCount: 25310 }],
  },
  {
    equipId: 2010,
    name: "鬼索的狂暴之刃",
    picture: equipPic("2010"),
    sampleCount: 90000,
    playRate: 4.6,
    avgPlacement: 4.2,
    top4Rate: 54.1,
    topRate: 14.2,
    recommendedHeroes: [{ heroId: 2563, name: "蕾欧娜", picture: heroPic("s19_head_leona"), sampleCount: 9915 }],
  },
];

export const hexRows = [
  {
    hexId: 3008,
    name: "升级咯！",
    icon: hexPic("levelup3"),
    sampleCount: 9720,
    playRate: 0.57,
    avgPlacement: 4.89,
    top4Rate: 41.9,
    topRate: 10.45,
    rounds: ["3-2", "4-2"],
    roundStats: [
      { round: 1, roundLabel: "3-2", sampleCount: 4020, playRate: 0.24, avgPlacement: 4.8, top4Rate: 44.1, topRate: 11.2 },
      { round: 2, roundLabel: "4-2", sampleCount: 5700, playRate: 0.33, avgPlacement: 4.89, top4Rate: 41.9, topRate: 10.45 },
    ],
  },
  {
    hexId: 20629,
    name: "杖之工匠",
    icon: hexPic("rodsmith2"),
    sampleCount: 8000,
    playRate: 0.44,
    avgPlacement: 4.1,
    top4Rate: 55.9,
    topRate: 15.45,
    rounds: ["2-1"],
    roundStats: [],
  },
];

export const traitRows = [
  {
    traitTierId: 85970101,
    traitId: "364",
    name: "爵士乐",
    picture: "https://game.gtimg.cn/images/lol/act/jkzlk/mode19s20/trait/s19_trait_icon_frontman.png",
    sampleCount: 64986,
    playRate: 3.79,
    avgPlacement: 4.59,
    top4Rate: 47.06,
    topRate: 14.01,
  },
  {
    traitTierId: 85970102,
    traitId: "365",
    name: "护卫",
    picture: "https://game.gtimg.cn/images/lol/act/jkzlk/mode19s20/trait/s19_trait_icon_frontman.png",
    sampleCount: 60000,
    playRate: 3.3,
    avgPlacement: 4.3,
    top4Rate: 52.1,
    topRate: 12.0,
  },
  {
    traitTierId: 85630101,
    traitId: "507",
    name: "K/DA",
    picture: "https://game.gtimg.cn/images/lol/act/jkzlk/mode19s20/trait/s19_trait_icon_frontman.png",
    sampleCount: 26935,
    playRate: 1.38,
    avgPlacement: 4.7,
    top4Rate: 46.29,
    topRate: 10.01,
  },
  {
    traitTierId: 85630102,
    traitId: "507",
    name: "K/DA",
    picture: "https://game.gtimg.cn/images/lol/act/jkzlk/mode19s20/trait/s19_trait_icon_frontman.png",
    sampleCount: 8813,
    playRate: 0.45,
    avgPlacement: 3,
    top4Rate: 81.3,
    topRate: 21.65,
  },
  {
    traitTierId: 85630103,
    traitId: "507",
    name: "K/DA",
    picture: "https://game.gtimg.cn/images/lol/act/jkzlk/mode19s20/trait/s19_trait_icon_frontman.png",
    sampleCount: 1814,
    playRate: 0.09,
    avgPlacement: 2.74,
    top4Rate: 85.06,
    topRate: 25.91,
  },
];

function ssr(rows: unknown[]): string {
  const payload = JSON.stringify({ initialRows: rows });
  return `<html><body><script>self.__next_f.push(${JSON.stringify([1, payload])})</script></body></html>`;
}

const lineup1Detail = {
  line_name: "爵士拼多多-金克丝",
  line_tag: "2",
  line_feature: "5",
  early_info: "2 到 3 阶段有什么用什么，尽量用物理射手过渡。",
  d_time: "4-1 上 8 大 D，经济差则 4-2 启动。",
  location_info: "主 C 与对方 C 位同侧。",
  enemy_info: "注意刺客与战士切入。",
  hex_info: "优先一个大经验或金币海克斯。",
  hexbuff: { recomm: "20629,3008", replace: "3158" },
  equipment_info: "优先金克丝装备，前排做板甲。",
  equipment_order: "1002,1007",
  levelMap: {
    "4": [],
    "5": [],
    "6": [
      { idInLineup: 176, chess_type: "hero", equipment_id: "", hero_id: "11550", is_carry_hero: false, location: "1,2" },
    ],
    "7": [],
    "8": [
      { idInLineup: 181, chess_type: "hero", equipment_id: "", hero_id: "13557", is_carry_hero: false, location: "1,2" },
    ],
    "9": [
      { idInLineup: 189, chess_type: "hero", equipment_id: "2022", hero_id: "11550", is_carry_hero: true, location: "4,7" },
      { idInLineup: 190, chess_type: "hero", equipment_id: "", hero_id: "12550", is_carry_hero: false, location: "1,2" },
    ],
  },
  hero_location: [],
  shareCode: "3oIYfN",
};

const lineup2Detail = {
  line_name: "护卫过渡",
  line_tag: "1",
  early_info: "前期用护卫稳住血量。",
  d_time: "6 级小 D 找二星，随后上 8。",
  location_info: "坦克前置，C 位后置。",
  enemy_info: "避开大范围 AOE。",
  hex_info: "拿一个战力海克斯。",
  hexbuff: { recomm: "3158", replace: "" },
  equipment_info: "优先做前排装备。",
  levelMap: {
    "4": [],
    "5": [],
    "6": [
      { idInLineup: 191, chess_type: "hero", equipment_id: "", hero_id: "12550", is_carry_hero: false, location: "1,3" },
    ],
    "7": [],
    "8": [],
    "9": [],
  },
  hero_location: [],
  shareCode: "Ab12Cd",
};

const lineups = [
  {
    id: "5013",
    author: "80",
    rel_time: "2026-12-01 15:23:42",
    like: "12",
    mode_type: "1",
    channel: "11",
    detail: JSON.stringify(lineup1Detail),
  },
  {
    id: "5014",
    author: "测试作者",
    rel_time: "2026-12-02 10:00:00",
    like: "3",
    mode_type: "1",
    channel: "11",
    detail: JSON.stringify(lineup2Detail),
  },
];

const basicConfig = `var mode = '19'; var season = 'S20'; var channel = '11';
var lineup_urls = {
  'Mode19_S20':\`${LINEUP_URL}\`,
};`;

const versionConfig = JSON.stringify([
  {
    mode: "19",
    version: "19.19.4",
    season: "S20",
    name: "棱彩音乐盛典",
    version_start_time: "2026-12-03",
    is_newest_version: "1",
    herourl: "/19/19.19.4-S20/chess.js",
    equipurl: "/19/19.19.4-S20/equip.js",
    traiturl: "/19/19.19.4-S20/trait.js",
    hexurl: "/19/19.19.4-S20/hex.js",
  },
  {
    mode: "18",
    version: "18.18.7",
    season: "S19",
    name: "自然之力",
    version_start_time: "2026-11-18",
    is_newest_version: "0",
  },
]);

const seasonPayload = {
  version: "19.19.4",
  season: "S20",
  data: {
    17553: { id: "17553", name: "娑娜", picture: heroPic("s19_head_sona"), price: "5" },
    12563: { id: "12563", name: "蕾欧娜", picture: heroPic("s19_head_leona"), price: "2" },
    15563: { id: "15563", name: "盖伦", picture: heroPic("s19_head_garen"), price: "4" },
    11550: {
      id: "11550",
      name: "伊莉丝",
      picture: heroPic("s19_head_elise"),
      price: "1",
      class: "364",
      species: "513",
    },
    13557: { id: "13557", name: "金克丝", picture: heroPic("s19_head_jinx"), price: "3" },
    12550: { id: "12550", name: "纳尔", picture: heroPic("s19_head_gnar"), price: "2" },
  },
};

const equipPayload = {
  version: "19.19.4",
  season: "S20",
  data: {
    2022: {
      id: "2022",
      name: "蓝霸符",
      picture: equipPic("2222"),
      type: "成型装备",
      basicDesc: "+50 法力值",
      desc: "携带者施放技能后回复 20 法力值。",
      synthesis1: "1004",
      synthesis2: "1004",
    },
    2010: {
      id: "2010",
      name: "鬼索的狂暴之刃",
      picture: equipPic("2010"),
      type: "成型装备",
      basicDesc: "+10% 攻击速度",
      desc: "每次攻击提高 5% 攻击速度。",
      synthesis1: "1002",
      synthesis2: "1002",
    },
    1004: {
      id: "1004",
      name: "女神之泪",
      picture: equipPic("1004"),
      type: "基础装备",
      basicDesc: "+15 法力值",
      desc: "",
    },
    1002: {
      id: "1002",
      name: "反曲之弓",
      picture: equipPic("1002"),
      type: "基础装备",
      basicDesc: "+10% 攻击速度",
      desc: "",
    },
  },
};

const traitPayload = {
  version: "19.19.4",
  season: "S20",
  data: {
    85760102: {
      id: 85760102,
      checkId: "364",
      name: "爵士乐",
      level: 2,
      num: "3",
      numList: "2|3|4",
      picture: "https://game.gtimg.cn/images/lol/act/jkzlk/mode19s20/trait/s19_trait_icon_frontman.png",
      prefix: "每拥有 1 个激活羁绊，队伍获得额外生命与伤害加成。",
      realDesc: "(3)获得 1.5% 生命与伤害加成。",
    },
    84770103: {
      id: 84770103,
      checkId: "365",
      name: "护卫",
      level: 3,
      num: "6",
      numList: "2|4|6",
      picture: "https://game.gtimg.cn/images/lol/act/jkzlk/mode19s20/trait/s19_trait_icon_frontman.png",
      prefix: "护卫获得护甲和魔法抗性。",
      realDesc: "(6)获得 100 护甲和魔法抗性。",
    },
    85630101: {
      id: 85630101,
      checkId: "507",
      name: "K/DA",
      level: 1,
      num: "3",
      numList: "3|5|7",
      picture: "https://game.gtimg.cn/images/lol/act/jkzlk/mode19s20/trait/s19_trait_icon_frontman.png",
      prefix: "【K/DA】弈子会基于其总星级发布新歌。  (3)施放技能所消耗的法力值降低8%。 (5)8%【生命上限】护盾值，持续8秒。 (7)在8秒内衰减的45%【攻击速度】。",
      realDesc: "【K/DA】弈子会基于其总星级发布新歌。  (3)施放技能所消耗的法力值降低8%。 (5)8%【生命上限】护盾值，持续8秒。 (7)在8秒内衰减的45%【攻击速度】。",
      desc2: "【K/DA】弈子会基于其总星级发布新歌。  (3)施放技能所消耗的法力值降低8%。 (5)8%【生命上限】护盾值，持续8秒。 (7)在8秒内衰减的45%【攻击速度】。",
    },
    85630102: {
      id: 85630102,
      checkId: "507",
      name: "K/DA",
      level: 2,
      num: "5",
      numList: "3|5|7",
      picture: "https://game.gtimg.cn/images/lol/act/jkzlk/mode19s20/trait/s19_trait_icon_frontman.png",
      prefix: "【K/DA】弈子会基于其总星级发布新歌。  (3)施放技能所消耗的法力值降低8%。 (5)8%【生命上限】护盾值，持续8秒。 (7)在8秒内衰减的45%【攻击速度】。",
      realDesc: "",
      desc2: "【K/DA】弈子会基于其总星级发布新歌。  (3)施放技能所消耗的法力值降低8%。 (5)8%【生命上限】护盾值，持续8秒。 (7)在8秒内衰减的45%【攻击速度】。",
    },
    85630103: {
      id: 85630103,
      checkId: "507",
      name: "K/DA",
      level: 3,
      num: "7",
      numList: "3|5|7",
      picture: "https://game.gtimg.cn/images/lol/act/jkzlk/mode19s20/trait/s19_trait_icon_frontman.png",
      prefix: "【K/DA】弈子会基于其总星级发布新歌。  (3)施放技能所消耗的法力值降低8%。 (5)8%【生命上限】护盾值，持续8秒。 (7)在8秒内衰减的45%【攻击速度】。",
      realDesc: "",
      desc2: "【K/DA】弈子会基于其总星级发布新歌。  (3)施放技能所消耗的法力值降低8%。 (5)8%【生命上限】护盾值，持续8秒。 (7)在8秒内衰减的45%【攻击速度】。",
    },
  },
};

const hexPayload = {
  version: "19.19.4",
  season: "S20",
  data: {
    3008: {
      id: "3008",
      name: "升级咯！",
      icon: hexPic("levelup3"),
      level: "3",
      desc: "即刻获得 8 经验值，购买经验时额外获得 2 经验值。",
    },
    20629: {
      id: "20629",
      name: "杖之工匠",
      icon: hexPic("rodsmith2"),
      level: "2",
      desc: "获得一件随机法术装备。",
    },
    3158: {
      id: "3158",
      name: "耐心学习",
      icon: hexPic("learningfromexperience2"),
      level: "2",
      desc: "每回合获得额外经验。",
    },
  },
};

export const newsItems = [
  {
    iDocID: "5258702461095106342",
    sTitle: "《金铲铲之战》19.2d版本 12月24日更新公告",
    sAuthor: "金铲铲之战",
    sCreated: "2026-12-23 10:00:00",
    sIdxTime: "2026-12-23 10:00:00",
  },
  {
    iDocID: "5258702461095106343",
    sTitle: "版本活动公告",
    sAuthor: "金铲铲之战",
    sCreated: "2026-12-20 10:00:00",
    sIdxTime: "2026-12-20 10:00:00",
  },
];

export const newsList = { status: 0, data: { total: 2, items: newsItems } };

export const newsDetail = {
  status: 0,
  data: [
    {
      iDocID: "5258702461095106342",
      sTitle: "《金铲铲之战》19.2d版本 12月24日更新公告",
      sAuthor: "金铲铲之战",
      sCreated: "2026-12-23 10:00:00",
      sIdxTime: "2026-12-23 10:00:00",
      sContent: "<p>亲爱的弈士：</p><p>本次更新调整了部分羁绊与英雄强度。</p><br/><p>· 修复了若干已知问题。</p>",
    },
  ],
};

export const explorerData = {
  overview: { battleCount: 1234, avgPlacement: 3.45, top4Rate: 61.2, topRate: 18.7 },
  comps: [compS],
  heroes: [],
  traits: [],
  equips: [],
  hexes: [],
  heroEquips: [],
  hero2Equips: [],
  hero3Equips: [],
};

const loginPng = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAusB9Wl2n0sAAAAASUVORK5CYII=";
const loginCard = {
  gameNickName: "测试玩家",
  areaName: "IOS一区",
  areaId: 1,
  level: 60,
  fullRankTitle: "钻石 I",
  rankUrl: heroPic("s19_head_sona"),
  intent: "qtpage://jgame/battle?scene=SCENE1",
  gameId: "jgame",
};
const loginBattles = [
  { battle_id: "b1", set_name: "测试赛季", game_match_type_name: "标准排位", end_time: 1797386581, specific_user_battle: { ranking: 1, lp_delta: "+12", piece_list: [{ hero_name: "娑娜", star_num: 2 }, { hero_name: "盖伦", star_num: 1 }] } },
  { battle_id: "b2", set_name: "测试赛季", game_match_type_name: "标准排位", end_time: 1797386500, specific_user_battle: { ranking: 3, lp_delta: "-8", piece_list: [{ hero_name: "娑娜", star_num: 1 }, { hero_name: "伊莉丝", star_num: 2 }] } },
  { battle_id: "b3", set_name: "测试赛季", game_match_type_name: "标准排位", end_time: 1797386400, specific_user_battle: { ranking: 5, lp_delta: "+3", piece_list: [{ hero_name: "盖伦", star_num: 2 }] } },
  { battle_id: "b4", set_name: "测试赛季", game_match_type_name: "标准排位", end_time: 1797386300, specific_user_battle: { ranking: 2, lp_delta: "+10", piece_list: [{ hero_name: "娑娜", star_num: 3 }] } },
  { battle_id: "b5", set_name: "测试赛季", game_match_type_name: "标准排位", end_time: 1797386200, specific_user_battle: { ranking: 4, lp_delta: "-4", piece_list: [{ hero_name: "伊莉丝", star_num: 1 }] } },
];
const loginNetwork = {
  "POST https://mlol.qt.qq.com/go/auth/get_sdk_ticket": { body: { result: 0, data: { ticket: "TICKET" } } },
  "GET https://open.weixin.qq.com/connect/sdk/qrconnect*": {
    body: { errcode: 0, uuid: "qr-uuid", appname: "掌上英雄联盟", qrcode: { qrcodebase64: loginPng } },
  },
  "GET https://long.open.weixin.qq.com/connect/l/qrconnect*": {
    body: 'window.wx_errcode=405;window.wx_code="CODE";',
  },
  "POST https://mlol.qt.qq.com/go/auth/login_by_wechat": {
    body: {
      result: 0,
      data: {
        login_info: {
          ct: "CT",
          wt: "WT",
          user_id: "UID-1",
          openid: "OPENID",
          access_token: "AT",
          refresh_ct_span: 0,
          refresh_wt_span: 0,
        },
      },
    },
  },
  "POST https://mlol.qt.qq.com/go/auth/get_web_ticket": { body: { result: 0, data: { wt: "WT2", refresh_wt_span: 0 } } },
  "POST https://mlol.qt.qq.com/go/mine/card/get_list": { body: { result: 0, data: { jgCard: loginCard } } },
  "POST https://mlol.qt.qq.com/go/jgame/get_basic_info": {
    body: {
      result: 0,
      data: {
        nickname: "测试玩家",
        area_name: "IOS一区",
        area_id: 1,
        icon_url: heroPic("s19_head_sona"),
        level: 60,
        tier: "钻石 I",
        achievements: [{ id: "a1", name: "成就", icon: heroPic("s19_head_garen") }],
      },
    },
  },
  "POST https://mlol.qt.qq.com/go/jgame/get_battle_stat_entry": {
    body: {
      result: 0,
      data: {
        stat_list: { total: 23, top1: 3, top4: 12 },
        game_rank: { full_rank_title: "钻石 I 76胜点", rank_url: loginCard.rankUrl, tier_rank_text: "12" },
        badge_list: [],
      },
    },
  },
  "POST https://mlol.qt.qq.com/go/jgame/get_battle_list": {
    body: { result: 0, data: { battle_list: loginBattles, next_baton: "", is_hide_battle: 0 } },
  },
};

export const network = {
  [`POST ${DATAJ}/explorer/query`]: { body: { code: 200, data: explorerData } },
  "GET https://apps.game.qq.com/cmc/cross*": { body: newsList },
  "GET https://apps.game.qq.com/cmc/complexDetail*": { body: newsDetail },
  [`GET ${DATAJ}/gamedata/gameVersion?setId=19`]: {
    body: {
      code: 200,
      data: [
        { gameVersion: "19.2d", startTime: "2026-12-24T01:00:00.000Z", battleCount: 137070 },
        { gameVersion: "19.2c", startTime: "2026-12-17T01:00:00.000Z", battleCount: 100000 },
      ],
    },
  },
  [`GET ${DATAJ}/comp/rank?setId=19&gameVersion=19.2d`]: {
    body: { code: 200, data: [compS, compA, compNull] },
  },
  [`GET ${DATAJ}/comp/150?setId=19&gameVersion=19.2d`]: { body: { code: 200, data: detailS } },
  [`GET ${DATAJ}/comp/126?setId=19&gameVersion=19.2d`]: { body: { code: 200, data: detailA } },
  [`GET ${DATAJ}/comp/777?setId=19&gameVersion=19.2d`]: { body: { code: 200, data: detailNull } },
  [`GET ${DATAJ}/comp/150/heroes?setId=19&gameVersion=19.2d`]: { body: { code: 200, data: compHeroStats } },
  [`GET ${DATAJ}/comp/150/hexes?setId=19&gameVersion=19.2d`]: { body: { code: 200, data: compHexes } },
  [`GET ${DATAJ}/comp/150/equips?setId=19&gameVersion=19.2d`]: { body: { code: 200, data: compEquips } },
  [`GET ${DATAJ}/comp/150/battle-builds?setId=19&gameVersion=19.2d`]: { body: { code: 200, data: compBuilds } },
  [`GET ${DATAJ}/comp/150/trend`]: { body: { code: 200, data: compTrend } },
  "GET https://jcc.qq.com/data-js/basicConfig.js": { body: basicConfig },
  "GET https://game.gtimg.cn/images/lol/act/jkzlk/js/config/versiondataconfig.js": { body: versionConfig },
  [`GET ${GTIMG_JS}/19/19.19.4-S20/chess.js`]: { body: seasonPayload },
  [`GET ${GTIMG_JS}/19/19.19.4-S20/equip.js`]: { body: equipPayload },
  [`GET ${GTIMG_JS}/19/19.19.4-S20/trait.js`]: { body: traitPayload },
  [`GET ${GTIMG_JS}/19/19.19.4-S20/hex.js`]: { body: hexPayload },
  [`GET ${LINEUP_URL}`]: { body: { lineup_list: lineups, time: "2026-12-29" } },
  [`GET ${DATAJ_SITE}/hero?setId=19&gameVersion=19.2d`]: { body: ssr(heroRows) },
  [`GET ${DATAJ_SITE}/equip?setId=19&gameVersion=19.2d`]: { body: ssr(equipRows) },
  [`GET ${DATAJ_SITE}/hex?setId=19&gameVersion=19.2d`]: { body: ssr(hexRows) },
  [`GET ${DATAJ_SITE}/trait?setId=19&gameVersion=19.2d`]: { body: ssr(traitRows) },
  ...loginNetwork,
};

export const openOptions = {
  network,
  width: 1280,
  height: 820,
  platform: "windows" as const,
};
