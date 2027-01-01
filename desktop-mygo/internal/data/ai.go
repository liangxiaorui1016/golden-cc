package data

import (
	"encoding/json"
	"fmt"
	"math"
)

type AiArtKind string

const (
	AiArtHero  AiArtKind = "hero"
	AiArtEquip AiArtKind = "equip"
	AiArtHex   AiArtKind = "hex"
	AiArtTrait AiArtKind = "trait"
)

type AiArt struct {
	Kind AiArtKind `json:"kind"`
	Name string    `json:"name"`
}

type AiSkill struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Summary string `json:"summary"`
	Prompt  string `json:"prompt"`
	Art     AiArt  `json:"art"`
}

var AiSkills = []AiSkill{
	{
		ID:      "meta-comps",
		Name:    "版本强势阵容",
		Summary: "挑出当前最值得练的阵容",
		Prompt:  "查一下当前版本最强势的 5 套阵容，按平均排名排序，分别告诉我：核心英雄、主C装备、成型人口，以及各自的强度理由。",
		Art:     AiArt{Kind: AiArtHero, Name: "金克丝"},
	},
	{
		ID:      "equip-plan",
		Name:    "装备分配",
		Summary: "主C / 副C / 前排装备优先级",
		Prompt:  "根据当前版本的数据，为这套阵容排出主C、副C和前排的装备优先级，并说明每件装备适合谁、为什么。",
		Art:     AiArt{Kind: AiArtEquip, Name: "蓝霸符"},
	},
	{
		ID:      "hex-plan",
		Name:    "海克斯选择",
		Summary: "2-1 / 3-2 / 4-2 拿什么",
		Prompt:  "这套阵容在 2-1、3-2、4-2 三个海克斯节点分别该拿什么？请按通用、装备、经济三类给出优先级和备选。",
		Art:     AiArt{Kind: AiArtHex, Name: "升级咯！"},
	},
	{
		ID:      "pacing",
		Name:    "过渡与节奏",
		Summary: "过渡、D 牌与上人口节奏",
		Prompt:  "帮我拆解这套阵容的前期过渡、D 牌时机和上人口节奏，用不超过 3 条要点说明。",
		Art:     AiArt{Kind: AiArtTrait, Name: "爵士乐"},
	},
	{
		ID:      "reverse-comp",
		Name:    "手牌反查",
		Summary: "按手牌反查命中率最高的阵容",
		Prompt:  "我手上有【英雄】和【装备】，帮我找出命中率最高的阵容，并说明这些棋子为什么能凑在一起。",
		Art:     AiArt{Kind: AiArtHero, Name: "娑娜"},
	},
	{
		ID:      "review",
		Name:    "对局复盘",
		Summary: "找出反复掉分的共同原因",
		Prompt:  "这是我最近 10 局的名次和阵容：……请找出反复掉分的共同原因，并给出下一阶段最该练的 3 件事。",
		Art:     AiArt{Kind: AiArtHero, Name: "伊莉丝"},
	},
}

type McpGroup struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Summary string   `json:"summary"`
	Art     AiArt    `json:"art"`
	Tools   []string `json:"tools"`
}

var McpGroups = []McpGroup{
	{
		ID:      "comps",
		Name:    "阵容",
		Summary: "梯队与阵容详情",
		Art:     AiArt{Kind: AiArtHero, Name: "金克丝"},
		Tools:   []string{"jcc_comps", "jcc_comp"},
	},
	{
		ID:      "stats",
		Name:    "统计与检索",
		Summary: "英雄 / 装备 / 海克斯 / 羁绊",
		Art:     AiArt{Kind: AiArtHero, Name: "娑娜"},
		Tools:   []string{"jcc_stats", "jcc_explorer"},
	},
	{
		ID:      "lineups",
		Name:    "推荐阵容",
		Summary: "阵容库与运营攻略",
		Art:     AiArt{Kind: AiArtHero, Name: "盖伦"},
		Tools:   []string{"jcc_official_season", "jcc_official_lineups", "jcc_official_lineup"},
	},
	{
		ID:      "news",
		Name:    "公告与资料",
		Summary: "公告、版本与资料",
		Art:     AiArt{Kind: AiArtTrait, Name: "爵士乐"},
		Tools:   []string{"jcc_official_news", "jcc_official_news_detail", "jcc_official_data"},
	},
	{
		ID:      "extra",
		Name:    "补充排行",
		Summary: "静态页阵容与更新",
		Art:     AiArt{Kind: AiArtEquip, Name: "蓝霸符"},
		Tools:   []string{"jcc_maomi_comps", "jcc_maomi_updates", "jcc_maomi_update"},
	},
	{
		ID:      "changes",
		Name:    "版本变动",
		Summary: "两个版本的差异",
		Art:     AiArt{Kind: AiArtTrait, Name: "护卫"},
		Tools:   []string{"jcc_changes"},
	},
	{
		ID:      "system",
		Name:    "系统",
		Summary: "版本与缓存信息",
		Art:     AiArt{Kind: AiArtHex, Name: "升级咯！"},
		Tools:   []string{"jcc_info", "jcc_status"},
	},
}

var McpToolCount = func() int {
	total := 0
	for _, group := range McpGroups {
		total += len(group.Tools)
	}
	return total
}()

var McpPythonPath = "E:\\workspace\\golden-cc\\src"

func McpConfig(pythonPath string) string {
	path := pythonPath
	if path == "" {
		path = McpPythonPath
	}
	quoted, err := json.Marshal(path)
	if err != nil {
		quoted = []byte(`""`)
	}
	return fmt.Sprintf("{\n  \"mcpServers\": {\n    \"jcc\": {\n      \"command\": \"python\",\n      \"args\": [\"-X\", \"utf8\", \"-m\", \"jcc_cli.mcp\"],\n      \"env\": { \"PYTHONPATH\": %s }\n    }\n  }\n}", quoted)
}

func DefaultMcpConfig() string {
	return McpConfig(McpPythonPath)
}

type AiArtAsset struct {
	Kind    AiArtKind `json:"kind"`
	Name    string    `json:"name"`
	Picture string    `json:"picture,omitempty"`
	Price   Number    `json:"price,omitempty"`
}

func findSeasonEntryByName(entries map[string]OfficialSeasonEntry, name string) OfficialSeasonEntry {
	for _, key := range sortedKeys(entries) {
		if entries[key].Name() == name {
			return entries[key]
		}
	}
	return nil
}

func ResolveAiArt(season *OfficialSeason, art AiArt) AiArtAsset {
	var entries map[string]OfficialSeasonEntry
	if season != nil {
		switch art.Kind {
		case AiArtHero:
			entries = season.Heroes
		case AiArtEquip:
			entries = season.Equips
		case AiArtHex:
			entries = season.Hexes
		default:
			entries = season.Traits
		}
	}
	var entry OfficialSeasonEntry
	if entries != nil {
		entry = findSeasonEntryByName(entries, art.Name)
	}
	out := AiArtAsset{Kind: art.Kind, Name: art.Name}
	if entry != nil {
		if art.Kind == AiArtHex {
			out.Picture = firstNonEmpty(entry.Str("icon"), entry.Str("picture"))
		} else {
			out.Picture = firstNonEmpty(entry.Str("picture"), entry.Str("icon"))
		}
		if name := entry.Name(); name != "" {
			out.Name = name
		}
		if price := jsNumber(entry.Value("price")); price > 0 && !math.IsNaN(price) && !math.IsInf(price, 0) {
			out.Price = Num(price)
		}
	}
	return out
}
