/** 自绘窗口标题栏：品牌区与侧边栏同色，右侧是应用自己的最小化 / 最大化 / 关闭按钮。 */
import { Text, View, type JSX } from "nsh";
import { Icon } from "nsh-ui";
import { TitleBar } from "nsh/base";
import { currentWindow, windowState } from "nsh/desktop";

function ControlButton(props: { control: "minimize" | "maximize" | "close"; label: string; children: JSX.Element }) {
  return (
    <View
      desktop={{ windowControl: props.control }}
      accessibilityLabel={props.label}
      class="h-10 w-11 items-center justify-center transition-colors duration-100 hover:bg-muted active:bg-muted motion-reduce:transition-none"
    >
      {props.children}
    </View>
  );
}

export function AppTitleBar() {
  const win = currentWindow();
  // 系统标题栏隐藏，整条由应用绘制；系统窗口按钮也由应用绘制。
  win.set({ titleBar: { style: "hidden", height: 40, controls: "app" } });
  const maximized = () => windowState()?.mode === "maximized";

  return (
    <TitleBar class="h-10 flex-none items-stretch border-b border-border bg-background">
      <View class="h-full w-52 flex-none flex-row items-center gap-2 bg-sidebar px-3">
        <View
          class="items-center justify-center bg-primary"
          style={{ width: 20, height: 22, clipPath: "polygon(50% 0%, 100% 25%, 100% 75%, 50% 100%, 0% 75%, 0% 25%)" }}
        >
          <Text class="text-xs font-semibold text-primary-foreground">铲</Text>
        </View>
        <Text class="truncate text-sm font-semibold text-sidebar-foreground">金铲铲助手</Text>
        <Text class="flex-none text-xs text-muted-foreground">v0.3.0</Text>
      </View>

      <View class="min-w-0 flex-1" />

      <View class="flex-row items-stretch">
        <ControlButton control="minimize" label="最小化">
          <Icon name="minus" size="xs" class="text-muted-foreground" />
        </ControlButton>
        <ControlButton control="maximize" label={maximized() ? "还原窗口" : "最大化"}>
          <If
            when={maximized()}
            else={<View class="h-[10px] w-[10px] border border-muted-foreground" />}
          >
            <Icon name="copy" size="xs" class="text-muted-foreground" />
          </If>
        </ControlButton>
        <ControlButton control="close" label="关闭窗口">
          <Icon name="x" size="xs" class="text-muted-foreground" />
        </ControlButton>
      </View>
    </TitleBar>
  );
}
