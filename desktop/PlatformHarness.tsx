import { mount, signal, Text, View } from "nsh";
import { Button } from "nsh-ui";
import {
  activePlatform,
  platformAiSkills,
  platformChanges,
  platformCompDetailData,
  platformCompPosition,
  platformExplorer,
  platformFeatures,
  platformHexComps,
  platformLabel,
  platformNews,
  platformNewsDetail,
  platformOfficialLineup,
  platformOfficialLineups,
  platformStats,
  platformVideos,
  type PlatformOutcome,
} from "./src/data/platform";
import { favorites, loadFavorites, toggleFavoriteComp } from "./src/favorites";
import { currentRoute, goChanges, goExplorer, goNews, goStats, platform, setPlatform } from "./src/store";

const log = signal<string[]>([]);

function push(line: string) {
  log.update((list) => [...list, line]);
}

function outcomeLine(name: string, outcome: PlatformOutcome<unknown>) {
  const mark = outcome.supported ? "supported" : outcome.reason.length > 0 ? "unsupported" : "noreason";
  push(`${name}:${mark}:${outcome.platform}`);
}

function routeText(): string {
  const route = currentRoute();
  return route.name === "stats" ? `route:stats:${route.kind}` : `route:${route.name}`;
}

function featuresText(): string {
  return Object.entries(platformFeatures())
    .map(([key, value]) => `${key}=${value}`)
    .join(",");
}

async function probeUnsupported() {
  outcomeLine("changes", await platformChanges());
  outcomeLine("hexComps", await platformHexComps(3008));
  outcomeLine("statsHex", await platformStats("hex"));
  outcomeLine("videos", await platformVideos("hero", "烬"));
  push("probe:done");
}

async function probeTftEntries() {
  outcomeLine("explorer", await platformExplorer({ heroes: [], equips: [], traits: [], hexes: [] }));
  outcomeLine("news", await platformNews());
  outcomeLine("newsDetail", await platformNewsDetail("1"));
  outcomeLine("officialLineups", await platformOfficialLineups());
  outcomeLine("officialLineup", await platformOfficialLineup("14458"));
  push("probe:done");
}

async function probeJccPosition() {
  outcomeLine("position", await platformCompPosition("150"));
  push("probe:done");
}

async function probeMissingDetail() {
  try {
    await platformCompDetailData("10560,4|100602|100593", "19");
    push("missing:ok");
  } catch (error) {
    const message = String((error as Error).message ?? "");
    const leak = message.includes("http") || message.includes(".qq.com") || message.includes("mlol");
    push(`missing:${leak ? "leak" : message}`);
  }
  push("probe:done");
}

function probeSkills() {
  const names = platformAiSkills()
    .map((skill) => `${skill.name}/${skill.art.name}`)
    .join(",");
  push(`skills:${names}`);
  push("probe:done");
}

void loadFavorites();

mount(() => (
  <View class="h-full w-full flex-col gap-2 bg-background p-4">
    <Text class="text-sm text-foreground" testID="state">
      {`platform:${platform()} active:${activePlatform()} label:${platformLabel()} ${routeText()} favs:[${favorites()
        .comps.map((item) => item.compId)
        .join(",")}]`}
    </Text>
    <Text class="text-sm text-foreground" testID="features">
      {`features:${featuresText()}`}
    </Text>
    <Text class="text-sm text-foreground" testID="log">
      {log().join(" | ")}
    </Text>
    <View class="flex-row gap-2">
      <Button size="sm" onPress={() => setPlatform("tft")}>
        切到云顶
      </Button>
      <Button size="sm" onPress={() => setPlatform("jcc")}>
        切到金铲铲
      </Button>
      <Button size="sm" onPress={goExplorer}>
        切数据检索
      </Button>
      <Button size="sm" onPress={goNews}>
        切公告
      </Button>
      <Button size="sm" onPress={goChanges}>
        切版本变动
      </Button>
      <Button size="sm" onPress={() => goStats("hex")}>
        切海克斯
      </Button>
      <Button size="sm" onPress={() => void probeUnsupported()}>
        探测不支持
      </Button>
      <Button size="sm" onPress={() => void probeTftEntries()}>
        探测云顶入口
      </Button>
      <Button size="sm" onPress={() => void probeJccPosition()}>
        探测站位
      </Button>
      <Button size="sm" onPress={() => void probeMissingDetail()}>
        探测空详情
      </Button>
      <Button size="sm" onPress={probeSkills}>
        探测技能
      </Button>
      <Button
        size="sm"
        onPress={() => toggleFavoriteComp({ compId: "150", gameVersion: "19.2d", name: "琴女17" })}
      >
        收藏金铲铲
      </Button>
      <Button size="sm" onPress={() => toggleFavoriteComp({ compId: "tft-1", gameVersion: "19", name: "烬" })}>
        收藏云顶
      </Button>
      <Button size="sm" onPress={() => void loadFavorites()}>
        重读收藏
      </Button>
    </View>
  </View>
));
