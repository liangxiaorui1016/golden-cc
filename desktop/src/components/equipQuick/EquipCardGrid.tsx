import { signal, Text, View } from "nsh";
import { Empty, EmptyHeader, EmptyMedia, EmptyTitle, Icon } from "nsh-ui";
import { openEntity } from "../../data/entity";
import type { OfficialSeasonEntry } from "../../data/types";
import { GameIcon } from "../GameIcon";

const GAP = 10;
const MIN_CARD = 132;
const MIN_COLS = 2;
const MAX_COLS = 4;
const ICON = 48;

function cardColumns(width: number): number {
  if (width <= 0) return MIN_COLS;
  const cols = Math.floor((width + GAP) / (MIN_CARD + GAP));
  if (!Number.isFinite(cols) || cols < MIN_COLS) return MIN_COLS;
  return Math.min(MAX_COLS, cols);
}

function cardWidth(width: number, cols: number): number {
  if (width <= 0 || cols <= 0) return MIN_CARD;
  return Math.floor((width - GAP * (cols - 1)) / cols);
}

function EquipCard(props: { entry: OfficialSeasonEntry; width: number }) {
  const picture = () => props.entry.picture || props.entry.icon;
  return (
    <View
      role="button"
      testID="equip-card"
      accessibilityLabel={props.entry.name}
      class="flex-none items-center gap-1 rounded-xl border border-border bg-card px-2 py-2 transition-colors duration-150 hover:border-gold/50 hover:bg-muted/40 motion-reduce:transition-none"
      style={{ width: props.width }}
      onPress={() =>
        openEntity({
          kind: "equip",
          id: props.entry.id,
          name: props.entry.name,
          picture: picture(),
        })
      }
    >
      <GameIcon name={props.entry.name} src={picture()} size={ICON} />
      <Text class="w-full truncate text-center text-[11px] leading-4 text-muted-foreground">
        {props.entry.name}
      </Text>
    </View>
  );
}

export function EquipCardGrid(props: { entries: OfficialSeasonEntry[] }) {
  const width = signal(0);
  const entries = () => props.entries;
  const cols = () => cardColumns(width());
  const itemWidth = () => cardWidth(width(), cols());
  return (
    <View
      testID="equip-cards"
      class="w-full flex-none"
      onLayout={(event) => width.set(event.bounds.size.width)}
    >
      <If
        when={entries().length > 0}
        else={
          <Empty class="border border-dashed border-border">
            <EmptyHeader>
              <EmptyMedia variant="icon">
                <Icon name="search" />
              </EmptyMedia>
              <EmptyTitle>没有匹配的装备</EmptyTitle>
            </EmptyHeader>
          </Empty>
        }
      >
        <View class="flex-row flex-wrap" style={{ gap: GAP }}>
          <Each of={entries()} key={(entry) => entry.id}>
            {(entry) => <EquipCard entry={entry()} width={itemWidth()} />}
          </Each>
        </View>
      </If>
    </View>
  );
}
