import { mount, signal, Text, View } from "nsh";
import {
  tftCompDetail,
  tftCompPosition,
  tftCompRank,
  tftEquipStats,
  tftGroupList,
  tftHeroStats,
  tftOverview,
  tftResolveWindow,
  tftSeason,
  tftSeasonEntry,
  tftTraitStats,
  tftVersions,
} from "./src/data/tft";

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

async function run() {
  await guard("versions", async () => {
    const versions = await tftVersions();
    push(`versions:${versions.map((item) => `${item.version}@${item.startDate}~${item.endDate}`).join(",")}`);
  });

  await guard("window", async () => {
    const window = await tftResolveWindow({});
    push(`window:${window.version}|${window.date}|${window.startDate}|${window.endDate}`);
    push(`window.note:${window.note ?? "none"}`);
    try {
      await tftResolveWindow({ version: "19.2.6202275", date: "2020-01-01" });
      push("window.badrange:ok");
    } catch (error) {
      push(`window.badrange:${(error as { result?: number }).result ?? "none"}`);
    }
    try {
      await tftResolveWindow({ date: "2020-01-01" });
      push("window.baddate:ok");
    } catch (error) {
      push(`window.baddate:${(error as { result?: number }).result ?? "none"}`);
    }
  });

  await guard("rank", async () => {
    const rank = await tftCompRank();
    const first = rank.comps[0];
    push(`rank.version:${rank.version}`);
    push(`rank.date:${rank.date}`);
    push(`rank.note:${rank.note ?? "none"}`);
    push(`rank.total:${rank.total}`);
    push(`rank.count:${rank.comps.length}`);
    push(`rank.title:${first.title}`);
    push(`rank.tag:${first.tag}`);
    push(`rank.tier:${first.tier}`);
    push(`rank.avg:${first.avgPlacement}`);
    push(`rank.top4:${first.top4Rate}`);
    push(`rank.top1:${first.topRate}`);
    push(`rank.pick:${first.pickRate}`);
    push(`rank.sample:${first.sampleCount}`);
    push(`rank.mode:${first.dataMode}`);
    push(`rank.heroes:${first.heroes.map((hero) => hero.heroName).join(",")}`);
    push(`rank.carry:${first.heroes.filter((hero) => hero.isCarry).map((hero) => hero.heroName).join(",")}`);
    push(`rank.traits:${first.traits.map((trait) => trait.name).join(",")}`);
    push(`rank.equips:${first.equips.map((equip) => equip.equipId).join(",")}`);
    push(`rank.params:${first.params}`);
    push(`rank.plain:${tftSeasonEntry(null, "hero", "x") === undefined}`);
  });

  await guard("detail", async () => {
    const rank = await tftCompRank();
    const result = await tftCompDetail(rank.comps[0].params);
    const detail = result.detail;
    push(`detail.params:${result.params}`);
    push(`detail.found:${result.found}`);
    push(`detail.compId:${detail.compId}`);
    push(`detail.name:${detail.name}`);
    push(`detail.mode:${detail.dataMode}`);
    push(`detail.heroes:${detail.heroes.map((hero) => hero.heroName).join(",")}`);
    push(`detail.carry:${detail.heroes.filter((hero) => hero.isCarry).map((hero) => hero.heroName).join(",")}`);
    push(`detail.traits:${detail.traits.map((trait) => trait.name).join(",")}`);
    push(`detail.equips:${detail.equips.map((equip) => equip.equipId).join(",")}`);
    push(`detail.top4:${detail.top4Rate}`);
    push(`detail.top1:${detail.topRate}`);
    push(`detail.avg:${detail.avgPlacement}`);
    push(`detail.sample:${detail.sampleCount}`);
    push(`detail.dist:${detail.placementDistribution === null ? "null" : "present"}`);
    push(`detail.code:${detail.gameCode === null ? "null" : "present"}`);
    push(`detail.hexes:${result.pieces.hexes.hexes.map((hex) => `${hex.name}:${hex.level}`).join(",")}`);
    push(`detail.hexicon:${result.pieces.hexes.hexes[0]?.icon ?? "none"}`);
    push(`detail.equipnames:${result.pieces.equips.equips.map((equip) => equip.name).join(",")}`);
    push(`detail.equipcount:${result.pieces.equips.equips.length}`);
    push(
      `detail.equipplay:${result.pieces.equips.equips.map((equip) => `${equip.equipId}=${equip.playRate ?? "null"}`).join(",")}`,
    );
    push(`detail.kheroes:${result.pieces.heroes.heroes.map((hero) => hero.heroName).join(",")}`);
    push(
      `detail.stars:${(result.pieces.heroes.heroes[0]?.starBreakdown ?? []).map((star) => `${star.starLevel}=${star.playRate}`).join(",")}`,
    );
    push(`detail.builds:${result.pieces["battle-builds"].map((group) => `${group.peopleNum}:${(group.builds ?? []).length}`).join(",")}`);
    push(`detail.buildheroes:${result.pieces["battle-builds"][0]?.builds?.[0]?.heroes?.length ?? 0}`);
    push(`detail.buildkey:${result.pieces["battle-builds"][0]?.builds?.[0]?.buildKey ?? "none"}`);
    push(`detail.trend:${result.pieces.trend.trend.length}`);
  });

  await guard("position", async () => {
    const rank = await tftCompRank();
    const result = await tftCompPosition(rank.comps[0].params);
    const first = result.positions[0];
    push(`pos.count:${result.positions.length}`);
    push(`pos.hero:${first.name}:${first.price}`);
    push(`pos.spots:${first.spots.map((spot) => `${spot.x},${spot.y}`).join(" ")}`);
    push(`pos.final:${result.finalPositions.map((item) => `${item.name}@${item.x},${item.y}`).join(" ")}`);
    push(`pos.extra:${result.excessive.map((item) => `${item.degree}:${item.heroes.map((hero) => hero.heroName).join("/")}`).join(" ")}`);
  });

  await guard("stats", async () => {
    const heroes = await tftHeroStats();
    const equips = await tftEquipStats();
    const traits = await tftTraitStats();
    push(`hero.count:${heroes.length}`);
    push(`hero.name:${heroes.map((row) => row.name).join(",")}`);
    push(`hero.first:${heroes[0].name}:${heroes[0].heroId}:${heroes[0].playRate}:${heroes[0].avgPlacement}:${heroes[0].top4Rate}`);
    push(`hero.price:${heroes[0].price}`);
    push(`hero.picture:${heroes[0].picture ? "set" : "none"}`);
    push(`equip.count:${equips.length}`);
    push(`equip.name:${equips.map((row) => row.name).join(",")}`);
    push(`equip.first:${equips[0].equipId}:${equips[0].playRate}:${equips[0].top4Rate}`);
    push(`trait.count:${traits.length}`);
    push(`trait.name:${traits.map((row) => row.name).join(",")}`);
    push(`trait.first:${traits[0].traitId}:${traits[0].traitTierId}:${traits[0].top4Rate}`);
    push(`trait.tiers:${(traits[0].tiers ?? []).length}`);
  });

  await guard("overview", async () => {
    const result = await tftOverview();
    push(`overview.total:${result.overview.totalGames}`);
    push(`overview.top4:${result.overview.top4Rate}`);
    push(`overview.top1:${result.overview.top1Rate}`);
    push(`overview.avg:${result.overview.avgRank}`);
    push(`overview.level:${result.overview.avgLevel}`);
    push(`overview.rank:${result.overview.rankDist.length}:${result.overview.rankDist[0]?.key}=${result.overview.rankDist[0]?.count}`);
    push(`overview.levels:${result.overview.levelDist.length}`);
  });

  await guard("groups", async () => {
    const result = await tftGroupList();
    const group = result.groups[0];
    const unit = group.units[0];
    push(`group.total:${result.totalGroups}`);
    push(`group.date:${result.dtstatdate}`);
    push(`group.carry:${group.mainCarry?.heroName ?? "none"}`);
    push(`group.traits:${group.mainTraitIds.join(",")}`);
    push(`group.units:${group.units.length}`);
    push(`group.unit.id:${unit.id}:${unit.rank}:${unit.sampleCount}`);
    push(`group.unit.carry:${unit.mainCarry?.heroName ?? "none"}`);
    push(`group.unit.heroes:${unit.heroes.map((hero) => hero.heroName).join(",")}`);
    push(`group.unit.augments:${unit.augments.map((item) => item.name).join(",")}`);
    push(`group.unit.equips:${unit.equips.map((equip) => equip.equipId).join(",")}`);
    push(`group.unit.params:${unit.params}`);
  });

  await guard("season", async () => {
    const season = await tftSeason();
    push(`season.season:${season.season}`);
    push(`season.name:${season.seasonName}`);
    push(`season.version:${season.officialVersion}`);
    push(`season.heroes:${Object.keys(season.heroes).length}`);
    push(`season.hero:${season.heroes["100602"].name}:${season.heroes["100602"].price}:${season.heroes["100602"].class}`);
    push(`season.hero.picture:${season.heroes["100602"].picture}`);
    push(`season.equips:${Object.keys(season.equips).length}`);
    push(`season.equip:${season.equips["DA_Deathblade"].name}:${season.equips["DA_Deathblade"].type}`);
    push(`season.synthesis:${season.equips["DA_Deathblade"].synthesis1}/${season.equips["DA_Deathblade"].synthesis2}`);
    push(`season.hexes:${Object.keys(season.hexes).length}`);
    push(`season.hex:${season.hexes["DA_GoldenEgg"].name}:${season.hexes["DA_GoldenEgg"].level}`);
    push(`season.traits:${Object.keys(season.traits).length}`);
    push(`season.trait:${season.traits["10560|2"].name}:${season.traits["10560|2"].num}:${((season.traits["10560|2"].heroIds ?? []) as unknown[]).length}`);
    push(`season.lookup.hero:${tftSeasonEntry(season, "hero", "DA_Jhin19")?.name}:${tftSeasonEntry(season, "hero", "100602")?.name}`);
    push(`season.lookup.equip:${tftSeasonEntry(season, "equip", "DA_GuinsoosRageblade")?.name}`);
    push(`season.lookup.trait:${tftSeasonEntry(season, "trait", "10560")?.name}`);
    push(`season.lookup.hex:${tftSeasonEntry(season, "hex", "DA_GoldenEgg")?.name}`);
    push(`season.lookup.miss:${tftSeasonEntry(season, "hero", "DA_无名99") === undefined}`);
    push(`season.recipes:${season.recipes.length}`);
    push(`season.seasons:${season.seasons.map((item) => item.season).join(",")}`);
    push(`season.trait.desc:${season.traits["10518|2"].desc}`);
    push(`season.trait.real:${season.traits["10518|2"].realDesc}`);
    push(`season.trait.kw:${season.traits["10560|2"].desc}`);
    push(
      `season.tokens:${Object.values(season.traits).filter((entry) => JSON.stringify(entry).includes("%i:")).length}`,
    );
  });

  push("tft:done");
}

void run();

mount(() => (
  <View class="h-full w-full flex-col bg-background p-4">
    <Text class="text-sm text-foreground">{lines().join(" | ")}</Text>
  </View>
));
