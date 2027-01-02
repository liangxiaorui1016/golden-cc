import { Overlay, Text, View } from "nsh";
import { DebugDialog } from "./DebugDialog";
import { dragPoint, dragStart, pickedRegion, rootMouseMove, rootMouseUp } from "./session";
import { annotations, screenKey, toggleAnnotation, type Annotation } from "./store";

const STRIP = 2;
const PIN_SIZE = 22;
const PIN_RADIUS = PIN_SIZE / 2;
const TRACK = { onMouseMove: rootMouseMove, onMouseUp: rootMouseUp };
const CYCLE = ["chart-1", "chart-2", "chart-3", "chart-4", "chart-5", "gold", "destructive", "up"];

function cycleClass(prefix: string, index: number): string {
  return `${prefix}-${CYCLE[index % CYCLE.length]}`;
}

export function DebugLayer() {
  const bandX = () => {
    const s = dragStart();
    const c = dragPoint();
    return s && c ? Math.round(Math.min(s.x, c.x)) : 0;
  };
  const bandY = () => {
    const s = dragStart();
    const c = dragPoint();
    return s && c ? Math.round(Math.min(s.y, c.y)) : 0;
  };
  const bandW = () => {
    const s = dragStart();
    const c = dragPoint();
    return s && c ? Math.round(Math.abs(c.x - s.x)) : 0;
  };
  const bandH = () => {
    const s = dragStart();
    const c = dragPoint();
    return s && c ? Math.round(Math.abs(c.y - s.y)) : 0;
  };
  const pins = () => annotations().filter((a) => a.screen === screenKey());
  return (
    <>
      <If when={dragStart() !== null && dragPoint() !== null}>
        {() => (
          <Overlay style={{ left: bandX(), top: bandY() }}>
            <View {...TRACK} class="border-2 border-primary bg-primary/20" style={{ width: Math.max(bandW(), 2), height: Math.max(bandH(), 2) }} />
          </Overlay>
        )}
      </If>
      <Each of={pins()} key={(a) => a.id}>
        {(a, index) => (
          <>
            <SavedBox annotation={a} index={index} />
            <Pin annotation={a} index={index} />
          </>
        )}
      </Each>
      <DebugDialog />
    </>
  );
}

function SavedBox(props: { annotation: () => Annotation; index: () => number }) {
  const a = props.annotation();
  const w = Math.round(a.w);
  const h = Math.round(a.h);
  const fill = cycleClass("bg", props.index());
  return (
    <Overlay style={{ left: Math.round(a.x), top: Math.round(a.y) }}>
      <View {...TRACK} testID={`debug-box-${props.index()}`} class={`absolute ${fill}`} style={{ left: 0, top: 0, width: w, height: STRIP }} />
      <View {...TRACK} class={`absolute ${fill}`} style={{ left: 0, top: h - STRIP, width: w, height: STRIP }} />
      <View {...TRACK} testID={`debug-box-${props.index()}-side`} class={`absolute ${fill}`} style={{ left: 0, top: 0, width: STRIP, height: h }} />
      <View {...TRACK} class={`absolute ${fill}`} style={{ left: w - STRIP, top: 0, width: STRIP, height: h }} />
    </Overlay>
  );
}

function Pin(props: { annotation: () => Annotation; index: () => number }) {
  const a = props.annotation();
  return (
    <Overlay style={{ left: Math.round(a.x) - PIN_RADIUS, top: Math.round(a.y) - PIN_RADIUS }}>
      <View
        {...TRACK}
        testID={`debug-pin-${props.index()}`}
        class={`h-[22px] w-[22px] items-center justify-center rounded-full ${cycleClass("bg", props.index())} ${
          a.status === "done" ? "opacity-50" : ""
        }`}
        accessibilityLabel={`批注 ${props.index() + 1}：${a.status === "open" ? "待处理" : "已完成"}`}
        accessibilityState={{ checked: a.status === "done" }}
        onPress={() => toggleAnnotation(a.id)}
      >
        <Text class="text-[10px] font-bold text-background">{props.index() + 1}</Text>
      </View>
    </Overlay>
  );
}
