import { Scroll } from "nsh";
import { Field, FieldDescription, FieldLabel, ToggleGroup, ToggleGroupItem } from "nsh-ui";
import { PageEnter } from "../ui/PageEnter";
import { PageHeader } from "../ui/PageHeader";
import { Panel } from "../ui/Panel";
import { appearance, platform, setAppearance, setPlatform, type Appearance, type Platform } from "../store";

function pick(value: string | undefined): Appearance | null {
  return value === "system" || value === "light" || value === "dark" ? value : null;
}

function pickPlatform(value: string | undefined): Platform | null {
  return value === "jcc" || value === "tft" ? value : null;
}

export function SettingsPage() {
  return (
    <PageEnter>
      <PageHeader title="设置" eyebrow="更多" />
      <Scroll class="flex-1" contentClass="px-6 pb-6" fadingEdgeLength={12}>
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
      </Scroll>
    </PageEnter>
  );
}
