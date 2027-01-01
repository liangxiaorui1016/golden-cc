import { computed, signal, Scroll, View } from "nsh";
import type { OfficialSeason } from "../../data/types";
import { EntityDialog } from "../EntityDialog";
import { EquipCardGrid } from "./EquipCardGrid";
import { EquipFilters } from "./EquipFilters";
import { EquipMatrixGrid } from "./EquipMatrix";
import { EquipResult, type EquipPick } from "./EquipResult";
import { ALL_TAB, equipTabs, filterEquips } from "./catalog";
import { equipMatrix } from "./matrix";

export function EquipQuickView(props: { season: OfficialSeason }) {
  const selected = signal<{ row: number; col: number } | null>(null);
  const tab = signal(ALL_TAB);
  const query = signal("");
  const matrix = computed(() => equipMatrix(props.season));
  const tabs = computed(() => equipTabs(props.season));
  const cards = computed(() => filterEquips(props.season, tab(), query()));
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
    <View class="min-h-0 min-w-0 flex-1">
      <Scroll class="flex-1" contentClass="flex-col gap-3 px-6 pt-1 pb-6" fadingEdgeLength={12}>
        <EquipMatrixGrid
          matrix={matrix()}
          picked={selected()}
          onSelect={(row, col) => selected.set({ row, col })}
        />
        <EquipResult pick={pick()} />
        <EquipFilters
          tabs={tabs()}
          tab={tab()}
          query={query()}
          onTab={(value) => tab.set(value)}
          onQuery={(value) => query.set(value)}
        />
        <EquipCardGrid entries={cards()} />
      </Scroll>
      <EntityDialog />
    </View>
  );
}
