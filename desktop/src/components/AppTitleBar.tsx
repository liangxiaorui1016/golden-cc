/** 自绘窗口标题栏：品牌区与侧边栏同色，右侧是应用自己的最小化 / 最大化 / 关闭按钮。 */
import { Image, signal, View, type JSX } from "nsh";
import { Button, Icon } from "nsh-ui";
import { TitleBar } from "nsh/base";
import { currentWindow, windowState } from "nsh/desktop";
import { DebugControls } from "../debug/DebugControls";
import logo from "../../assets/jcc-logo.png";
import { sidebarCollapsed, toggleSidebar } from "../store";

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
  const hovered = signal(false);

  return (
    <TitleBar class="h-10 flex-none items-stretch border-b border-border bg-background">
      <View class={`h-10 flex-none flex-row items-center bg-sidebar px-3 ${sidebarCollapsed() ? "w-14" : "w-52"}`}>
        <Button
          variant="ghost"
          size="sm"
          iconOnly
          accessibilityLabel={sidebarCollapsed() ? "展开侧边栏" : "收起侧边栏"}
          onPress={() => {
            hovered.set(false);
            toggleSidebar();
          }}
          onMouseEnter={() => hovered.set(true)}
          onMouseLeave={() => hovered.set(false)}
          class="group h-8 w-8 flex-none rounded-lg p-0"
        >
          <View
            class={`relative h-7 w-7 items-center justify-center motion-safe:transition-transform motion-safe:duration-150 motion-safe:ease-out group-active:scale-[0.8] ${
              hovered() ? "scale-[0.88]" : ""
            }`}
          >
            <Image
              src={logo}
              accessible={false}
              class={`absolute h-7 w-7 object-contain motion-safe:transition-opacity motion-safe:duration-150 ${
                hovered() ? "opacity-0" : "opacity-100"
              }`}
            />
            <View
              class={`absolute h-5 w-5 items-center justify-center motion-safe:transition-opacity motion-safe:duration-150 ${
                hovered() ? "opacity-100" : "opacity-0"
              }`}
            >
              <View class="h-4 w-5 flex-row overflow-hidden rounded-[4px] border-2 border-muted-foreground">
                <View class="h-full w-[5px] border-r-2 border-muted-foreground" />
              </View>
            </View>
          </View>
        </Button>
      </View>

      <View testID="titlebar-space" class="min-w-0 flex-1" />

      <DebugControls />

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
