import { View } from "nsh";
import type { OfficialSeasonEntry } from "../../data/types";
import { GameIcon } from "../GameIcon";

export function EquipArt(props: { entry: OfficialSeasonEntry; size: number }) {
  const source = () => props.entry.picture || props.entry.icon;
  return (
    <View role="image" accessibilityLabel={props.entry.name} class="flex-none items-center justify-center">
      <GameIcon name={props.entry.name} src={source()} size={props.size} />
    </View>
  );
}
