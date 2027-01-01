import { mount, View } from "nsh";
import logo from "./assets/jcc-logo.png";
import crestBook from "./assets/mechanic-crest-book.png";
import greedOne from "./assets/mechanic-greed-1.png";
import greedTwo from "./assets/mechanic-greed-2.png";
import piltover from "./assets/mechanic-key-piltover.png";
import smolder from "./assets/mechanic-smolder.png";
import ladder from "./assets/mechanic-unlock-ladder.png";
import tierBronze from "./assets/trait-tier-bronze.png";
import tierGold from "./assets/trait-tier-gold.png";
import tierPrismatic from "./assets/trait-tier-prismatic.png";
import tierSilver from "./assets/trait-tier-silver.png";
import { CompCard } from "./src/components/CompCard";
import type { CompSummary, HeroRef, OfficialSeason } from "./src/data/types";
import { compS } from "./test-fixtures";

const PICS = [logo, greedOne, greedTwo, smolder, crestBook, piltover, ladder, tierBronze, tierSilver, tierGold, tierPrismatic];
const HERO_PICS = PICS.map((pic) => pic.url);
const HERO_NAMES = ["娑娜", "盖伦", "蕾欧娜", "伊莉丝", "金克丝", "纳尔", "亚索", "卡莎", "阿狸", "瑟提"];
const HERO_IDS = ["7553", "5563", "2563", "1550", "3557", "2550", "3558", "3559", "3560", "3561"];
const TRAIT_IDS = ["85760101", "84770102", "85630103", "85630104", "85630105", "85630106"];
const TRAIT_NAMES = ["爵士乐", "护卫", "K/DA", "法师", "狙神", "秘术师"];
const GEAR_IDS = ["2010", "2022", "3001"];

const heroRef = (index: number): HeroRef => ({
  id: `90${index}`,
  heroId: HERO_IDS[index] ?? `999${index}`,
  heroName: HERO_NAMES[index] ?? `英雄${index}`,
  heroType: 0,
  isCarry: index === 0,
  isSubCarry: index === 1,
  isCore: index < 3,
  price: (index % 5) + 1,
  heroStarNum: (index % 3) + 1,
});

const heroesFor = (count: number): HeroRef[] => Array.from({ length: count }, (_, index) => heroRef(index));

const pic = (index: number): string => HERO_PICS[index % HERO_PICS.length] as string;

const season: OfficialSeason = {
  mode: "19",
  season: "S20",
  channel: "国服",
  officialVersion: "19.19.4",
  seasonName: "测试赛季",
  heroes: Object.fromEntries(
    HERO_IDS.map((id, index) => [
      `1${id}`,
      {
        id: `1${id}`,
        name: HERO_NAMES[index] ?? `英雄${index}`,
        picture: pic(index),
        price: (index % 5) + 1,
      },
    ]),
  ),
  equips: Object.fromEntries(
    GEAR_IDS.map((id, index) => [id, { id, name: `装备 ${id}`, picture: pic(index + 2) }]),
  ),
  traits: Object.fromEntries(
    TRAIT_IDS.map((id, index) => [id, { id, name: TRAIT_NAMES[index] ?? `羁绊${index}`, picture: pic(index) }]),
  ),
  hexes: {},
};

const gearsFor = (heroes: HeroRef[]) =>
  heroes.slice(0, 3).flatMap((hero, heroIndex) =>
    GEAR_IDS.slice(0, heroIndex === 0 ? 3 : 2).map((equipId, equipIndex) => ({
      heroId: hero.heroId,
      equipId,
      compHeroId: hero.id,
    })),
  );

const compWith = (name: string, heroCount: number, traitCount: number): CompSummary => {
  const heroes = heroesFor(heroCount);
  const traits = TRAIT_IDS.slice(0, traitCount).map((id, index) => ({ id, name: TRAIT_NAMES[index] ?? `羁绊${index}` }));
  return {
    ...compS,
    compId: `${compS.compId}-${heroCount}`,
    name,
    heroes,
    traits,
    equips: gearsFor(heroes),
    sampleCount: 5821,
  };
};

const compTen = compWith("琴女17", 10, 6);
const compNine = compWith("国风95", 9, 5);

mount(() => (
  <View class="flex-1 gap-6 bg-background p-6">
    <View class="flex-row" style={{ width: 480 }} testID="scene-480">
      <CompCard comp={compTen} season={season} onOpen={() => {}} />
    </View>
    <View class="flex-row flex-wrap gap-4" style={{ width: 1012 }} testID="scene-two-col">
      <CompCard comp={compNine} season={season} onOpen={() => {}} />
      <CompCard comp={compTen} season={season} onOpen={() => {}} />
    </View>
  </View>
));
