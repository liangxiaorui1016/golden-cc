import { Text, View } from "nsh";
import { HoverCard } from "nsh-ui";
import type { OfficialSeasonEntry } from "../../data/types";
import { EquipArt } from "./EquipArt";
import { MATRIX_GAP, MATRIX_PAD } from "./layout";
import type { EquipMatrix } from "./matrix";

const ART_INSET = 8;

function slotClass(lit: boolean, hover = false): string {
  const base =
    "flex-none items-center justify-center rounded-lg border-2 transition-colors duration-150 motion-reduce:transition-none";
  if (lit) return `${base} border-gold bg-gold/10`;
  return hover ? `${base} border-transparent hover:border-gold/40 hover:bg-muted/40` : `${base} border-transparent`;
}

function BasicCell(props: { entry: OfficialSeasonEntry; size: number; lit: boolean }) {
  return (
    <View class={slotClass(props.lit)} style={{ width: props.size, height: props.size }}>
      <EquipArt entry={props.entry} size={props.size - ART_INSET} />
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
                <EquipArt entry={result()} size={props.size - ART_INSET} />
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
  cell: number;
  picked: { row: number; col: number } | null;
  onSelect: (row: number, col: number) => void;
}) {
  const basics = () => props.matrix.basics;
  const size = () => props.cell;
  const indexes = () => basics().map((_, index) => index);
  const pickedRow = () => props.picked?.row ?? -1;
  const pickedCol = () => props.picked?.col ?? -1;
  return (
    <View
      class="flex-none items-center rounded-2xl border border-border bg-card"
      style={{ padding: MATRIX_PAD }}
    >
      <View class="items-start" style={{ gap: MATRIX_GAP }} testID="equip-matrix">
        <View class="flex-row items-center" style={{ gap: MATRIX_GAP }}>
          <View class="flex-none" style={{ width: size(), height: size() }} />
          <Each of={indexes()} key={(index) => `head-${index}`}>
            {(index) => <BasicCell entry={basics()[index()]} size={size()} lit={pickedCol() === index()} />}
          </Each>
        </View>
        <Each of={indexes()} key={(index) => `row-${index}`}>
          {(row) => (
            <View class="flex-row items-center" style={{ gap: MATRIX_GAP }}>
              <BasicCell entry={basics()[row()]} size={size()} lit={pickedRow() === row()} />
              <Each of={indexes()} key={(index) => `cell-${row()}-${index}`}>
                {(col) => (
                  <MatrixCell
                    first={basics()[row()]}
                    second={basics()[col()]}
                    result={props.matrix.cells[row()]?.[col()] ?? null}
                    size={size()}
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
