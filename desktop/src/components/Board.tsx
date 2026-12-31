/** 4×7 尖头六边形站位棋盘：真实站位 row,col（row 1 在前排，row 4 在后排）。 */
import { signal, Text, View } from "nsh";
import type { OfficialSeason } from "../data/types";
import { EntityHover } from "./EntityHover";
import { HEX_CLIP, HeroPortrait, type GearRef } from "./HeroPortrait";

export interface BoardUnit {
  key: string;
  id?: string;
  position?: string;
  name: string;
  picture?: string | null;
  price?: number | null;
  star?: number | null;
  isCarry?: boolean;
  items?: GearRef[];
}

const ROWS = [1, 2, 3, 4];
const COLS = [1, 2, 3, 4, 5, 6, 7];
/** 尖头六边形高宽比（2/√3）。 */
const HEX_RATIO = 1.1547;
/** 实测宽度前的默认格子宽度（也是外部显式 size 的缺省值）。 */
const DEFAULT_SIZE = 48;
/** 棋盘随面板宽度自适应，上限避免大屏上六边形过大。 */
const MAX_SIZE = 80;
const MIN_SIZE = 16;
const ROW_LABEL_WIDTH = 12;
const ROW_LABEL_GAP = 2;
/** 圆角容器的边框（1×2）+ 内边距（p-2 = 8×2）+ 行号列，占用的固定宽度。 */
const CHROME_WIDTH = 2 + 16 + ROW_LABEL_WIDTH + ROW_LABEL_GAP;

interface BoardMetrics {
  gap: number;
  hexH: number;
  rowStep: number;
  colStep: number;
  boardW: number;
  boardH: number;
  frame: number;
}

function metrics(size: number): BoardMetrics {
  const gap = Math.max(2, Math.round(size / 16));
  const hexH = Math.round(size * HEX_RATIO);
  const rowStep = Math.round(hexH * 0.75) + gap;
  const colStep = size + gap;
  return {
    gap,
    hexH,
    rowStep,
    colStep,
    boardW: COLS.length * colStep + colStep / 2,
    boardH: ROWS.length * rowStep + hexH - rowStep + gap,
    frame: Math.max(2, Math.round(size / 32)),
  };
}

/** 在给定可用宽度内取能完整容纳 4×7 棋盘的最大格子宽度。 */
function fitSize(width: number): number {
  if (width <= 0) return DEFAULT_SIZE;
  const available = width - CHROME_WIDTH;
  for (let size = MAX_SIZE; size >= MIN_SIZE; size -= 1) {
    if (metrics(size).boardW <= available) return size;
  }
  return MIN_SIZE;
}

function slotClass(row: number, col: number): string {
  return (row + col) % 2 === 0 ? "bg-board-light" : "bg-board-dark";
}

function UnitPortrait(props: { unit: BoardUnit; size: number }) {
  return (
    <HeroPortrait
      name={props.unit.name}
      picture={props.unit.picture ?? undefined}
      price={props.unit.price ?? undefined}
      star={props.unit.star ?? undefined}
      items={props.unit.items ?? []}
      size={props.size}
    />
  );
}

export function Board(props: {
  units: BoardUnit[];
  size?: number;
  season?: OfficialSeason | null;
  interactive?: boolean;
}) {
  // 面板宽度随窗口/布局变化：量一次外层可用宽度，再按六边形几何反推格子尺寸，
  // 避免固定小尺寸在宽面板里留下大片空白，也避免窄面板溢出。
  const available = signal(0);
  const size = () => {
    const fixed = props.size;
    if (fixed && fixed > 0) return fixed;
    return fitSize(available());
  };
  const m = () => metrics(size());
  const unitAt = (position: string) => props.units.find((unit) => unit.position === position);

  return (
    <View class="items-start" onLayout={(event) => available.set(event.bounds.size.width)}>
      <View class="rounded-xl border border-border bg-board-edge p-2">
        <View class="flex-row items-center" style={{ gap: ROW_LABEL_GAP }}>
          <View class="relative flex-none" style={{ width: ROW_LABEL_WIDTH, height: m().boardH }}>
            <Each of={ROWS} key={(row) => row}>
              {(row) => (
                <View
                  class="absolute items-center justify-center"
                  style={{
                    top: (row() - 1) * m().rowStep,
                    left: 0,
                    width: ROW_LABEL_WIDTH,
                    height: m().hexH,
                  }}
                >
                  <Text class="text-xs text-muted-foreground">{row()}</Text>
                </View>
              )}
            </Each>
          </View>
          <View class="relative flex-none" style={{ width: m().boardW, height: m().boardH }}>
            <Each of={ROWS} key={(row) => row}>
              {(row) => (
                <View
                  class="absolute flex-row items-center"
                  style={{
                    top: (row() - 1) * m().rowStep,
                    left: (row() - 1) % 2 === 1 ? m().colStep / 2 : 0,
                    gap: m().gap,
                    height: m().hexH,
                  }}
                >
                  <Each of={COLS} key={(col) => col}>
                    {(col) => {
                      const position = () => `${row()},${col()}`;
                      const unit = () => unitAt(position());
                      return (
                        <View class="relative flex-none" style={{ width: size(), height: m().hexH }}>
                          {/* 六边形外框 + 内凹槽底色 */}
                          <View
                            class="absolute bg-board-edge"
                            style={{ left: 0, top: 0, right: 0, bottom: 0, clipPath: HEX_CLIP }}
                          />
                          <View
                            class={`absolute ${slotClass(row(), col())}`}
                            style={{
                              left: m().frame,
                              top: m().frame,
                              right: m().frame,
                              bottom: m().frame,
                              clipPath: HEX_CLIP,
                            }}
                          />
                          <If when={unit()}>
                            {(item) => (
                              <View
                                class="absolute items-center justify-center"
                                style={{ left: 0, top: 0, right: 0, bottom: 0 }}
                              >
                                <If
                                  when={props.interactive !== false}
                                  else={<UnitPortrait unit={item()} size={size() - 4} />}
                                >
                                  <EntityHover
                                    season={props.season ?? null}
                                    entity={{
                                      kind: "hero",
                                      id: item().id,
                                      name: item().name,
                                      picture: item().picture,
                                      price: item().price,
                                    }}
                                    hint={item().isCarry ? "主C · 点击查看完整资料" : "点击查看完整资料"}
                                  >
                                    <UnitPortrait unit={item()} size={size() - 4} />
                                  </EntityHover>
                                </If>
                              </View>
                            )}
                          </If>
                        </View>
                      );
                    }}
                  </Each>
                </View>
              )}
            </Each>
          </View>
        </View>
      </View>
    </View>
  );
}
