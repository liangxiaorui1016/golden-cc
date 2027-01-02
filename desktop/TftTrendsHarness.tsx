import { mount, signal, Text, View } from "nsh";
import { Button } from "nsh-ui";
import { activePlatform, platformCompTrends } from "./src/data/platform";
import { rankTrends, type TrendMetric } from "./src/data/trends";
import type { TrendPoint } from "./src/data/types";

const lines = signal<string[]>([]);

function push(line: string) {
  lines.update((list) => [...list, line]);
}

const METRICS: TrendMetric[] = ["top4", "pick", "place"];

function pointText(point: TrendPoint): string {
  return `${point.date}:${point.sampleCount}:${point.top4Rate}:${point.playRate}:${point.avgPlacement}`;
}

async function run() {
  const started = Date.now();
  try {
    const outcome = await platformCompTrends();
    if (!outcome.supported) {
      push(`trends:unsupported:${outcome.reason}`);
      push("trends:done");
      return;
    }
    push(`trends:supported:${outcome.platform}`);
    const result = outcome.data;
    push(`result:${result.setId}|${result.gameVersion}|${result.comps.length}|${result.failed}`);
    for (const item of result.comps) {
      push(`comp:${item.comp.name}|${item.points.length}|${item.points.map(pointText).join(",")}`);
    }
    push(`elapsed:${Date.now() - started}`);
    for (const metric of METRICS) {
      const rows = rankTrends(result, metric, activePlatform());
      push(
        `rows:${metric}:${rows
          .map((row) => `${row.comp.name}=${row.delta}/${row.current}/${row.pick}/${row.top4}/${row.placement}`)
          .join(",")}`,
      );
    }
    push(`rows:jccpick:${rankTrends(result, "pick").length}`);
  } catch (error) {
    push(`error:${error instanceof Error ? error.message : String(error)}`);
  }
  push("trends:done");
}

mount(() => (
  <View class="h-full w-full flex-col gap-2 bg-background p-4">
    <Text class="text-sm text-foreground" testID="platform">
      {`platform:${activePlatform()}`}
    </Text>
    <Text class="text-sm text-foreground" testID="log">
      {lines().join("\n")}
    </Text>
    <Button size="sm" onPress={() => void run()}>
      跑云顶趋势
    </Button>
  </View>
));
