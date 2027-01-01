import { Text, View } from "nsh";
import { Button } from "nsh-ui";
import { openEntity } from "../../data/entity";
import type { OfficialSeasonEntry } from "../../data/types";
import { EquipArt } from "./EquipArt";

export interface EquipPick {
  first: OfficialSeasonEntry;
  second: OfficialSeasonEntry;
  result: OfficialSeasonEntry;
}

const BAR_HEIGHT = 112;

function Slot(props: { size: number }) {
  return (
    <View
      class="flex-none rounded-xl border-2 border-dashed border-border"
      style={{ width: props.size, height: props.size }}
    />
  );
}

function Sign(props: { text: string }) {
  return <Text class="text-xl leading-none text-muted-foreground">{props.text}</Text>;
}

export function EquipResult(props: { pick: EquipPick | null }) {
  return (
    <View
      testID="equip-result"
      class="flex-none flex-row items-center justify-center rounded-2xl border border-border bg-card"
      style={{ height: BAR_HEIGHT }}
    >
      <If
        when={props.pick}
        else={
          <View class="flex-row items-center gap-3 opacity-60">
            <Slot size={56} />
            <Sign text="+" />
            <Slot size={56} />
            <Sign text="=" />
            <Slot size={80} />
          </View>
        }
      >
        {(pick) => (
          <View class="flex-row items-center gap-3">
            <EquipArt entry={pick().first} size={56} />
            <Sign text="+" />
            <EquipArt entry={pick().second} size={56} />
            <Sign text="=" />
            <Button
              variant="ghost"
              size="sm"
              class="h-auto flex-row items-center px-2 py-1"
              accessibilityLabel={`查看${pick().result.name}`}
              onPress={() =>
                openEntity({
                  kind: "equip",
                  id: pick().result.id,
                  name: pick().result.name,
                  picture: pick().result.picture || pick().result.icon,
                })
              }
            >
              <View class="items-center gap-1">
                <EquipArt entry={pick().result} size={80} />
                <Text class="max-w-32 truncate text-xs font-semibold text-foreground">
                  {pick().result.name}
                </Text>
              </View>
            </Button>
          </View>
        )}
      </If>
    </View>
  );
}
