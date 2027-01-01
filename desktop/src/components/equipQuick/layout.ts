export const MATRIX_GAP = 4;
export const MATRIX_PAD = 8;
export const PANEL_BORDER = 2;
export const RESULT_HEIGHT = 88;
export const BLOCK_GAP = 8;
export const COLUMN_GAP = 16;
export const MIN_LIST_WIDTH = 320;
export const CELL_MIN = 32;
export const CELL_MAX = 56;

export function matrixCellSize(areaWidth: number, areaHeight: number, slots: number): number {
  const count = slots + 1;
  if (count <= 1) return CELL_MIN;
  const fixed = PANEL_BORDER + MATRIX_PAD * 2 + MATRIX_GAP * slots;
  const byHeight = (areaHeight - fixed - BLOCK_GAP - RESULT_HEIGHT) / count;
  const byWidth = (areaWidth - fixed - COLUMN_GAP - MIN_LIST_WIDTH) / count;
  const raw = Math.floor(Math.min(byHeight, byWidth));
  if (!Number.isFinite(raw) || raw <= 0) return CELL_MIN;
  return Math.max(CELL_MIN, Math.min(CELL_MAX, raw));
}

export function matrixWidth(cell: number, slots: number): number {
  return PANEL_BORDER + MATRIX_PAD * 2 + (slots + 1) * cell + MATRIX_GAP * slots;
}
