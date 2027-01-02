import { effect, mount, signal, Storage, Text, View } from "nsh";
import { Button } from "nsh-ui";
import {
  platformAugmentBoard,
  platformAugmentTask,
  platformHexQuality,
  platformStats,
} from "./src/data/platform";
import { tftAugmentCache, tftAugmentFilterOption, tftAugmentRarityLabel, tftAugmentRows } from "./src/data/tft";
import { setPlatform } from "./src/store";
import type { HexStatsRow } from "./src/data/types";

setPlatform("tft");

const log = signal<string[]>([]);

function push(line: string) {
  log.update((list) => [...list, line]);
}

function rowLine(row: HexStatsRow): string {
  return `${row.name}|${row.rarity ?? "-"}|${row.avgPlacement ?? "-"}|${row.top4Rate ?? "-"}|${row.topRate ?? "-"}|${row.playRate ?? "-"}|${row.sampleCount ?? "-"}`;
}

function rowList(rows: readonly HexStatsRow[]): string {
  return rows.length === 0 ? "empty" : rows.map(rowLine).join(",");
}

let lastTask = "";

effect(() => {
  const task = platformAugmentTask();
  const line = `task:${task.running ? "run" : "idle"}:${task.done}/${task.total}`;
  if (line === lastTask) return;
  lastTask = line;
  push(line);
});

const CACHE_KEY = "golden-cc.tft.augment.v1.19.2.9999999-2027-01-01";

function boardPayload(updatedAt: number): string {
  return JSON.stringify({
    version: "19.2.9999999",
    date: "2027-01-01",
    totalGames: 1000,
    updatedAt,
    rows: [
      { hexId: "DA_AdvancedLoan", augmentId: "DA_AdvancedLoan", name: "高级贷款", rarity: 2, sampleCount: 100, avgPlacement: 3.2, top4Rate: 61.5, topRate: 21.2, playRate: 10 },
      { hexId: "DA_GoldenEgg", augmentId: "DA_GoldenEgg", name: "金蛋", rarity: 3, sampleCount: 300, avgPlacement: 4.4, top4Rate: 48.3, topRate: 9.8, playRate: 30 },
    ],
  });
}

async function readCache() {
  const outcome = await platformStats("hex");
  push(`cache:${outcome.supported ? rowList(outcome.data as HexStatsRow[]) : "unsupported"}`);
}

async function writeStale() {
  await Storage.setItem(CACHE_KEY, boardPayload(Date.now() - 25 * 60 * 60 * 1000));
  push("write:stale");
}

async function writeFresh() {
  await Storage.setItem(CACHE_KEY, boardPayload(Date.now()));
  push("write:fresh");
}

async function compute() {
  try {
    const board = await platformAugmentBoard();
    push(`board:${board.version}|${board.date}|${board.totalGames}|${rowList(board.rows)}`);
  } catch (error) {
    push(`boardError:${String((error as Error).message ?? "")}`);
  }
  push(`cacheAfter:${rowList(await tftAugmentCache())}`);
}

function probeMeta() {
  push(`filter:${tftAugmentFilterOption("DA_GoldenEgg")}`);
  push(
    `rarity:${tftAugmentRarityLabel(1)}|${tftAugmentRarityLabel(2)}|${tftAugmentRarityLabel(3)}|${tftAugmentRarityLabel("x")}|${tftAugmentRarityLabel(9)}|${platformHexQuality(null, "DA_GoldenEgg")}`,
  );
  push(
    `norm:${rowList(
      tftAugmentRows([
        { augmentId: "DA_A", name: "甲", rarity: "2", sampleCount: "300", avgPlacement: "4.12345", top4Rate: "50.005", topRate: "10", playRate: "3.333", icon: "https://game.gtimg.cn/a.png" },
        { hexId: "DA_B", name: "乙", sampleCount: 5 },
        { name: "空 id" },
        "bad",
      ]),
    )}`,
  );
  push("probe:done");
}

mount(() => (
  <View class="h-full w-full flex-col gap-2 bg-background p-4">
    <Text class="text-sm text-foreground" testID="log">
      {log().join(" | ")}
    </Text>
    <View class="flex-row gap-2">
      <Button size="sm" onPress={probeMeta}>
        探测元信息
      </Button>
      <Button size="sm" onPress={() => void readCache()}>
        读缓存
      </Button>
      <Button size="sm" onPress={() => void writeStale()}>
        写旧缓存
      </Button>
      <Button size="sm" onPress={() => void writeFresh()}>
        写新缓存
      </Button>
      <Button size="sm" onPress={() => void compute()}>
        开始统计
      </Button>
    </View>
  </View>
));
