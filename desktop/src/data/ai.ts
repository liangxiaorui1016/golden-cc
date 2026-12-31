/** AI 板块内容：可复制的提示词模板与 jcc MCP 工具分组；界面用游戏美术资源呈现。 */
import type { OfficialSeason, OfficialSeasonEntry } from "./types";

export type AiArtKind = "hero" | "equip" | "hex" | "trait";

/** 卡片的游戏美术资源：按名称从当前赛季资料里找真实图标。 */
export interface AiArt {
  kind: AiArtKind;
  name: string;
}

export interface AiSkill {
  id: string;
  name: string;
  summary: string;
  prompt: string;
  art: AiArt;
}

export const AI_SKILLS: AiSkill[] = [
  {
    id: "meta-comps",
    name: "版本强势阵容",
    summary: "挑出当前最值得练的阵容",
    prompt:
      "查一下当前版本最强势的 5 套阵容，按平均排名排序，分别告诉我：核心英雄、主C装备、成型人口，以及各自的强度理由。",
    art: { kind: "hero", name: "金克丝" },
  },
  {
    id: "equip-plan",
    name: "装备分配",
    summary: "主C / 副C / 前排装备优先级",
    prompt:
      "根据当前版本的数据，为这套阵容排出主C、副C和前排的装备优先级，并说明每件装备适合谁、为什么。",
    art: { kind: "equip", name: "蓝霸符" },
  },
  {
    id: "hex-plan",
    name: "海克斯选择",
    summary: "2-1 / 3-2 / 4-2 拿什么",
    prompt:
      "这套阵容在 2-1、3-2、4-2 三个海克斯节点分别该拿什么？请按通用、装备、经济三类给出优先级和备选。",
    art: { kind: "hex", name: "升级咯！" },
  },
  {
    id: "pacing",
    name: "过渡与节奏",
    summary: "过渡、D 牌与上人口节奏",
    prompt:
      "帮我拆解这套阵容的前期过渡、D 牌时机和上人口节奏，用不超过 3 条要点说明。",
    art: { kind: "trait", name: "爵士乐" },
  },
  {
    id: "reverse-comp",
    name: "手牌反查",
    summary: "按手牌反查命中率最高的阵容",
    prompt:
      "我手上有【英雄】和【装备】，帮我找出命中率最高的阵容，并说明这些棋子为什么能凑在一起。",
    art: { kind: "hero", name: "娑娜" },
  },
  {
    id: "review",
    name: "对局复盘",
    summary: "找出反复掉分的共同原因",
    prompt:
      "这是我最近 10 局的名次和阵容：……请找出反复掉分的共同原因，并给出下一阶段最该练的 3 件事。",
    art: { kind: "hero", name: "伊莉丝" },
  },
];

export interface McpGroup {
  id: string;
  name: string;
  summary: string;
  art: AiArt;
  tools: string[];
}

export const MCP_GROUPS: McpGroup[] = [
  {
    id: "comps",
    name: "阵容",
    summary: "梯队与阵容详情",
    art: { kind: "hero", name: "金克丝" },
    tools: ["jcc_comps", "jcc_comp"],
  },
  {
    id: "stats",
    name: "统计与检索",
    summary: "英雄 / 装备 / 海克斯 / 羁绊",
    art: { kind: "hero", name: "娑娜" },
    tools: ["jcc_stats", "jcc_explorer"],
  },
  {
    id: "lineups",
    name: "推荐阵容",
    summary: "阵容库与运营攻略",
    art: { kind: "hero", name: "盖伦" },
    tools: ["jcc_official_season", "jcc_official_lineups", "jcc_official_lineup"],
  },
  {
    id: "news",
    name: "公告与资料",
    summary: "公告、版本与资料",
    art: { kind: "trait", name: "爵士乐" },
    tools: ["jcc_official_news", "jcc_official_news_detail", "jcc_official_data"],
  },
  {
    id: "extra",
    name: "补充排行",
    summary: "静态页阵容与更新",
    art: { kind: "equip", name: "蓝霸符" },
    tools: ["jcc_maomi_comps", "jcc_maomi_updates", "jcc_maomi_update"],
  },
  {
    id: "changes",
    name: "版本与概率",
    summary: "版本变动与抽卡概率",
    art: { kind: "trait", name: "护卫" },
    tools: ["jcc_changes", "jcc_odds"],
  },
  {
    id: "system",
    name: "系统",
    summary: "版本与缓存信息",
    art: { kind: "hex", name: "升级咯！" },
    tools: ["jcc_info", "jcc_status"],
  },
];

export const MCP_TOOL_COUNT = MCP_GROUPS.reduce((sum, group) => sum + group.tools.length, 0);

export const MCP_CONFIG = `{
  "mcpServers": {
    "jcc": {
      "command": "python",
      "args": ["-X", "utf8", "-m", "jcc_cli.mcp"],
      "env": { "PYTHONPATH": "E:\\\\workspace\\\\golden-cc\\\\src" }
    }
  }
}`;

function findByName(map: Record<string, OfficialSeasonEntry>, name: string): OfficialSeasonEntry | undefined {
  return Object.values(map).find((entry) => entry.name === name);
}

export interface AiArtAsset {
  kind: AiArtKind;
  name: string;
  picture?: string;
  price?: number;
}

export function resolveAiArt(season: OfficialSeason | null, art: AiArt): AiArtAsset {
  const map = !season
    ? null
    : art.kind === "hero"
      ? season.heroes
      : art.kind === "equip"
        ? season.equips
        : art.kind === "hex"
          ? season.hexes
          : season.traits;
  const entry = map ? findByName(map, art.name) : undefined;
  const picture = entry
    ? art.kind === "hex"
      ? entry.icon || entry.picture
      : entry.picture || entry.icon
    : undefined;
  const price = Number(entry?.price);
  return {
    kind: art.kind,
    name: entry?.name || art.name,
    picture,
    price: Number.isFinite(price) && price > 0 ? price : undefined,
  };
}
