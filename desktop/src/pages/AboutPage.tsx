/** 关于：应用信息。 */
import { Image, Scroll, Text, View } from "nsh";
import { PageHeader } from "../ui/PageHeader";
import { Panel } from "../ui/Panel";
import { StatStrip } from "../ui/StatStrip";
import logo from "../../assets/jcc-logo.png";
import { PageEnter } from "../ui/PageEnter";

export function AboutPage() {
  return (
    <PageEnter>
      <PageHeader title="关于" eyebrow="更多" subtitle="金铲铲助手 v0.3.0" />
      <Scroll class="flex-1" contentClass="gap-4 px-6 pb-6" fadingEdgeLength={12}>
        <Panel class="gap-4 p-5">
          <View class="flex-row items-center gap-3">
            <Image src={logo} accessible={false} class="h-12 w-12 flex-none object-contain" />
            <View class="min-w-0 flex-1 gap-0.5">
              <Text class="text-lg font-semibold text-foreground">金铲铲助手</Text>
              <Text class="text-sm text-muted-foreground">Windows 桌面 · 简体中文</Text>
            </View>
          </View>
          <Text class="text-sm leading-relaxed text-muted-foreground">
            金铲铲之战（国服）的数据查询工具，只读公开数据，不修改游戏。
          </Text>
        </Panel>

        <StatStrip
          items={[
            { label: "版本", value: "0.3.0" },
            { label: "构建", value: "3" },
            { label: "界面语言", value: "简体中文" },
          ]}
        />
      </Scroll>
    </PageEnter>
  );
}
