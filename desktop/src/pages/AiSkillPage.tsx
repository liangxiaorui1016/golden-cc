import { effect, resource, Scroll, signal, Text, View } from "nsh";
import { Button, Input, Select, Switch, Textarea, toast, type SelectItem } from "nsh-ui";
import { aiModelConfig, aiModelFilled } from "../data/aiModel";
import {
  AI_DEFAULT_SCHEDULE_TIME,
  AI_NO_CONFIG_MESSAGE,
  AI_SKILL_COMP_IDS,
  aiDateStamp,
  aiRankOrder,
  aiScheduleTimeText,
  aiScheduleTimeValid,
  aiSkillById,
  aiSkillInput,
  aiSkillPrompt,
  aiSkillsVersion,
  loadAiSkillState,
  resetAiSkillPrompt,
  runAiSkill,
  saveAiSkillDraft,
  saveAiSkillPrompt,
  saveAiSkillSchedule,
  type AiRunResult,
} from "../data/aiRun";
import { activePlatform, platformCompRank } from "../data/platform";
import type { CompSummary } from "../data/types";
import { PageEnter } from "../ui/PageEnter";
import { PageHeader } from "../ui/PageHeader";
import { Panel } from "../ui/Panel";
import { aiSkillRouteId, goAiSkills, goSettings } from "../store";

const BACK_LABEL = "返回 AI Skills";
const SKILL_EYEBROW = "AI · 技能";
const MISSING_TITLE = "没有找到这个技能";
const NO_RESULT_TEXT = "暂无分析结果";

function needsCompInput(id: string): boolean {
  return (AI_SKILL_COMP_IDS as readonly string[]).includes(id);
}

function resultsKey(items: readonly AiRunResult[]): string {
  return items.map((item) => `${item.at}|${item.err}|${item.text}`).join("\n");
}

function historySummary(item: AiRunResult): string {
  const text = item.err.trim() !== "" ? item.err : item.summary;
  return text.trim() === "" ? NO_RESULT_TEXT : text;
}

function BackButton() {
  return (
    <Button variant="ghost" size="sm" accessibilityLabel={BACK_LABEL} onPress={goAiSkills}>
      {BACK_LABEL}
    </Button>
  );
}

export function AiSkillPage() {
  const id = () => aiSkillRouteId();
  const skill = () => aiSkillById(id());

  const promptDraft = signal("");
  const handDraft = signal("");
  const scheduleOn = signal(false);
  const scheduleTime = signal(AI_DEFAULT_SCHEDULE_TIME);
  const compName = signal("");
  const results = signal<AiRunResult[]>([]);
  const lastRunDate = signal("");
  const running = signal(false);
  const viewing = signal(0);

  const loaded = resource(() => id(), async (skillId) => (skillId === "" ? null : loadAiSkillState(skillId)));
  const rankRes = resource(() => activePlatform(), async (_platform, { signal }) =>
    platformCompRank(signal, false),
  );

  const comps = (): CompSummary[] => {
    const outcome = rankRes();
    if (!outcome || !outcome.supported) return [];
    return outcome.data.comps ?? [];
  };
  const ranked = () => aiRankOrder(comps()).filter((comp) => comp.name.trim() !== "");
  const compItems = (): SelectItem[] => ranked().map((comp) => ({ value: comp.name, title: comp.name }));
  const compIdOf = (name: string): string => {
    for (const comp of comps()) {
      if (comp.name === name) return String(comp.compId);
    }
    return "";
  };

  const refreshResults = async (skillId: string) => {
    if (skillId === "") return;
    const state = await loadAiSkillState(skillId);
    if (id() !== skillId) return;
    if (resultsKey(state.results) === resultsKey(results()) && state.lastRunDate === lastRunDate()) return;
    results.set(state.results);
    lastRunDate.set(state.lastRunDate);
  };

  effect(() => {
    const current = skill();
    if (!current) return;
    promptDraft.set(current.prompt);
  });

  effect(() => {
    const state = loaded();
    const current = skill();
    if (!state || !current) return;
    promptDraft.set(aiSkillPrompt(current, state));
    handDraft.set(state.input);
    scheduleOn.set(state.scheduleOn);
    scheduleTime.set(state.scheduleTime);
    compName.set(state.compName);
    results.set(state.results);
    lastRunDate.set(state.lastRunDate);
    viewing.set(0);
  });

  effect(() => {
    const version = aiSkillsVersion();
    const skillId = id();
    if (version === 0 || skillId === "") return;
    void refreshResults(skillId);
  });

  effect(() => {
    const skillId = id();
    if (!needsCompInput(skillId)) return;
    if (!loaded()) return;
    if (compName().trim() !== "") return;
    const list = ranked();
    if (list.length === 0) return;
    const best = list[0];
    compName.set(best.name);
    void saveAiSkillDraft(skillId, { compId: String(best.compId), compName: best.name });
  });

  const chooseComp = (name: string) => {
    compName.set(name);
    void saveAiSkillDraft(id(), { compId: compIdOf(name), compName: name });
  };

  const setHand = (value: string) => {
    handDraft.set(value);
    void saveAiSkillDraft(id(), { input: value.trim() });
  };

  const toggleSchedule = (enabled: boolean) => {
    scheduleOn.set(enabled);
    void saveAiSkillSchedule(id(), { enabled, hhmm: scheduleTime() });
  };

  const setScheduleTime = (value: string) => {
    if (!aiScheduleTimeValid(value)) {
      scheduleTime.set(value);
      return;
    }
    const next = aiScheduleTimeText(value);
    scheduleTime.set(next);
    void saveAiSkillSchedule(id(), { enabled: scheduleOn(), hhmm: next });
  };

  const savePrompt = async () => {
    const current = skill();
    if (!current) return;
    const text = promptDraft().trim();
    await saveAiSkillPrompt(current.id, text === current.prompt ? "" : text);
    toast("已保存提示词");
  };

  const resetPrompt = async () => {
    const current = skill();
    if (!current) return;
    promptDraft.set(current.prompt);
    await resetAiSkillPrompt(current.id);
    toast("已恢复默认提示词");
  };

  const runNow = async () => {
    const current = skill();
    if (!current || running()) return;
    if (!aiModelFilled(aiModelConfig())) {
      toast(AI_NO_CONFIG_MESSAGE);
      return;
    }
    const prompt = promptDraft().trim() === "" ? current.prompt : promptDraft().trim();
    const input = aiSkillInput(current, {
      prompt: promptDraft().trim(),
      scheduleOn: scheduleOn(),
      scheduleTime: scheduleTime(),
      lastRunDate: lastRunDate(),
      compId: compIdOf(compName()),
      compName: compName(),
      input: handDraft().trim(),
      results: results(),
    });
    running.set(true);
    viewing.set(0);
    try {
      await runAiSkill(current.id, input, { prompt });
    } finally {
      await refreshResults(current.id);
      running.set(false);
    }
  };

  const currentResult = (): AiRunResult | null => {
    const list = results();
    if (list.length === 0) return null;
    const index = viewing();
    if (index < 0 || index >= list.length) return list[0];
    return list[index];
  };

  const todayText = () => (lastRunDate() === aiDateStamp(new Date()) ? "今日已分析" : "今日未分析");

  return (
    <PageEnter>
      <If
        when={skill()}
        else={
          <PageHeader
            title={MISSING_TITLE}
            eyebrow={SKILL_EYEBROW}
            actions={<BackButton />}
          />
        }
      >
        {(current) => (
          <View class="min-h-0 min-w-0 flex-1">
            <PageHeader
              title={current().name}
              eyebrow={SKILL_EYEBROW}
              subtitle={current().summary}
              actions={<BackButton />}
            />
            <Scroll class="flex-1" contentClass="gap-4 px-6 pb-6" fadingEdgeLength={12}>
              <Panel class="gap-3 p-5">
                <Text class="text-sm font-semibold text-foreground">提示词</Text>
                <Textarea
                  size="sm"
                  class="max-h-40"
                  placeholder={current().prompt}
                  accessibilityLabel="技能提示词"
                  value={promptDraft()}
                  onChange={({ value }) => promptDraft.set(value)}
                />
                <View class="flex-row items-center gap-2">
                  <Button size="sm" accessibilityLabel="保存提示词" onPress={savePrompt}>
                    保存提示词
                  </Button>
                  <Button variant="ghost" size="sm" accessibilityLabel="恢复默认" onPress={resetPrompt}>
                    恢复默认
                  </Button>
                </View>
              </Panel>
              <If when={needsCompInput(id())}>
                <Panel class="gap-3 p-5">
                  <Text class="text-sm font-semibold text-foreground">分析输入</Text>
                  <Text class="text-[13px] text-muted-foreground">分析阵容</Text>
                  <If
                    when={compItems().length > 0}
                    else={<Text class="text-[13px] text-muted-foreground">正在读取阵容…</Text>}
                  >
                    <Select
                      size="sm"
                      items={compItems()}
                      value={compName()}
                      placeholder="选择一套阵容"
                      searchable
                      searchPlaceholder="搜索阵容"
                      accessibilityLabel="选择分析阵容"
                      onChange={({ value }) => {
                        if (value) chooseComp(value);
                      }}
                    />
                  </If>
                </Panel>
              </If>
              <If when={id() === "reverse-comp"}>
                <Panel class="gap-3 p-5">
                  <Text class="text-sm font-semibold text-foreground">分析输入</Text>
                  <Text class="text-[13px] text-muted-foreground">我的英雄和装备</Text>
                  <Input
                    size="sm"
                    placeholder="例：娑娜、蒙多医生 / 蓝霸符、珠光护手"
                    accessibilityLabel="我的手牌"
                    value={handDraft()}
                    onChange={({ value }) => setHand(value)}
                  />
                </Panel>
              </If>
              <If when={id() === "review"}>
                <Panel class="gap-3 p-5">
                  <Text class="text-sm font-semibold text-foreground">分析输入</Text>
                  <Text class="text-[13px] text-muted-foreground">最近几局的名次和阵容</Text>
                  <Input
                    size="sm"
                    placeholder="例：1-娑娜95、3-琴女17 …"
                    accessibilityLabel="我的最近战绩"
                    value={handDraft()}
                    onChange={({ value }) => setHand(value)}
                  />
                </Panel>
              </If>
              <Panel class="gap-3 p-5">
                <Text class="text-sm font-semibold text-foreground">分析结果</Text>
                <If when={!aiModelFilled(aiModelConfig())}>
                  <View class="flex-row items-center gap-3">
                    <Text class="min-w-0 flex-1 text-[13px] text-muted-foreground">{AI_NO_CONFIG_MESSAGE}</Text>
                    <Button variant="outline" size="sm" accessibilityLabel="去设置" onPress={goSettings}>
                      去设置
                    </Button>
                  </View>
                </If>
                <View class="flex-row items-center gap-3">
                  <Button size="sm" accessibilityLabel="立即分析" disabled={running()} onPress={runNow}>
                    {running() ? "分析中…" : "立即分析"}
                  </Button>
                </View>
                <If
                  when={currentResult()}
                  else={<Text class="text-[13px] text-muted-foreground">{NO_RESULT_TEXT}</Text>}
                >
                  {(item) => (
                    <View class="gap-2">
                      <Text class="text-[13px] text-muted-foreground">最近一次结果</Text>
                      <View class="flex-row flex-wrap items-center gap-3">
                        <Text class="text-xs text-muted-foreground">{`分析时间 ${item().at}`}</Text>
                        <If when={item().model !== ""}>
                          <Text class="text-xs text-muted-foreground">{`模型 ${item().model}`}</Text>
                        </If>
                      </View>
                      <If when={item().err !== ""}>
                        <Text class="text-[13px] leading-relaxed text-down">{item().err}</Text>
                      </If>
                      <If when={item().err === ""}>
                        <View selectable class="rounded-lg border border-border bg-background px-3 py-2">
                          <Text class="text-sm leading-relaxed text-foreground">{item().text}</Text>
                        </View>
                      </If>
                    </View>
                  )}
                </If>
                <If when={results().length > 1}>
                  <View class="gap-2">
                    <Text class="text-[13px] text-muted-foreground">历史记录</Text>
                    <View class="gap-1.5">
                      <Each of={results()} key="index">
                        {(item, index) => (
                          <Button
                            variant="ghost"
                            size="sm"
                            accessibilityLabel={`历史记录 ${index() + 1}`}
                            onPress={() => viewing.set(index())}
                            class="h-auto w-full flex-row items-center gap-3 rounded-lg border border-border bg-background px-3 py-2 text-left"
                          >
                            <Text class="flex-none text-xs text-muted-foreground">{item().at}</Text>
                            <Text class="min-w-0 flex-1 truncate text-[13px] text-foreground">
                              {historySummary(item())}
                            </Text>
                          </Button>
                        )}
                      </Each>
                    </View>
                  </View>
                </If>
              </Panel>
              <Panel class="gap-3 p-5">
                <Text class="text-sm font-semibold text-foreground">定时分析</Text>
                <View class="flex-row items-center gap-4">
                  <Switch
                    checked={scheduleOn()}
                    size="sm"
                    accessibilityLabel="每天定时分析"
                    onChange={({ checked }) => toggleSchedule(checked)}
                  >
                    每天定时分析
                  </Switch>
                  <View class="w-32">
                    <Input
                      size="sm"
                      placeholder={AI_DEFAULT_SCHEDULE_TIME}
                      accessibilityLabel="定时时间"
                      value={scheduleTime()}
                      onChange={({ value }) => setScheduleTime(value)}
                    />
                  </View>
                  <Text class="min-w-0 flex-1 text-[13px] text-muted-foreground">{todayText()}</Text>
                </View>
              </Panel>
            </Scroll>
          </View>
        )}
      </If>
    </PageEnter>
  );
}
