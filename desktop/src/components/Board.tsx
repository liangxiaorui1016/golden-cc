/** 4×7 站位棋盘：真实站位 row,col（row 1 在前排，row 4 在后排）。 */
import { Text, View } from "nsh";
import { Tooltip } from "nsh-ui";
import { HeroPortrait, type GearRef } from "./HeroPortrait";

export interface BoardUnit {
  key: string;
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

function cellClass(row: number, col: number): string {
  return (row + col) % 2 === 0 ? "bg-board-light" : "bg-board-dark";
}

export function Board(props: { units: BoardUnit[]; size?: number }) {
  const unitAt = (position: string) => props.units.find((unit) => unit.position === position);
  return (
    <View class="gap-1 rounded-xl border border-border bg-board-edge p-2">
      <Each of={ROWS} key={(row) => row}>
        {(row) => (
          <View class="flex-row items-center gap-1">
            <View class="w-4 items-center justify-center">
              <Text class="text-xs text-muted-foreground">{row()}</Text>
            </View>
            <Each of={COLS} key={(col) => col}>
              {(col) => {
                const position = () => `${row()},${col()}`;
                const unit = () => unitAt(position());
                return (
                  <View class={`h-20 flex-1 items-center justify-center rounded-md ${cellClass(row(), col())}`}>
                    <If when={unit()}>
                      {(item) => (
                        <View
                          tooltip={
                            <Tooltip>
                              {`${item().name}${item().price ? ` · ${item().price}费` : ""}${item().isCarry ? " · 主C" : ""}`}
                            </Tooltip>
                          }
                        >
                          <HeroPortrait
                            name={item().name}
                            picture={item().picture ?? undefined}
                            price={item().price ?? undefined}
                            star={item().star ?? undefined}
                            items={item().items ?? []}
                            size={props.size ?? 44}
                          />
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
  );
}
