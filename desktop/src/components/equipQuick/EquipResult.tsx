import { Text, View } from "nsh";
import { Button } from "nsh-ui";
import { openEntity } from "../../data/entity";
import type { OfficialSeasonEntry } from "../../data/types";
import { EquipArt } from "./EquipArt";

export function EquipResult(props: {
  first: OfficialSeasonEntry;
  second: OfficialSeasonEntry;
  result: OfficialSeasonEntry;
}) {
  const picture = () => props.result.picture || props.result.icon;
  return (
    <View class="flex-row items-center justify-center gap-3 rounded-2xl border border-border bg-card px-4 py-2">
      <EquipArt entry={props.first} size={56} />
      <Text class="text-xl leading-none text-muted-foreground">+</Text>
      <EquipArt entry={props.second} size={56} />
      <Text class="text-xl leading-none text-muted-foreground">=</Text>
      <Button
        variant="ghost"
        size="sm"
        class="h-auto flex-row items-center px-2 py-1"
        accessibilityLabel={`查看${props.result.name}`}
        onPress={() =>
          openEntity({
            kind: "equip",
            id: props.result.id,
            name: props.result.name,
            picture: picture(),
          })
        }
      >
        <View class="items-center gap-1">
          <EquipArt entry={props.result} size={64} />
          <Text class="max-w-28 truncate text-xs font-semibold text-foreground">{props.result.name}</Text>
        </View>
      </Button>
    </View>
  );
}
