import { resource, Text, View } from "nsh";
import { Dialog, DialogClose, DialogContent, DialogFooter, DialogTitle, Icon } from "nsh-ui";
import { loadOfficialSeason } from "../data/official";
import { activeEntityRef, closeEntity, resolveEntity } from "../data/entity";
import { EntityArt } from "./EntityHover";
import { HeroGrid } from "./HeroGrid";
import { ItemIcon } from "./ItemIcon";
import { TraitTierIcon, traitTierBadgeClass } from "./TraitTierIcon";

export function EntityDialog() {
  const seasonRes = resource(async ({ signal }) => loadOfficialSeason(signal));
  const request = () => activeEntityRef();
  const info = () => (request() ? resolveEntity(seasonRes() ?? null, request()) : null);
  const recipe = () => info()?.recipe ?? [];
  const tiers = () => info()?.tiers ?? [];
  const heroes = () => info()?.traitHeroes ?? [];
  const name = () => info()?.name ?? request()?.name ?? "";
  const category = () => info()?.category ?? request()?.name ?? "";
  return (
    <Dialog
      open={request() !== null}
      onOpenChange={({ open }) => {
        if (!open) closeEntity();
      }}
    >
      <DialogContent class="max-w-xl">
        <If when={request()}>
          {(ref) => (
            <View class="gap-4">
              <View class="flex-row items-center gap-4">
                <EntityArt entity={ref()} info={info()} size={64} />
                <View class="min-w-0 flex-1 gap-1.5">
                  <DialogTitle>{name()}</DialogTitle>
                  <Text class="rounded-full border border-border bg-muted px-2 py-0.5 text-[11px] font-medium leading-none text-muted-foreground self-start">
                    {category()}
                  </Text>
                </View>
              </View>

              <If
                when={info()?.description}
                else={<Text class="text-sm leading-relaxed text-muted-foreground">暂无资料说明</Text>}
              >
                {(description) => (
                  <Text class="max-w-2xl text-sm leading-relaxed text-card-foreground">{description()}</Text>
                )}
              </If>

              <If when={recipe().length > 0}>
                <View class="gap-2 border-t border-border pt-3">
                  <Text class="text-xs font-medium text-muted-foreground">合成路径</Text>
                  <View class="flex-row items-center gap-3 self-start rounded-lg bg-background p-3">
                    <Each of={recipe()} key={(part, index) => `${part.name}-${index}`}>
                      {(part, index) => (
                        <View class="flex-row items-center gap-3">
                          <View class="items-center gap-1">
                            <ItemIcon name={part().name} picture={part().picture} size={48} />
                            <Text class="w-20 truncate text-center text-xs text-muted-foreground">{part().name}</Text>
                          </View>
                          <Icon
                            name={index() === recipe().length - 1 ? "arrow-right" : "plus"}
                            size="sm"
                            class="text-muted-foreground"
                          />
                        </View>
                      )}
                    </Each>
                    <View class="items-center gap-1">
                      <ItemIcon name={name()} picture={info()?.picture} size={52} />
                      <Text class="w-20 truncate text-center text-xs font-medium text-foreground">{name()}</Text>
                    </View>
                  </View>
                </View>
              </If>

              <If when={tiers().length > 0}>
                <View class="gap-1 border-t border-border pt-3">
                  <Text class="text-xs font-medium text-muted-foreground">激活档位</Text>
                  <Each of={tiers()} key={(tier) => `${tier.level}-${tier.threshold}`}>
                    {(tier) => (
                      <View class="flex-row items-start gap-2.5 py-1.5">
                        <TraitTierIcon name={name()} picture={tier().picture} color={tier().color} size={32} />
                        <View class="min-w-0 flex-1 gap-1">
                          <Text
                            class={`self-start rounded-md border px-2 py-0.5 text-[11px] font-semibold tabular-nums ${traitTierBadgeClass(tier().color)}`}
                          >
                            {tier().threshold}
                          </Text>
                          <If when={tier().text}>
                            {(text) => <Text class="text-xs leading-relaxed text-muted-foreground">{text()}</Text>}
                          </If>
                        </View>
                      </View>
                    )}
                  </Each>
                </View>
              </If>

              <If when={heroes().length > 0}>
                <View class="gap-2 border-t border-border pt-3">
                  <Text class="text-xs font-medium text-muted-foreground">所属英雄</Text>
                  <HeroGrid heroes={heroes()} />
                </View>
              </If>

              <DialogFooter>
                <DialogClose>关闭</DialogClose>
              </DialogFooter>
            </View>
          )}
        </If>
      </DialogContent>
    </Dialog>
  );
}
