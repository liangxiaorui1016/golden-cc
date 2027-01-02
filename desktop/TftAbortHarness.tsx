import { mount, signal, Text, View } from "nsh";
import { tftEquipStats } from "./src/data/tft";

const lines = signal<string[]>([]);

function push(line: string) {
  lines.update((list) => [...list, line]);
}

function message(error: unknown): string {
  return error instanceof Error ? error.message : String(error);
}

async function run() {
  const first = new AbortController();
  const second = new AbortController();
  const firstTask = tftEquipStats({ signal: first.signal }).then(
    (rows) => push(`abort.first:${rows.length}`),
    (error) => push(`abort.first:error:${message(error)}`),
  );
  const secondTask = tftEquipStats({ signal: second.signal }).then(
    (rows) => push(`abort.second:${rows.length}:${rows[0]?.name ?? "none"}`),
    (error) => push(`abort.second:error:${message(error)}`),
  );
  first.abort();
  await firstTask;
  await secondTask;
  const cached = await tftEquipStats();
  push(`abort.cached:${cached.length}:${cached[0]?.name ?? "none"}`);
  push("abort:done");
}

void run();

mount(() => (
  <View class="h-full w-full flex-col bg-background p-4">
    <Text class="text-sm text-foreground">{lines().join(" | ")}</Text>
  </View>
));
