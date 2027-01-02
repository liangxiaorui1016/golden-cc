import { mount, Text, View } from "nsh";
import { Button } from "nsh-ui";
import { formatPickRate, formatPlayRate, pickRateMeter } from "./src/format";
import { platform, setPlatform } from "./src/store";

function meterText(value: number | null | undefined): string {
  const scaled = pickRateMeter(value);
  return scaled === null ? "nil" : String(scaled);
}

mount(() => (
  <View class="gap-3 bg-background p-4">
    <Text class="text-sm text-foreground" testID="platform">
      {platform()}
    </Text>
    <Text class="text-sm text-foreground" testID="pick">
      {[
        formatPickRate(1.36),
        formatPickRate(3.1),
        formatPickRate(0.26),
        formatPickRate(0),
        formatPickRate(null),
      ].join("|")}
    </Text>
    <Text class="text-sm text-foreground" testID="play">
      {[
        formatPlayRate(1.36),
        formatPlayRate(0.26),
        formatPlayRate(31.04),
        formatPlayRate(12.34),
        formatPlayRate(100),
        formatPlayRate(null),
      ].join("|")}
    </Text>
    <Text class="text-sm text-foreground" testID="meter">
      {[meterText(4), meterText(8), meterText(31.04), meterText(180), meterText(null)].join("|")}
    </Text>
    <View class="flex-row gap-2">
      <Button size="sm" onPress={() => setPlatform("tft")}>
        切到云顶
      </Button>
      <Button size="sm" onPress={() => setPlatform("jcc")}>
        切到金铲铲
      </Button>
    </View>
  </View>
));
