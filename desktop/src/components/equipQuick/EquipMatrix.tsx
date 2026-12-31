import { signal, Text, View } from "nsh";
import { HoverCard } from "nsh-ui";
import type { OfficialSeasonEntry } from "../../data/types";
import { EquipArt } from "./EquipArt";
import type { EquipMatrix } from "./matrix";

const GAP = 6;
const PAD = 12;
const MAX_CELL = 46;
const MIN_CELL = 26;

function fitCell(width: number, height: number, count: number): number {
  if (width <= 0 || height <= 0) return MAX_CELL;
  const slots = count + 1;
  const usable = Math.min(width, height) - GAP * (slots - 1) - PAD * 2;
  const raw = Math.floor(usable / slots);
  if (!Number.isFinite(raw) || raw <= 0) return MIN_CELL;
  return Math.max(MIN_CELL, Math.min(MAX_CELL, raw));
}

function cellClass(picked: boolean): string {
  const base = "flex-1 items-center justify-center rounded-xl border-2 transition-colors duration-150 motion-reduce:transition-none";
  return picked ? `${base} border-gold bg-gold/10` : `${base} border-transparent hover:border-gold/40 hover:bg-muted/40`;
}

function MatrixCell(props: {
  first: OfficialSeasonEntry;
  second: OfficialSeasonEntry;
  result: OfficialSeasonEntry | null;
  size: number;
  picked: boolean;
  onPress: () => void;
}) {
  return (
    <View class="flex-none" style={{ width: props.size, height: props.size }}>
      <If when={props.result}>
        {(result) => (
          <HoverCard
            openDelay={140}
            closeDelay={80}
            placement="right"
            align="start"
            class="w-auto"
            trigger={
              <View
                role="button"
                class={cellClass(props.picked)}
                accessibilityLabel={`${props.first.name}加${props.second.name}合成${result().name}`}
                onPress={() => props.onPress()}
              >
                <EquipArt entry={result()} size={props.size - 8} />
              </View>
            }
          >
            <View class="flex-row items-center gap-2">
              <EquipArt entry={result()} size={32} />
              <Text class="text-sm font-medium text-foreground">{result().name}</Text>
            </View>
          </HoverCard>
        )}
      </If>
    </View>
  );
}

export function EquipMatrixGrid(props: {
  matrix: EquipMatrix;
  picked: { row: number; col: number } | null;
  onSelect: (row: number, col: number) => void;
}) {
  const width = signal(0);
  const height = signal(0);
  const basics = () => props.matrix.basics;
  const cell = () => fitCell(width(), height(), basics().length);
  const indexes = () => basics().map((_, index) => index);
  const pickedAt = (row: number, col: number) => {
    const pick = props.picked;
    return !!pick && pick.row === row && pick.col === col;
  };
  return (
    <View
      class="min-h-0 flex-1 items-center justify-center"
      onLayout={(event) => {
        width.set(event.bounds.size.width);
        height.set(event.bounds.size.height);
      }}
    >
      <View class="rounded-2xl border border-border bg-card p-3" style={{ gap: GAP }}>
        <View class="flex-row items-center" style={{ gap: GAP }}>
          <View class="flex-none" style={{ width: cell(), height: cell() }} />
          <Each of={basics()} key={(entry) => entry.id}>
            {(entry) => <EquipArt entry={entry()} size={cell()} />}
          </Each>
        </View>
        <Each of={indexes()} key={(index) => index}>
          {(row) => (
            <View class="flex-row items-center" style={{ gap: GAP }}>
              <EquipArt entry={basics()[row()]} size={cell()} />
              <Each of={indexes()} key={(index) => index}>
                {(col) => (
                  <MatrixCell
                    first={basics()[row()]}
                    second={basics()[col()]}
                    result={props.matrix.cells[row()]?.[col()] ?? null}
                    size={cell()}
                    picked={pickedAt(row(), col())}
                    onPress={() => props.onSelect(row(), col())}
                  />
                )}
              </Each>
            </View>
          )}
        </Each>
      </View>
    </View>
  );
}
