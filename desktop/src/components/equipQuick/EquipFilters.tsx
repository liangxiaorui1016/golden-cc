import { View } from "nsh";
import { Input, Tabs, TabsList, TabsTrigger } from "nsh-ui";
import type { EquipTab } from "./catalog";

export function EquipFilters(props: {
  tabs: EquipTab[];
  tab: string;
  query: string;
  onTab: (value: string) => void;
  onQuery: (value: string) => void;
}) {
  return (
    <View class="min-w-0 flex-none flex-col gap-2">
      <View class="w-full min-w-0 flex-none">
        <Tabs value={props.tab} onChange={({ value }) => props.onTab(value)}>
          <TabsList variant="default" size="sm" overflow="scroll" accessibilityLabel="装备分类">
            <Each of={props.tabs} key={(tab) => `tab-${tab.value}`}>
              {(tab) => (
                <TabsTrigger
                  value={tab().value}
                  accessibilityLabel={tab().label}
                  textValue={tab().label}
                  count={String(tab().count)}
                >
                  {tab().label}
                </TabsTrigger>
              )}
            </Each>
          </TabsList>
        </Tabs>
      </View>
      <View class="w-full flex-none">
        <Input
          size="sm"
          placeholder="搜索装备"
          accessibilityLabel="搜索装备"
          value={props.query}
          onChange={({ value }) => props.onQuery(value)}
        />
      </View>
    </View>
  );
}
