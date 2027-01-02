import { mount, signal, Text, View } from "nsh";
import {
  lenientParse,
  tftExplorer,
  tftExplorerChoices,
  tftFilterOptions,
  tftLineupDetailOf,
  tftNewsDetail,
  tftNewsList,
  tftNewsSign,
  tftOfficialLineup,
  tftOfficialLineups,
  tftSeason,
} from "./src/data/tft";
import type { ExplorerSelection } from "./src/data/types";

const lines = signal<string[]>([]);

function push(line: string) {
  lines.update((list) => [...list, line]);
}

async function guard(name: string, run: () => Promise<void>) {
  try {
    await run();
  } catch (error) {
    const text = error instanceof Error ? error.message : String(error);
    push(`${name}:error:${text}`);
  }
}

function uniqueCount(items: { key: string }[]): number {
  return new Set(items.map((item) => item.key)).size;
}

const SELECTION: ExplorerSelection = {
  heroes: [{ id: "DA_Zeri19", name: "泽丽" }],
  equips: [{ id: "DA_Component_BFSword", name: "暴风大剑" }],
  traits: [{ id: "DA_Frontman19", name: "护卫" }],
  hexes: [{ id: "DA_LevelUp", name: "升级咯！" }],
};

async function run() {
  await guard("explorer", async () => {
    push(`filters:${JSON.stringify(tftFilterOptions(SELECTION))}`);
    push(`filters.empty:${JSON.stringify(tftFilterOptions({ heroes: [], equips: [], traits: [], hexes: [] }))}`);
    push(
      `filters.blank:${JSON.stringify(tftFilterOptions({ heroes: [{ id: "  ", name: "空" }], equips: [], traits: [], hexes: [] }))}`,
    );

    const result = await tftExplorer(SELECTION);
    const first = result.comps[0];
    const overview = result.overview;
    push(`ex.version:${result.gameVersion}`);
    push(`ex.setId:${result.setId}`);
    push(`ex.count:${result.comps.length}`);
    push(`ex.overview:${overview?.battleCount}|${overview?.avgPlacement}|${overview?.top4Rate}|${overview?.topRate}`);
    push(
      `ex.first:${first.name}|${first.sampleCount}|${first.tier}|${first.avgPlacement}|${first.top4Rate}|${first.topRate}`,
    );
    push(`ex.heroes:${first.heroes.map((hero) => hero.heroName).join(",")}`);

    const empty = await tftExplorer({
      heroes: [{ id: "DA_ZeroSample", name: "零样本" }],
      equips: [],
      traits: [],
      hexes: [],
    });
    push(`ex.empty:${empty.overview === null ? "null" : "set"}|${empty.comps.length}|${empty.comps[0]?.sampleCount}`);
  });

  await guard("choices", async () => {
    const season = await tftSeason();
    const choices = tftExplorerChoices(season);
    push(`choices:${choices.hero.length}|${choices.equip.length}|${choices.trait.length}|${choices.augment.length}`);
    push(
      `choices.unique:${uniqueCount(choices.hero)}|${uniqueCount(choices.equip)}|${uniqueCount(choices.trait)}|${uniqueCount(choices.augment)}`,
    );
    push(`choices.hero:${choices.hero.some((item) => item.key === "DA_Jhin19" && item.name === "烬")}`);
    push(`choices.trait:${choices.trait.some((item) => item.key === "DA_Frontman19" && item.name === "主唱")}`);
    push(`choices.equip:${choices.equip.some((item) => item.key === "DA_Deathblade" && item.name === "死亡之刃")}`);
    push(`choices.augment:${choices.augment.map((item) => `${item.key}=${item.name}`).join(",")}`);
    push(`choices.empty:${JSON.stringify(tftExplorerChoices(null))}`);
  });

  await guard("lineups", async () => {
    push(`lenient.object:${lenientParse({ line_name: "对象直返" }).line_name}`);
    push(`lenient.text:${lenientParse('{"line_name":"正常"}').line_name}`);
    push(`lenient.ctrl:${String(lenientParse('{"line_name":"前\n后"}').line_name).split("\n").join("/")}`);
    push(`lenient.bad:${Object.keys(lenientParse("not json")).length}`);
    push(`lenient.blank:${Object.keys(lenientParse("")).length}`);
    push(`lenient.number:${Object.keys(lenientParse(12)).length}`);

    const direct = tftLineupDetailOf({
      line_name: " 直接构造 ",
      hexbuff: { recomm: "DA_A" },
      hero_location: [{ hero_id: "" }],
      hero_location_l9: [],
      needLevel: "8",
    });
    push(
      `detail.direct:${JSON.stringify(direct.line_name)}|${direct.needLevel === null ? "none" : direct.needLevel}|${Object.keys(direct.levelMap ?? {}).length}|${(direct.hero_location ?? []).length}|${JSON.stringify(direct.hexbuff?.replace)}`,
    );

    const result = await tftOfficialLineups();
    push(`lineups.url:${JSON.stringify(result.url)}`);
    push(`lineups.count:${result.items.length}`);
    const first = result.items[0];
    const second = result.items[1];
    push(
      `lineups.first:${first.id}|${first.name}|${first.author}|${first.quality}|${first.rel_time}|${first.like}|${JSON.stringify(first.shareCode)}`,
    );
    push(
      `lineups.second:${second.id}|${second.name}|${second.author === undefined ? "none" : second.author}|${second.quality === undefined ? "none" : second.quality}|${JSON.stringify(second.like)}`,
    );
    push(`lineups.levels:${Object.keys(first.detail.levelMap ?? {}).join(",")}`);
    push(
      `lineups.units9:${(first.detail.levelMap?.["9"] ?? []).map((unit) => `${unit.hero_id}@${unit.location}:${unit.equipment_id}:${unit.is_carry_hero ? "carry" : "sub"}:${unit.numStar ?? "none"}`).join(" ")}`,
    );
    push(`lineups.primary:${(first.detail.hero_location ?? []).map((unit) => unit.hero_id).join(",")}`);
    push(`lineups.y21:${(first.detail.y21_early_heros ?? []).map((unit) => unit.hero_id).join(",")}|${(first.detail.y21_metaphase_heros ?? []).map((unit) => unit.hero_id).join(",")}`);
    push(
      `lineups.contact:${(first.detail.contact ?? []).map((item) => `${item.id}:${item.name}:${item.type}:${item.num}`).join(" ")}`,
    );
    push(`lineups.hexbuff:${first.detail.hexbuff?.recomm}|${first.detail.hexbuff?.replace}`);
    const early = first.detail.early_info ?? "";
    push(`lineups.early:${early.split("\n").length}|${early.split("\n")[0]}|${early.split("\n")[1]}`);
    push(`lineups.tag:${first.detail.line_tag}|${first.detail.line_feature}`);
    push(
      `lineups.replace:${first.detail.carry_hero_equip_replace?.main}|${first.detail.carry_hero_equip_replace?.backup}`,
    );
    push(
      `lineups.extra:${first.detail.needLevel}|${first.detail.early_round}|${first.detail.metaphase_round}|${first.detail.equipment_order}`,
    );
    push(
      `lineups.heroReplace:${(first.detail.hero_replace ?? []).map((item) => `${item.hero_id}>${item.replace_heros}`).join(",")}`,
    );
    push(`lineups.second.levels:${Object.keys(second.detail.levelMap ?? {}).join(",")}`);
    push(`lineups.second.early:${(second.detail.early_info ?? "").split("\n").join("/")}`);
    push(`lineups.second.hex:${second.detail.hexbuff?.recomm}|${second.detail.hexbuff?.replace}`);

    const found = await tftOfficialLineup("14458");
    push(`lineup.found:${found?.name}`);
    push(`lineup.missing:${(await tftOfficialLineup("nope")) === null}`);
    push(`lineup.blank:${(await tftOfficialLineup("")) === null}`);
  });

  await guard("news", async () => {
    push(`news.sign:${tftNewsSign(1700000000)}`);
    push(`news.sign.round:${tftNewsSign(1700000000.9)}`);

    const list = await tftNewsList(20, 10);
    push(`news.list:${list.total}|${list.start}|${list.limit}|${list.items.length}`);
    push(
      `news.first:${list.items[0].id}|${list.items[0].title}|${list.items[0].author}|${list.items[0].created}|${list.items[0].publishTime}`,
    );
    push(`news.second:${list.items[1].author === undefined ? "none" : list.items[1].author}`);

    const detail = await tftNewsDetail("3581515278814827112");
    push(`news.detail:${detail.id}|${detail.title}|${detail.author}|${detail.created}|${detail.publishTime}`);
    push(`news.html:${detail.html.length > 0 ? "set" : "empty"}`);
    push(`news.text:${detail.text.split("\n").join("/")}`);

    const fallback = await tftNewsDetail("sdesc");
    push(`news.fallback:${fallback.html === "" ? "empty" : "set"}|${fallback.text.split("\n").join("/")}`);
  });

  push("sources:done");
}

void run();

mount(() => (
  <View class="h-full w-full flex-col bg-background p-4">
    <Text class="text-sm text-foreground">{lines().join(" | ")}</Text>
  </View>
));
