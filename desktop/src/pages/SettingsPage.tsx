import { Scroll } from "nsh";
import { Field, FieldDescription, FieldLabel, ToggleGroup, ToggleGroupItem } from "nsh-ui";
import { PageEnter } from "../ui/PageEnter";
import { PageHeader } from "../ui/PageHeader";
import { Panel } from "../ui/Panel";
import { appearance, setAppearance, type Appearance } from "../store";

function pick(value: string | undefined): Appearance | null {
  return value === "system" || value === "light" || value === "dark" ? value : null;
}

export function SettingsPage() {
  return (
    <PageEnter>
      <PageHeader title="设置" eyebrow="更多" />
      <Scroll class="flex-1" contentClass="px-6 pb-6" fadingEdgeLength={12}>
        <Panel class="p-5">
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
