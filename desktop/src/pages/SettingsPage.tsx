import { effect, Scroll, signal, Text, View } from "nsh";
import { Button, Field, FieldDescription, FieldLabel, Input, ToggleGroup, ToggleGroupItem, toast } from "nsh-ui";
import { aiModelConfig, aiModelFilled, saveAiModelConfig, testAiModelConfig, type AiModelConfig } from "../data/aiModel";
import { PageEnter } from "../ui/PageEnter";
import { PageHeader } from "../ui/PageHeader";
import { Panel, SectionHeader } from "../ui/Panel";
import { appearance, platform, setAppearance, setPlatform, type Appearance, type Platform } from "../store";

interface AiFeedback {
  ok: boolean;
  message: string;
}

function pick(value: string | undefined): Appearance | null {
  return value === "system" || value === "light" || value === "dark" ? value : null;
}

function pickPlatform(value: string | undefined): Platform | null {
  return value === "jcc" || value === "tft" ? value : null;
}

export function SettingsPage() {
  const draft = signal<AiModelConfig>(aiModelConfig());
  effect(() => {
    draft.set(aiModelConfig());
  });
  const testing = signal(false);
  const feedback = signal<AiFeedback | null>(null);
  const status = () => (aiModelFilled(aiModelConfig()) ? "已配置" : "未配置");

  const save = async () => {
    const saved = await saveAiModelConfig(draft());
    if (saved) {
      feedback.set(null);
      void toast("已保存");
      return;
    }
    feedback.set({ ok: false, message: "保存失败，请重试" });
    void toast("保存失败，请重试");
  };

  const runTest = async () => {
    if (testing()) return;
    testing.set(true);
    feedback.set(null);
    const result = await testAiModelConfig(draft());
    testing.set(false);
    feedback.set({ ok: result.ok, message: result.message });
    void toast(result.message);
  };

  return (
    <PageEnter>
      <PageHeader title="设置" eyebrow="更多" />
      <Scroll class="flex-1" contentClass="gap-4 px-6 pb-6" fadingEdgeLength={12}>
        <Panel class="gap-5 p-5">
          <Field>
            <FieldLabel>平台</FieldLabel>
            <ToggleGroup
              variant="outline"
              size="sm"
              class="flex-row"
              value={[platform()]}
              onChange={({ value }) => {
                const next = pickPlatform(value[0]);
                if (next) setPlatform(next);
              }}
              accessibilityLabel="平台"
            >
              <ToggleGroupItem value="jcc" accessibilityLabel="金铲铲">
                金铲铲
              </ToggleGroupItem>
              <ToggleGroupItem value="tft" accessibilityLabel="云顶之弈">
                云顶之弈
              </ToggleGroupItem>
            </ToggleGroup>
            <FieldDescription>切换后阵容、资料库等数据换成对应平台的数据，选择记在本机。</FieldDescription>
          </Field>
          <Field>
            <FieldLabel>外观</FieldLabel>
            <ToggleGroup
              variant="outline"
              size="sm"
              class="flex-row"
              value={[appearance()]}
              onChange={({ value }) => {
                const next = pick(value[0]);
                if (next) setAppearance(next);
              }}
              accessibilityLabel="外观"
            >
              <ToggleGroupItem value="system" accessibilityLabel="跟随系统">
                跟随系统
              </ToggleGroupItem>
              <ToggleGroupItem value="light" accessibilityLabel="浅色">
                浅色
              </ToggleGroupItem>
              <ToggleGroupItem value="dark" accessibilityLabel="深色">
                深色
              </ToggleGroupItem>
            </ToggleGroup>
            <FieldDescription>跟随系统时随 Windows 的浅色或深色设置自动切换，另外两项立即生效并记在本机。</FieldDescription>
          </Field>
        </Panel>

        <Panel class="gap-5 p-5">
          <SectionHeader title="AI 模型" />
          <Field>
            <FieldLabel>接口地址</FieldLabel>
            <Input
              size="sm"
              placeholder="https://api.openai.com/v1"
              accessibilityLabel="接口地址"
              value={draft().baseUrl}
              onChange={({ value }) => draft.update((current) => ({ ...current, baseUrl: value }))}
            />
          </Field>
          <Field>
            <FieldLabel>API Key</FieldLabel>
            <Input
              size="sm"
              masked
              placeholder="sk-…"
              accessibilityLabel="API Key"
              value={draft().apiKey}
              onChange={({ value }) => draft.update((current) => ({ ...current, apiKey: value }))}
            />
          </Field>
          <Field>
            <FieldLabel>模型</FieldLabel>
            <Input
              size="sm"
              placeholder="deepseek-chat"
              accessibilityLabel="模型"
              value={draft().model}
              onChange={({ value }) => draft.update((current) => ({ ...current, model: value }))}
            />
          </Field>
          <View class="flex-row flex-wrap items-center gap-3">
            <Button size="sm" accessibilityLabel="保存" onPress={save}>
              保存
            </Button>
            <Button variant="outline" size="sm" accessibilityLabel="测试" disabled={testing()} onPress={runTest}>
              {testing() ? "测试中…" : "测试"}
            </Button>
            <Text class="text-xs text-muted-foreground">当前状态：</Text>
            <Text class="text-xs font-medium text-foreground">{status()}</Text>
          </View>
          <If when={feedback()}>
            {(item) => (
              <Text class={`text-xs ${item().ok ? "text-foreground" : "text-destructive"}`}>{item().message}</Text>
            )}
          </If>
        </Panel>
      </Scroll>
    </PageEnter>
  );
}
