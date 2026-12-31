/** 关于：应用信息、功能一览与使用说明。 */
import { Image, Scroll, Text, View } from "nsh";
import { PageHeader } from "../ui/PageHeader";
import { Panel, SectionHeader } from "../ui/Panel";
import { StatStrip } from "../ui/StatStrip";
import logo from "../../assets/jcc-logo.png";
import { PageEnter } from "../ui/PageEnter";

const FEATURES: { title: string; desc: string }[] = [
  { title: "阵容排行", desc: "梯队、均排、前四率与核心英雄，卡片 / 表格双视图。" },
  { title: "数据检索", desc: "按英雄、装备、羁绊、海克斯组合反查阵容。" },
  { title: "推荐阵容", desc: "分阶段站位、海克斯推荐、阵容码与运营攻略。" },
  { title: "资料库", desc: "英雄、装备、海克斯、羁绊的图标、说明与统计。" },
  { title: "版本变动", desc: "两个版本之间新增、移除与数值调整的结构化对照。" },
  { title: "我的数据", desc: "微信扫码登录后查看段位、场次与近期对局。" },
  { title: "公告与收藏", desc: "版本公告阅读，阵容与推荐阵容本地收藏。" },
];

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
          <Text class="max-w-2xl text-[15px] leading-6 text-muted-foreground">
            面向金铲铲之战（国服）的桌面辅助工具：把阵容排行、数据检索、推荐阵容、资料库、公告与个人数据放在一个窗口里。
          </Text>
        </Panel>

        <StatStrip
          items={[
            { label: "版本", value: "0.3.0" },
            { label: "构建", value: "3" },
            { label: "界面语言", value: "简体中文" },
            { label: "收藏与登录", value: "仅保存在本机" },
          ]}
        />

        <Panel class="gap-3 p-4">
          <SectionHeader title="功能一览" hint={`${FEATURES.length} 项`} />
          <View class="flex-row flex-wrap gap-4">
            <Each of={FEATURES} key={(feature) => feature.title}>
              {(feature) => (
                <View class="min-w-[260px] flex-1 gap-0.5 rounded-lg border border-border bg-background px-3 py-2.5">
                  <Text class="text-sm font-medium text-foreground">{feature().title}</Text>
                  <Text class="text-xs leading-relaxed text-muted-foreground">{feature().desc}</Text>
                </View>
              )}
            </Each>
          </View>
        </Panel>

        <Panel class="gap-2 p-4">
          <SectionHeader title="使用说明" />
          <Text class="max-w-2xl text-[15px] leading-6 text-muted-foreground">
            本工具只做公开数据的整理与查询，不修改游戏客户端，也不提供自动操作或代练功能。统计数据为公开样本口径，仅供参考，不代表实际对局结果。
          </Text>
          <Text class="max-w-2xl text-[15px] leading-6 text-muted-foreground">
            收藏与登录信息只保存在本机；退出登录会清除本机会话与角色绑定。
          </Text>
        </Panel>
      </Scroll>
    </PageEnter>
  );
}
