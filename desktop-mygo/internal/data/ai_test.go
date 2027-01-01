package data

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestAiSkills(t *testing.T) {
	if len(AiSkills) != 6 {
		t.Fatalf("AI 技能数应为 6，实际 %d", len(AiSkills))
	}
	wantIDs := []string{"meta-comps", "equip-plan", "hex-plan", "pacing", "reverse-comp", "review"}
	wantNames := []string{"版本强势阵容", "装备分配", "海克斯选择", "过渡与节奏", "手牌反查", "对局复盘"}
	for index, skill := range AiSkills {
		if skill.ID != wantIDs[index] || skill.Name != wantNames[index] {
			t.Fatalf("第 %d 张卡片标识错误：%+v", index, skill)
		}
		if skill.Summary == "" || skill.Prompt == "" {
			t.Fatalf("第 %d 张卡片缺摘要或提示词：%+v", index, skill)
		}
		if skill.Art.Name == "" || skill.Art.Kind == "" {
			t.Fatalf("第 %d 张卡片缺美术描述：%+v", index, skill.Art)
		}
	}
	if AiSkills[0].Prompt != "查一下当前版本最强势的 5 套阵容，按平均排名排序，分别告诉我：核心英雄、主C装备、成型人口，以及各自的强度理由。" {
		t.Fatalf("版本强势阵容提示词不符：%q", AiSkills[0].Prompt)
	}
	if AiSkills[1].Summary != "主C / 副C / 前排装备优先级" {
		t.Fatalf("装备分配摘要不符：%q", AiSkills[1].Summary)
	}
	if AiSkills[2].Summary != "2-1 / 3-2 / 4-2 拿什么" {
		t.Fatalf("海克斯选择摘要不符：%q", AiSkills[2].Summary)
	}
	if AiSkills[2].Prompt != "这套阵容在 2-1、3-2、4-2 三个海克斯节点分别该拿什么？请按通用、装备、经济三类给出优先级和备选。" {
		t.Fatalf("海克斯选择提示词不符：%q", AiSkills[2].Prompt)
	}
	if AiSkills[4].Prompt != "我手上有【英雄】和【装备】，帮我找出命中率最高的阵容，并说明这些棋子为什么能凑在一起。" {
		t.Fatalf("手牌反查提示词不符：%q", AiSkills[4].Prompt)
	}
	if AiSkills[5].Prompt != "这是我最近 10 局的名次和阵容：……请找出反复掉分的共同原因，并给出下一阶段最该练的 3 件事。" {
		t.Fatalf("对局复盘提示词不符：%q", AiSkills[5].Prompt)
	}
	if AiSkills[0].Art != (AiArt{Kind: AiArtHero, Name: "金克丝"}) {
		t.Fatalf("版本强势阵容美术描述不符：%+v", AiSkills[0].Art)
	}
	if AiSkills[3].Art != (AiArt{Kind: AiArtTrait, Name: "爵士乐"}) {
		t.Fatalf("过渡与节奏美术描述不符：%+v", AiSkills[3].Art)
	}
}

func TestMcpGroups(t *testing.T) {
	if len(McpGroups) != 7 {
		t.Fatalf("MCP 分组数应为 7，实际 %d", len(McpGroups))
	}
	wantIDs := []string{"comps", "stats", "lineups", "news", "extra", "changes", "system"}
	wantNames := []string{"阵容", "统计与检索", "推荐阵容", "公告与资料", "补充排行", "版本变动", "系统"}
	for index, group := range McpGroups {
		if group.ID != wantIDs[index] || group.Name != wantNames[index] {
			t.Fatalf("第 %d 个分组标识错误：%+v", index, group)
		}
		if group.Summary == "" || len(group.Tools) == 0 {
			t.Fatalf("第 %d 个分组缺摘要或工具：%+v", index, group)
		}
		if group.Art.Kind == "" || group.Art.Name == "" {
			t.Fatalf("第 %d 个分组缺美术描述：%+v", index, group.Art)
		}
		for _, tool := range group.Tools {
			if !strings.HasPrefix(tool, "jcc_") {
				t.Fatalf("工具名应以 jcc_ 开头：%q", tool)
			}
		}
	}
	if McpToolCount != 16 {
		t.Fatalf("工具总数应为 16，实际 %d", McpToolCount)
	}
	seen := map[string]bool{}
	for _, group := range McpGroups {
		for _, tool := range group.Tools {
			if seen[tool] {
				t.Fatalf("工具名重复：%q", tool)
			}
			seen[tool] = true
		}
	}
	lineups := McpGroups[2].Tools
	if len(lineups) != 3 || lineups[0] != "jcc_official_season" || lineups[1] != "jcc_official_lineups" || lineups[2] != "jcc_official_lineup" {
		t.Fatalf("推荐阵容工具列表不符：%v", lineups)
	}
	if McpGroups[5].Tools[0] != "jcc_changes" || len(McpGroups[5].Tools) != 1 {
		t.Fatalf("版本变动工具列表不符：%v", McpGroups[5].Tools)
	}
}

func TestMcpConfig(t *testing.T) {
	config := McpConfig("")
	if McpPythonPath != "E:\\workspace\\golden-cc\\src" {
		t.Fatalf("默认 PYTHONPATH 不符：%q", McpPythonPath)
	}
	expected := "{\n  \"mcpServers\": {\n    \"jcc\": {\n      \"command\": \"python\",\n      \"args\": [\"-X\", \"utf8\", \"-m\", \"jcc_cli.mcp\"],\n      \"env\": { \"PYTHONPATH\": \"E:\\\\workspace\\\\golden-cc\\\\src\" }\n    }\n  }\n}"
	if config != expected {
		t.Fatalf("MCP 配置字符串与旧版不一致：\n%s", config)
	}
	if DefaultMcpConfig() != expected {
		t.Fatalf("默认配置应等于内置路径生成的配置")
	}
	var parsed struct {
		McpServers map[string]struct {
			Command string            `json:"command"`
			Args    []string          `json:"args"`
			Env     map[string]string `json:"env"`
		} `json:"mcpServers"`
	}
	if err := json.Unmarshal([]byte(config), &parsed); err != nil {
		t.Fatalf("MCP 配置不是合法 JSON：%v", err)
	}
	server, ok := parsed.McpServers["jcc"]
	if !ok {
		t.Fatalf("缺少 jcc 服务：%v", parsed.McpServers)
	}
	if server.Command != "python" {
		t.Fatalf("command 不符：%q", server.Command)
	}
	if len(server.Args) != 4 || server.Args[0] != "-X" || server.Args[1] != "utf8" || server.Args[2] != "-m" || server.Args[3] != "jcc_cli.mcp" {
		t.Fatalf("args 不符：%v", server.Args)
	}
	if server.Env["PYTHONPATH"] != "E:\\workspace\\golden-cc\\src" {
		t.Fatalf("PYTHONPATH 不符：%q", server.Env["PYTHONPATH"])
	}

	custom := McpConfig("D:\\code\\golden-cc\\src")
	if !strings.Contains(custom, `"PYTHONPATH": "D:\\code\\golden-cc\\src"`) {
		t.Fatalf("自定义路径未生效：%s", custom)
	}
	var customParsed struct {
		McpServers map[string]struct {
			Env map[string]string `json:"env"`
		} `json:"mcpServers"`
	}
	if err := json.Unmarshal([]byte(custom), &customParsed); err != nil {
		t.Fatalf("自定义 MCP 配置不是合法 JSON：%v", err)
	}
	if customParsed.McpServers["jcc"].Env["PYTHONPATH"] != "D:\\code\\golden-cc\\src" {
		t.Fatalf("自定义 PYTHONPATH 解码错误：%q", customParsed.McpServers["jcc"].Env["PYTHONPATH"])
	}
	previous := McpPythonPath
	McpPythonPath = "C:\\tools\\jcc"
	t.Cleanup(func() { McpPythonPath = previous })
	if !strings.Contains(DefaultMcpConfig(), `"PYTHONPATH": "C:\\tools\\jcc"`) {
		t.Fatalf("覆盖常量后默认配置未更新：%s", DefaultMcpConfig())
	}
}

func aiSeasonFixture() *OfficialSeason {
	return &OfficialSeason{
		Mode:            "19",
		Season:          "S20",
		Channel:         "11",
		OfficialVersion: "19.19.4",
		SeasonName:      "棱彩音乐盛典",
		Heroes: map[string]OfficialSeasonEntry{
			"17553": {"id": "17553", "name": "娑娜", "picture": "https://game.gtimg.cn/images/sona.png", "price": "5"},
			"11550": {"id": "11550", "name": "伊莉丝", "picture": "https://game.gtimg.cn/images/elise.png", "icon": "https://game.gtimg.cn/images/elise-icon.png", "price": "1"},
		},
		Equips: map[string]OfficialSeasonEntry{
			"2022": {"id": "2022", "name": "蓝霸符", "picture": "https://game.gtimg.cn/images/blue.png", "icon": "https://game.gtimg.cn/images/blue-icon.png"},
		},
		Traits: map[string]OfficialSeasonEntry{
			"85760101": {"id": "85760101", "name": "爵士乐", "picture": "https://game.gtimg.cn/images/jazz-1.png"},
			"85760102": {"id": "85760102", "name": "爵士乐", "picture": "https://game.gtimg.cn/images/jazz-2.png"},
		},
		Hexes: map[string]OfficialSeasonEntry{
			"3008": {"id": "3008", "name": "升级咯！", "icon": "https://game.gtimg.cn/images/hex-icon.png", "picture": "https://game.gtimg.cn/images/hex-picture.png"},
		},
	}
}

func TestResolveAiArt(t *testing.T) {
	season := aiSeasonFixture()
	hero := ResolveAiArt(season, AiArt{Kind: AiArtHero, Name: "娑娜"})
	if hero.Name != "娑娜" || hero.Picture != "https://game.gtimg.cn/images/sona.png" {
		t.Fatalf("英雄美术解析错误：%+v", hero)
	}
	if !hero.Price.Valid || hero.Price.Float() != 5 {
		t.Fatalf("英雄费用解析错误：%v", hero.Price)
	}
	if hero.Kind != AiArtHero {
		t.Fatalf("美术类型错误：%q", hero.Kind)
	}
	iconFirst := ResolveAiArt(season, AiArt{Kind: AiArtHero, Name: "伊莉丝"})
	if iconFirst.Picture != "https://game.gtimg.cn/images/elise.png" {
		t.Fatalf("英雄应优先 picture：%+v", iconFirst)
	}
	equip := ResolveAiArt(season, AiArt{Kind: AiArtEquip, Name: "蓝霸符"})
	if equip.Picture != "https://game.gtimg.cn/images/blue.png" || equip.Price.Valid {
		t.Fatalf("装备美术解析错误：%+v", equip)
	}
	hex := ResolveAiArt(season, AiArt{Kind: AiArtHex, Name: "升级咯！"})
	if hex.Picture != "https://game.gtimg.cn/images/hex-icon.png" {
		t.Fatalf("海克斯应优先 icon：%+v", hex)
	}
	trait := ResolveAiArt(season, AiArt{Kind: AiArtTrait, Name: "爵士乐"})
	if trait.Picture != "https://game.gtimg.cn/images/jazz-1.png" {
		t.Fatalf("同名羁绊应按键升序取首个：%+v", trait)
	}
	missing := ResolveAiArt(season, AiArt{Kind: AiArtHero, Name: "不存在"})
	if missing.Name != "不存在" || missing.Picture != "" || missing.Price.Valid {
		t.Fatalf("缺条目应回退到入参名称：%+v", missing)
	}
	noSeason := ResolveAiArt(nil, AiArt{Kind: AiArtEquip, Name: "蓝霸符"})
	if noSeason.Name != "蓝霸符" || noSeason.Picture != "" || noSeason.Price.Valid || noSeason.Kind != AiArtEquip {
		t.Fatalf("无赛季资料时应回退到入参名称：%+v", noSeason)
	}
}

func TestAiArtAssetJSON(t *testing.T) {
	asset := ResolveAiArt(aiSeasonFixture(), AiArt{Kind: AiArtHero, Name: "娑娜"})
	data, err := json.Marshal(asset)
	if err != nil {
		t.Fatalf("序列化失败：%v", err)
	}
	if !strings.Contains(string(data), `"price":5`) || !strings.Contains(string(data), `"kind":"hero"`) {
		t.Fatalf("美术资源 JSON 错误：%s", data)
	}
	empty := ResolveAiArt(nil, AiArt{Kind: AiArtHero, Name: "无名"})
	emptyData, err := json.Marshal(empty)
	if err != nil {
		t.Fatalf("序列化失败：%v", err)
	}
	if strings.Contains(string(emptyData), "picture") || strings.Contains(string(emptyData), `"price":null`) == false {
		t.Fatalf("空美术资源字段错误：%s", emptyData)
	}
}
