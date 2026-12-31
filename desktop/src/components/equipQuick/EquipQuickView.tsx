import { computed, signal, View } from "nsh";
import type { OfficialSeason } from "../../data/types";
import { EntityDialog } from "../EntityDialog";
import { EquipMatrixGrid } from "./EquipMatrix";
import { EquipResult } from "./EquipResult";
import { equipMatrix } from "./matrix";

export function EquipQuickView(props: { season: OfficialSeason }) {
  const selected = signal<{ row: number; col: number } | null>(null);
  const matrix = computed(() => equipMatrix(props.season));
  const picked = computed(() => {
    const pick = selected();
    if (!pick) return null;
    const current = matrix();
    const first = current.basics[pick.row];
    const second = current.basics[pick.col];
    const result = current.cells[pick.row]?.[pick.col] ?? null;
    if (!first || !second || !result) return null;
    return { first, second, result };
  });
  return (
    <View class="min-h-0 flex-1">
      <EquipMatrixGrid
        matrix={matrix()}
        picked={selected()}
        onSelect={(row, col) => selected.set({ row, col })}
      />
      <View class="h-28 flex-none items-center justify-center px-6 pb-6">
        <If when={picked()}>
          {(pick) => <EquipResult first={pick().first} second={pick().second} result={pick().result} />}
        </If>
      </View>
      <EntityDialog />
    </View>
  );
}
