/** AI Skills：游戏美术卡片 + 点击复制提示词，悬浮预览完整提示词。 */
import { Clipboard, Image, resource, Scroll, Text, View } from "nsh";
import { Button, HoverCard, Icon, toast } from "nsh-ui";
import type { AiSkill } from "../data/ai";
import { activePlatform, platformAiSkills, platformSeasonData } from "../data/platform";
import type { OfficialSeason } from "../data/types";
import { AiArtIcon } from "../components/AiArtIcon";
import { PageHeader } from "../ui/PageHeader";
import { Panel } from "../ui/Panel";
import { goAiMcp } from "../store";
import logo from "../../assets/jcc-logo.png";
import { PageEnter } from "../ui/PageEnter";

function SkillCard(props: {
  skill: AiSkill;
  season: OfficialSeason | null;
  onCopy: (skill: AiSkill) => void;
}) {
  const skill = () => props.skill;
  return (
    <HoverCard
      class="w-96"
      openDelay={180}
      closeDelay={120}
      placement="bottom"
      align="start"
      trigger={
        <Button
          variant="ghost"
          size="sm"
          accessibilityLabel={`复制${skill().name}提示词`}
          onPress={() => props.onCopy(skill())}
          class="h-auto min-w-[300px] flex-1 flex-row items-center gap-4 rounded-2xl border border-border bg-card p-4 text-left transition-colors duration-150 hover:border-gold/50 hover:bg-muted/60 active:opacity-90 motion-reduce:transition-none"
        >
          <AiArtIcon art={skill().art} season={props.season} size={56} />
          <View class="min-w-0 flex-1 gap-1">
            <Text class="truncate text-sm font-semibold text-foreground">{skill().name}</Text>
            <Text class="truncate text-xs text-muted-foreground">{skill().summary}</Text>
          </View>
          <Icon name="copy" size="sm" class="text-muted-foreground" />
        </Button>
      }
    >
      <View class="w-full gap-2">
        <Text class="text-sm font-semibold text-foreground">{skill().name}</Text>
        <Text class="text-xs leading-relaxed text-muted-foreground">{skill().prompt}</Text>
        <Text class="text-xs text-muted-foreground">点击卡片复制提示词</Text>
      </View>
    </HoverCard>
  );
}

export function AiSkillsPage() {
  const seasonRes = resource(() => activePlatform(), async (_platform, { signal }) => platformSeasonData(signal));
  const skills = () => platformAiSkills();
  const season = () => seasonRes() ?? null;
  const copy = async (skill: AiSkill) => {
    try {
      const result = await Clipboard.writeText(skill.prompt);
      toast(result === "failed" ? "复制失败，请手动选择提示词" : "已复制提示词");
    } catch {
      toast("复制失败，请手动选择提示词");
    }
  };
  return (
    <PageEnter>
      <PageHeader title="AI Skills" eyebrow="AI · 技能" subtitle="点一下卡片，把提示词复制给 AI。" />
      <Scroll class="flex-1" contentClass="gap-4 px-6 pb-6" fadingEdgeLength={12}>
        <Panel class="flex-row items-center gap-3 p-3">
          <Image src={logo} accessible={false} class="h-9 w-9 flex-none object-contain" />
          <Text class="min-w-0 flex-1 text-[15px] leading-6 text-muted-foreground">
            先在 MCP 页接入数据，再复制提示词发送。
          </Text>
          <Button
            variant="outline"
            size="xs"
            iconEnd="chevron-right"
            accessibilityLabel="去 MCP 页"
            onPress={goAiMcp}
          >
            去 MCP
          </Button>
        </Panel>
        <View class="flex-row flex-wrap gap-4">
          <Each of={skills()} key={(skill) => skill.id}>
            {(skill) => <SkillCard skill={skill()} season={season()} onCopy={copy} />}
          </Each>
        </View>
      </Scroll>
    </PageEnter>
  );
}
