import { mount, signal, Text, View } from "nsh";
import { tftResolveWindow, tftVersions } from "./src/data/tft";

const text = signal("loading");

async function run() {
  const versions = await tftVersions();
  const window = await tftResolveWindow({});
  const lines = [
    `versions:${versions.map((item) => `${item.version}@${item.startDate}~${item.endDate}`).join(",")}`,
    `window:${window.version}|${window.date}|${window.startDate}|${window.endDate}`,
    `note:${window.note ?? "none"}`,
    "done",
  ];
  text.set(lines.join(" | "));
}

void run();

mount(() => (
  <View class="h-full w-full flex-col bg-background p-4">
    <Text class="text-sm text-foreground">{text()}</Text>
  </View>
));
