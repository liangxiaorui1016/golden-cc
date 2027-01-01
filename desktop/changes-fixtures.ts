/** 版本变动测试夹具：两个官方版本的数据文件与对应更新公告。 */
import { GTIMG_JS, network, openOptions } from "./test-fixtures";

const heroPic = (name: string) => `https://game.gtimg.cn/images/lol/act/jkzlk/mode19s20/hero/${name}.png`;
const equipPic = (name: string) => `https://game.gtimg.cn/images/lol/act/jkzlk/gamedata/equip/${name}.png`;

const versionConfig = JSON.stringify([
  {
    mode: "19",
    version: "19.19.3",
    season: "S20",
    name: "棱彩音乐盛典",
    version_start_time: "2026-12-16",
    is_newest_version: "0",
    herourl: "/19/19.19.3-S20/chess.js",
    equipurl: "/19/19.19.3-S20/equip.js",
    traiturl: "/19/19.19.3-S20/trait.js",
    hexurl: "/19/19.19.3-S20/hex.js",
  },
  {
    mode: "19",
    version: "19.19.4",
    season: "S20",
    name: "棱彩音乐盛典",
    version_start_time: "2026-12-23",
    is_newest_version: "1",
    herourl: "/19/19.19.4-S20/chess.js",
    equipurl: "/19/19.19.4-S20/equip.js",
    traiturl: "/19/19.19.4-S20/trait.js",
    hexurl: "/19/19.19.4-S20/hex.js",
  },
]);

const chessOld = {
  version: "19.19.3",
  season: "S20",
  data: {
    12550: {
      id: "12550",
      name: "安妮",
      picture: heroPic("s19_head_annie"),
      price: "2",
      skillDesc: "获得持续4秒的300(【法术加成】)护盾。",
    },
    12567: {
      id: "12567",
      name: "萨勒芬妮",
      picture: heroPic("s19_head_seraphine"),
      price: "2",
      skillDesc: "技能伤害：470/675/1035。额外音符伤害：18/27/40。",
    },
    9998: {
      id: "9998",
      name: "旧英雄",
      picture: heroPic("s19_head_old"),
      price: "1",
      skillDesc: "旧技能。",
    },
  },
};
const chessNew = {
  version: "19.19.4",
  season: "S20",
  data: {
    12550: {
      id: "12550",
      name: "安妮",
      picture: heroPic("s19_head_annie"),
      price: "2",
      skillDesc: "获得持续4秒的300(【法术加成】)护盾。",
    },
    12567: {
      id: "12567",
      name: "萨勒芬妮",
      picture: heroPic("s19_head_seraphine"),
      price: "2",
      skillDesc: "技能伤害：470/675/1035。额外音符伤害：18/27/40。",
    },
    9999: {
      id: "9999",
      name: "新英雄",
      picture: heroPic("s19_head_new"),
      price: "1",
      skillDesc: "新技能。",
    },
  },
};
const equipOld = {
  version: "19.19.3",
  season: "S20",
  data: {
    6065: {
      id: "6065",
      name: "投机者之刃",
      picture: equipPic("6065"),
      desc: "获得攻击速度。每次攻击有6%几率掉落金币。",
    },
    9488: {
      id: "9488",
      name: "攻击速度补剂",
      picture: equipPic("9488"),
      desc: "提供攻击速度。",
    },
  },
};
const equipNew = {
  version: "19.19.4",
  season: "S20",
  data: {
    6065: {
      id: "6065",
      name: "投机者之刃",
      picture: equipPic("6065"),
      desc: "获得攻击速度。每次攻击有5%几率掉落金币。",
    },
    9488: {
      id: "9488",
      name: "元气护符",
      picture: equipPic("9488"),
      desc: "提供攻击速度。",
    },
    9489: {
      id: "9489",
      name: "无畏护符",
      picture: equipPic("9489"),
      desc: "新增装备。",
    },
  },
};
const traitOld = {
  version: "19.19.3",
  season: "S20",
  data: {
    84770103: {
      id: 84770103,
      name: "护卫",
      picture: "https://game.gtimg.cn/images/lol/act/jkzlk/mode19s20/trait/s19_trait_guard.png",
      desc2: "(6)获得105护甲和魔抗。",
    },
  },
};
const traitNew = {
  version: "19.19.4",
  season: "S20",
  data: {
    84770103: {
      id: 84770103,
      name: "护卫",
      picture: "https://game.gtimg.cn/images/lol/act/jkzlk/mode19s20/trait/s19_trait_guard.png",
      desc2: "(6)获得100护甲和魔抗。",
    },
  },
};
const hexOld = { version: "19.19.3", season: "S20", data: {} };
const hexNew = { version: "19.19.4", season: "S20", data: {} };

export const changesNewsItems = [
  {
    iDocID: "doc-19-2d",
    sTitle: "《金铲铲之战》19.2d版本 12月24日更新公告",
    sAuthor: "金铲铲之战",
    sCreated: "2026-12-23 10:00:00",
    sIdxTime: "2026-12-23 10:00:00",
  },
  {
    iDocID: "doc-19-2",
    sTitle: "《金铲铲之战》19.2版本 12月17日更新公告",
    sAuthor: "金铲铲之战",
    sCreated: "2026-12-16 10:00:00",
    sIdxTime: "2026-12-16 10:00:00",
  },
];

const changesNewsDetail = {
  status: 0,
  data: [
    {
      iDocID: "doc-19-2d",
      sTitle: "《金铲铲之战》19.2d版本 12月24日更新公告",
      sAuthor: "金铲铲之战",
      sCreated: "2026-12-23 10:00:00",
      sIdxTime: "2026-12-23 10:00:00",
      sContent:
        "<p>各位弈士：</p><p>【棱彩音乐盛典·平衡性调整】</p><p>——英雄调整</p>" +
        "<p>安妮</p><p>护盾值：325/375/525(法术加成) &rArr; 300/350/475(法术加成)</p>" +
        "<p>萨勒芬妮</p><p>伤害：520/780/1150 &rArr; 470/675/1035</p><p>额外音符伤害：20/30/45 &rArr; 18/27/40</p>" +
        "<p>——羁绊调整</p><p>护卫</p><p>(6)护卫的护甲和魔抗：105 &rArr; 100</p>" +
        "<p>——装备调整</p><p>投机者之刃</p><p>掉落金币概率：6% &rArr; 5%</p>" +
        "<p>——强化符文调整</p><p>测试符文</p><p>生命值：100 &rArr; 120，护甲：50 &rArr; 60</p>" +
        "<p>【大橘大利·平衡性调整】</p><p>——赛季内容调整</p><p>皮尔特沃夫秩序钥匙</p>" +
        "<p>不再提供皮尔特沃夫羁绊。</p><p>伤害增幅：20% &rArr; 30%</p>" +
        "<p>斯莫德</p><p>一段技能伤害：270/405/3600 &rArr; 240/360/3600</p>" +
        "<p>——卡牌新增</p><p>一步到位</p><p>3-5阶段你所有的资源会被转化为一套合理的新阵容。</p>" +
        "<p>——卡牌调整</p><p>解锁天梯</p><p>解锁弈子获得的金币：2 &rArr; 1</p><p>大奖的金币：40 &rArr; 50</p>" +
        "<p>纹章之书 II</p><p>生效时机：3-3 &rArr; 3-1</p>" +
        "<p>贪欲恶魔 I</p><p>生效时机：2-7 &rArr; 2-3</p>" +
        "<p>贪欲恶魔 II</p><p>生效时机：3-3 &rArr; 3-1</p>",
    },
  ],
};

export const changesNetwork = {
  ...network,
  "GET https://game.gtimg.cn/images/lol/act/jkzlk/js/config/versiondataconfig.js": {
    body: versionConfig,
  },
  "GET https://apps.game.qq.com/cmc/cross*": {
    body: { status: 0, data: { total: changesNewsItems.length, items: changesNewsItems } },
  },
  "GET https://apps.game.qq.com/cmc/complexDetail*": { body: changesNewsDetail },
  [`GET ${GTIMG_JS}/19/19.19.3-S20/chess.js`]: { body: chessOld },
  [`GET ${GTIMG_JS}/19/19.19.3-S20/equip.js`]: { body: equipOld },
  [`GET ${GTIMG_JS}/19/19.19.3-S20/trait.js`]: { body: traitOld },
  [`GET ${GTIMG_JS}/19/19.19.3-S20/hex.js`]: { body: hexOld },
  [`GET ${GTIMG_JS}/19/19.19.4-S20/chess.js`]: { body: chessNew },
  [`GET ${GTIMG_JS}/19/19.19.4-S20/equip.js`]: { body: equipNew },
  [`GET ${GTIMG_JS}/19/19.19.4-S20/trait.js`]: { body: traitNew },
  [`GET ${GTIMG_JS}/19/19.19.4-S20/hex.js`]: { body: hexNew },
};

export const changesOpenOptions = { ...openOptions, network: changesNetwork };
