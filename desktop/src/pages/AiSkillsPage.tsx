/** AI Skills：游戏美术卡片 + 进入技能页分析，悬浮预览完整提示词。 */
import { resource, Scroll, Text, View } from "nsh";
import { Button, HoverCard, Icon } from "nsh-ui";
import { aiScheduleTimeText, aiSkillsVersion, aiSkillStates, type AiSkillState } from "../data/aiRun";
import { activePlatform, platformAiSkills, platformSeasonData } from "../data/platform";
import { AiArtIcon } from "../components/AiArtIcon";
import { PageHeader } from "../ui/PageHeader";
import { PageEnter } from "../ui/PageEnter";
import { goAiSkill } from "../store";

const STAMP_LENGTH = 16;
const STAMP_START = 5;

function stampShort(at: string): string {
  return at.length >= STAMP_LENGTH ? at.slice(STAMP_START, STAMP_LENGTH) : at;
}

function statusText(state: AiSkillState | null): string {
  if (!state) return "";
  const parts: string[] = [];
  if (state.scheduleOn) parts.push(`每天 ${aiScheduleTimeText(state.scheduleTime)}`);
  const at = state.results.length > 0 ? state.results[0].at.trim() : "";
  if (at !== "") parts.push(`上次分析 ${stampShort(at)}`);
  return parts.join(" · ");
}

export function AiSkillsPage() {
  const seasonRes = resource(() => activePlatform(), async (_platform, { signal }) => platformSeasonData(signal));
  const statesRes = resource(
    () => `${activePlatform()}:${aiSkillsVersion()}`,
    async () => aiSkillStates(),
  );
  const skills = () => platformAiSkills();
  const season = () => seasonRes() ?? null;
  const stateOf = (id: string) => statesRes()?.[id] ?? null;
  return (
    <PageEnter>
      <PageHeader title="AI Skills" eyebrow="AI · 技能" />
      <Scroll class="flex-1" contentClass="gap-4 px-6 pb-6" fadingEdgeLength={12}>
        <View class="flex-row flex-wrap gap-4">
          <Each of={skills()} key={(skill) => skill.id}>
            {(skill) => (
              <HoverCard
                class="w-96"
                openDelay={180}
                closeDelay={120}
                placement="right"
                align="start"
                trigger={
                  <Button
                    variant="ghost"
                    size="sm"
                    accessibilityLabel={`进入${skill().name}技能页`}
                    onPress={() => goAiSkill(skill().id)}
                    class="h-auto min-w-[300px] flex-1 flex-row items-center gap-4 rounded-2xl border border-border bg-card p-4 text-left transition-colors duration-150 hover:border-gold/50 hover:bg-muted/60 active:opacity-90 motion-reduce:transition-none"
                  >
                    <AiArtIcon art={skill().art} season={season()} size={56} />
                    <View class="min-w-0 flex-1 gap-1">
                      <Text class="truncate text-sm font-semibold text-foreground">{skill().name}</Text>
                      <Text class="truncate text-xs text-muted-foreground">{skill().summary}</Text>
                      <If when={statusText(stateOf(skill().id)) !== ""}>
                        <Text class="truncate text-[11px] text-muted-foreground">
                          {statusText(stateOf(skill().id))}
                        </Text>
                      </If>
                    </View>
                    <Icon name="chevron-right" size="sm" class="text-muted-foreground" />
                  </Button>
                }
              >
                <View class="w-full gap-2">
                  <Text class="text-sm font-semibold text-foreground">{skill().name}</Text>
                  <Text class="text-xs leading-relaxed text-muted-foreground">{skill().prompt}</Text>
                </View>
              </HoverCard>
            )}
          </Each>
        </View>
      </Scroll>
    </PageEnter>
  );
}
