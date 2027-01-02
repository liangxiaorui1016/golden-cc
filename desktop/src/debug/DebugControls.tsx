import { cleanup, Clipboard, Overlay, Scroll, signal, Text, View } from "nsh";
import type { ViewRef } from "nsh";
import { Button, Dialog, DialogClose, DialogContent, DialogFooter, DialogTitle, Icon, toast } from "nsh-ui";
import { debugMode, setDebugMode } from "./mode";
import { exporting, runExport } from "./export";
import { annotations, clearScreenAnnotations, screenKey, toMarkdown } from "./store";

const menuOpen = signal(false);
const markdownOpen = signal(false);
const confirmingClear = signal(false);
const anchorRef = signal<ViewRef | null>(null);

export function DebugControls() {
  cleanup(() => {
    menuOpen.set(false);
    markdownOpen.set(false);
    confirmingClear.set(false);
  });
  return (
    <View
      class="flex-row items-center pr-1"
      ref={(node: ViewRef) => anchorRef.set(node)}
    >
      <If when={debugMode() && !exporting()}>
        {() => (
          <Button
            variant="ghost"
            size="sm"
            iconOnly
            testID="debug-menu"
            accessibilityLabel="Debug 批注菜单"
            class="h-8 w-8 rounded-lg p-0"
            onPress={() => menuOpen.update((v) => !v)}
          >
            <Icon name="ellipsis" size="sm" class="text-muted-foreground" />
          </Button>
        )}
      </If>
      <If when={!exporting()}>
        {() => (
          <Button
            variant="ghost"
            size="sm"
            iconOnly
            testID="debug-toggle"
            accessibilityLabel={debugMode() ? "关闭 Debug 批注" : "开启 Debug 批注"}
            class="h-8 w-8 rounded-lg p-0"
            onPress={() => setDebugMode(!debugMode())}
            onContextMenu={() => menuOpen.set(true)}
          >
            <Icon name="activity" size="sm" class={debugMode() ? "text-primary" : "text-muted-foreground"} />
          </Button>
        )}
      </If>
      <If when={menuOpen() && anchorRef() !== null}>
        {() => (
          <Overlay
            anchor={anchorRef()}
            placement="bottom"
            align="end"
            offset={6}
            onPressOutside={() => menuOpen.set(false)}
            onCancel={() => menuOpen.set(false)}
          >
            <View testID="debug-menu-list" class="min-w-44 flex-col gap-1 rounded-xl border border-border bg-card p-1.5">
              <Button
                variant="ghost"
                size="sm"
                testID="debug-export"
                class="justify-start"
                onPress={() => {
                  menuOpen.set(false);
                  void runExportFlow();
                }}
              >
                导出
              </Button>
              <Button
                variant="ghost"
                size="sm"
                testID="debug-show-markdown"
                class="justify-start"
                onPress={() => {
                  menuOpen.set(false);
                  markdownOpen.set(true);
                }}
              >
                显示全文
              </Button>
              <Button
                variant="ghost"
                size="sm"
                testID="debug-copy"
                class="justify-start"
                onPress={() => {
                  menuOpen.set(false);
                  void copyMarkdown();
                }}
              >
                复制 Markdown
              </Button>
              <Button
                variant="ghost"
                size="sm"
                testID="debug-clear"
                class="justify-start"
                onPress={() => {
                  menuOpen.set(false);
                  confirmingClear.set(true);
                }}
              >
                清空当前界面
              </Button>
            </View>
          </Overlay>
        )}
      </If>
      <Dialog
        open={markdownOpen()}
        onOpenChange={({ open }) => {
          if (!open) markdownOpen.set(false);
        }}
      >
        <DialogContent class="w-[560px]">
          <DialogTitle>批注 Markdown</DialogTitle>
          <Scroll class="max-h-[400px]" contentClass="pr-1">
            <View class="rounded-lg border border-border bg-background p-2" selectable={true}>
              <Text testID="debug-markdown" class="text-[11px] leading-4 text-muted-foreground">
                {toMarkdown()}
              </Text>
            </View>
          </Scroll>
          <DialogFooter>
            <DialogClose>关闭</DialogClose>
            <Button size="sm" onPress={() => void copyMarkdown()}>
              复制 Markdown
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
      <Dialog
        open={confirmingClear()}
        onOpenChange={({ open }) => {
          if (!open) confirmingClear.set(false);
        }}
      >
        <DialogContent class="w-80">
          <DialogTitle>清空当前界面的批注？</DialogTitle>
          <DialogFooter>
            <DialogClose>取消</DialogClose>
            <Button
              variant="destructive"
              size="sm"
              testID="debug-clear-confirm"
              onPress={() => {
                confirmingClear.set(false);
                clearScreenAnnotations(screenKey());
              }}
            >
              清空
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </View>
  );
}

async function copyMarkdown() {
  const md = toMarkdown();
  if (!md) {
    toast("当前没有批注");
    return;
  }
  const result = await Clipboard.write({ text: md }).catch(() => "failed" as const);
  toast(result === "failed" ? "复制失败" : "已复制批注 Markdown");
}

async function runExportFlow() {
  try {
    const path = await runExport();
    console.log(`[export-ok] ${path}`);
    toast(`已导出到 ${path}`);
  } catch (e) {
    console.log(`[export-fail] ${(e as Error).message}`);
    toast(`导出失败：${(e as Error).message}`);
  }
}
