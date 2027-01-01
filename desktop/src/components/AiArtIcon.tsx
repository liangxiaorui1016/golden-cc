/** AI 卡片上的游戏美术资源：按类型渲染英雄头像 / 装备或海克斯图标 / 羁绊图标。 */
import { resolveAiArt, type AiArt } from "../data/ai";
import type { OfficialSeason } from "../data/types";
import { GameIcon } from "./GameIcon";
import { HeroPortrait } from "./HeroPortrait";
import { TraitIcon } from "./TraitIcon";

export function AiArtIcon(props: { art: AiArt; season: OfficialSeason | null; size?: number }) {
  const asset = () => resolveAiArt(props.season, props.art);
  const size = () => props.size ?? 52;
  return (
    <If
      when={asset().kind === "hero"}
      else={
        <If
          when={asset().kind === "trait"}
          else={<GameIcon name={asset().name} src={asset().picture} size={size()} />}
        >
          <TraitIcon name={asset().name} picture={asset().picture} size={size()} />
        </If>
      }
    >
      <HeroPortrait
        name={asset().name}
        picture={asset().picture}
        price={asset().price}
        size={size()}
      />
    </If>
  );
}
