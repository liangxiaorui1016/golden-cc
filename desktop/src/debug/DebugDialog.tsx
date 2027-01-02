import { View } from "nsh";
import { Button, Dialog, DialogClose, DialogContent, DialogFooter, DialogTitle, Textarea } from "nsh-ui";
import { addAnnotation, screenKey, screenTitle } from "./store";
import { draft, pickedRegion } from "./session";

export function DebugDialog() {
  const region = () => pickedRegion();
  return (
    <Dialog
      open={region() !== null}
      onOpenChange={({ open }) => {
        if (!open) pickedRegion.set(null);
      }}
    >
      <DialogContent class="w-[420px]">
        <If when={region()}>
          {() => {
            const r = region();
            if (!r) return null;
            return (
              <View class="gap-3">
                <DialogTitle testID="debug-dialog-title">
                  批注 {screenTitle(screenKey())}（{r.x}, {r.y}）· {r.w}×{r.h}
                </DialogTitle>
                <Textarea
                  testID="debug-comment-input"
                  value={draft()}
                  onChange={({ value }) => draft.set(value)}
                  placeholder="这处有什么问题或建议？"
                  accessibilityLabel="批注内容"
                  autoFocus={true}
                />
                <DialogFooter>
                  <DialogClose>取消</DialogClose>
                  <Button size="sm" testID="debug-save" onPress={save}>
                    保存
                  </Button>
                </DialogFooter>
              </View>
            );
          }}
        </If>
      </DialogContent>
    </Dialog>
  );
}

function save() {
  const r = pickedRegion();
  if (!r) return;
  addAnnotation({ x: r.x, y: r.y, w: r.w, h: r.h, comment: draft().trim() });
  draft.set("");
  pickedRegion.set(null);
}
