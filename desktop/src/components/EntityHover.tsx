import { Text, View, type JSX } from "nsh";
import { HoverCard } from "nsh-ui";
import type { OfficialSeason } from "../data/types";
import {
  ENTITY_KIND_LABELS,
  openEntity,
  resolveEntity,
  type EntityInfo,
  type EntityKind,
  type EntityRef,
} from "../data/entity";
import { shortenText } from "../data/statInfo";
import { GameIcon } from "./GameIcon";
import { HeroPortrait } from "./HeroPortrait";
import { TraitIcon } from "./TraitIcon";

export function EntityArt(props: { entity: EntityRef; info: EntityInfo | null; size: number }) {
  const kind = (): EntityKind => props.info?.kind ?? props.entity.kind;
  const name = () => props.info?.name ?? props.entity.name ?? "";
  const picture = () => props.info?.picture ?? props.entity.picture ?? undefined;
  const price = () => props.info?.price ?? props.entity.price ?? null;
  return (
    <View class="flex-none">
      <If when={kind() === "hero"}>
        <HeroPortrait name={name()} picture={picture()} price={price()} size={props.size} />
      </If>
      <If when={kind() === "trait"}>
        <TraitIcon name={name()} picture={picture()} size={props.size} />
      </If>
      <If when={kind() === "equip" || kind() === "hex"}>
        <GameIcon name={name()} src={picture()} size={props.size} />
      </If>
    </View>
  );
}

export function EntityHover(props: {
  season: OfficialSeason | null;
  entity: EntityRef;
  children: JSX.Element;
  triggerClass?: string;
  hint?: string;
}) {
  const info = () => resolveEntity(props.season, props.entity);
  const name = () => info()?.name ?? props.entity.name ?? ENTITY_KIND_LABELS[props.entity.kind];
  return (
    <HoverCard
      class="w-80"
      openDelay={180}
      closeDelay={120}
      placement="right"
      align="start"
      trigger={
        <View
          class={`flex-none ${props.triggerClass ?? ""}`}
          accessibilityLabel={`预览${name()}`}
          onPress={() => openEntity(props.entity)}
        >
          {props.children}
        </View>
      }
    >
      <View class="gap-2">
        <View class="flex-row items-center gap-3">
          <EntityArt entity={props.entity} info={info()} size={44} />
          <View class="min-w-0 flex-1 gap-0.5">
            <Text class="truncate text-sm font-semibold text-foreground">{name()}</Text>
            <Text class="truncate text-xs text-muted-foreground">
              {info()?.category ?? ENTITY_KIND_LABELS[props.entity.kind]}
            </Text>
          </View>
        </View>
        <Text class="w-full text-xs leading-relaxed text-muted-foreground">
          {shortenText(info()?.description ?? "", 72) || "暂无说明"}
        </Text>
        <Text class="text-xs text-muted-foreground">{props.hint ?? "点击查看完整资料"}</Text>
      </View>
    </HoverCard>
  );
}
