import { computed, Scroll, signal, View } from "nsh";
import type { OfficialSeason } from "../../data/types";
import { EntityDialog } from "../EntityDialog";
import { EquipCardGrid } from "./EquipCardGrid";
import { EquipFilters } from "./EquipFilters";
import { EquipMatrixGrid } from "./EquipMatrix";
import { EquipResult, type EquipPick } from "./EquipResult";
import { ALL_TAB, equipTabs, filterEquips } from "./catalog";
import { BLOCK_GAP, COLUMN_GAP, matrixCellSize, matrixWidth } from "./layout";
import { equipMatrix } from "./matrix";

export function EquipQuickView(props: { season: OfficialSeason }) {
  const selected = signal<{ row: number; col: number } | null>(null);
  const tab = signal(ALL_TAB);
  const query = signal("");
  const rowWidth = signal(0);
  const rowHeight = signal(0);
  const matrix = computed(() => equipMatrix(props.season));
  const tabs = computed(() => equipTabs(props.season));
  const cards = computed(() => filterEquips(props.season, tab(), query()));
  const slots = () => matrix().basics.length;
  const cell = () => matrixCellSize(rowWidth(), rowHeight(), slots());
  const listWidth = () => matrixWidth(cell(), slots());
  const pick = computed<EquipPick | null>(() => {
    const chosen = selected();
    if (!chosen) return null;
    const current = matrix();
    const first = current.basics[chosen.row];
    const second = current.basics[chosen.col];
    const result = current.cells[chosen.row]?.[chosen.col] ?? null;
    if (!first || !second || !result) return null;
    return { first, second, result };
  });
  return (
    <View class="min-h-0 min-w-0 flex-1 flex-col px-6 pt-1 pb-6">
      <View
        testID="equip-columns"
        class="min-h-0 min-w-0 flex-1 flex-row"
        style={{ gap: COLUMN_GAP }}
        onLayout={(event) => {
          rowWidth.set(event.bounds.size.width);
          rowHeight.set(event.bounds.size.height);
        }}
      >
        <View class="min-h-0 flex-none flex-col justify-between" style={{ width: listWidth(), gap: BLOCK_GAP }}>
          <EquipMatrixGrid
            matrix={matrix()}
            cell={cell()}
            picked={selected()}
            onSelect={(row, col) => selected.set({ row, col })}
          />
          <EquipResult pick={pick()} />
        </View>
        <View testID="equip-list" class="min-h-0 min-w-0 flex-1 flex-col gap-3">
          <EquipFilters
            tabs={tabs()}
            tab={tab()}
            query={query()}
            onTab={(value) => tab.set(value)}
            onQuery={(value) => query.set(value)}
          />
          <Scroll class="min-h-0 flex-1" contentClass="flex-col pb-1" fadingEdgeLength={12}>
            <EquipCardGrid entries={cards()} />
          </Scroll>
        </View>
      </View>
      <EntityDialog />
    </View>
  );
}
