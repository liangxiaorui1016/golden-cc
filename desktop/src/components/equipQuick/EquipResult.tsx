import { Text, View } from "nsh";
import { Button } from "nsh-ui";
import { openEntity } from "../../data/entity";
import type { OfficialSeasonEntry } from "../../data/types";
import { EquipArt } from "./EquipArt";
import { RESULT_HEIGHT } from "./layout";

export interface EquipPick {
  first: OfficialSeasonEntry;
  second: OfficialSeasonEntry;
  result: OfficialSeasonEntry;
}

const PART = 40;
const OUTCOME = 56;

function Slot(props: { size: number }) {
  return (
    <View
      class="flex-none rounded-lg border-2 border-dashed border-border"
      style={{ width: props.size, height: props.size }}
    />
  );
}

function Sign(props: { text: string }) {
  return <Text class="text-lg leading-none text-muted-foreground">{props.text}</Text>;
}

export function EquipResult(props: { pick: EquipPick | null }) {
  return (
    <View
      testID="equip-result"
      class="flex-none flex-row items-center justify-center rounded-2xl border border-border bg-card"
      style={{ height: RESULT_HEIGHT }}
    >
      <If
        when={props.pick}
        else={
          <View class="flex-row items-center gap-2 opacity-60">
            <Slot size={PART} />
            <Sign text="+" />
            <Slot size={PART} />
            <Sign text="=" />
            <Slot size={OUTCOME} />
          </View>
        }
      >
        {(pick) => (
          <View class="flex-row items-center gap-2">
            <EquipArt entry={pick().first} size={PART} />
            <Sign text="+" />
            <EquipArt entry={pick().second} size={PART} />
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
                <EquipArt entry={pick().result} size={OUTCOME} />
                <Text class="max-w-32 truncate text-[11px] font-semibold leading-4 text-foreground">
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
