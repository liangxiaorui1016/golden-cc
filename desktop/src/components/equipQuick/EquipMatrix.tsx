import { signal, Text, View } from "nsh";
import { HoverCard } from "nsh-ui";
import type { OfficialSeasonEntry } from "../../data/types";
import { EquipArt } from "./EquipArt";
import type { EquipMatrix } from "./matrix";

const GAP = 6;
const PAD = 12;
const MAX_CELL = 86;
const MIN_CELL = 32;

function fitCell(width: number, slots: number): number {
  if (width <= 0 || slots <= 1) return MIN_CELL;
  const usable = width - PAD * 2 - GAP * (slots - 1);
  const raw = Math.floor(usable / slots);
  if (!Number.isFinite(raw) || raw <= 0) return MIN_CELL;
  return Math.max(MIN_CELL, Math.min(MAX_CELL, raw));
}

function slotClass(lit: boolean, hover = false): string {
  const base =
    "flex-none items-center justify-center rounded-xl border-2 transition-colors duration-150 motion-reduce:transition-none";
  if (lit) return `${base} border-gold bg-gold/10`;
  return hover ? `${base} border-transparent hover:border-gold/40 hover:bg-muted/40` : `${base} border-transparent`;
}

function BasicCell(props: { entry: OfficialSeasonEntry; size: number; lit: boolean }) {
  return (
    <View class={slotClass(props.lit)} style={{ width: props.size, height: props.size }}>
      <EquipArt entry={props.entry} size={props.size - 8} />
    </View>
  );
}

function MatrixCell(props: {
  first: OfficialSeasonEntry;
  second: OfficialSeasonEntry;
  result: OfficialSeasonEntry | null;
  size: number;
  lit: boolean;
  onSelect: () => void;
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
                class={slotClass(props.lit, true)}
                accessibilityLabel={`${props.first.name}加${props.second.name}合成${result().name}`}
                onPress={() => props.onSelect()}
              >
                <EquipArt entry={result()} size={props.size - 8} />
              </View>
            }
          >
            <View class="flex-row items-center gap-2">
              <EquipArt entry={result()} size={36} />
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
  const basics = () => props.matrix.basics;
  const cell = () => fitCell(width(), basics().length + 1);
  const indexes = () => basics().map((_, index) => index);
  const pickedRow = () => props.picked?.row ?? -1;
  const pickedCol = () => props.picked?.col ?? -1;
  return (
    <View
      class="flex-none items-center rounded-2xl border border-border bg-card p-3"
      onLayout={(event) => width.set(event.bounds.size.width)}
    >
      <View class="items-start" style={{ gap: GAP }} testID="equip-matrix">
        <View class="flex-row items-center" style={{ gap: GAP }}>
          <View class="flex-none" style={{ width: cell(), height: cell() }} />
          <Each of={indexes()} key={(index) => `head-${index}`}>
            {(index) => <BasicCell entry={basics()[index()]} size={cell()} lit={pickedCol() === index()} />}
          </Each>
        </View>
        <Each of={indexes()} key={(index) => `row-${index}`}>
          {(row) => (
            <View class="flex-row items-center" style={{ gap: GAP }}>
              <BasicCell entry={basics()[row()]} size={cell()} lit={pickedRow() === row()} />
              <Each of={indexes()} key={(index) => `cell-${row()}-${index}`}>
                {(col) => (
                  <MatrixCell
                    first={basics()[row()]}
                    second={basics()[col()]}
                    result={props.matrix.cells[row()]?.[col()] ?? null}
                    size={cell()}
                    lit={pickedRow() === row() && pickedCol() === col()}
                    onSelect={() => props.onSelect(row(), col())}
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
