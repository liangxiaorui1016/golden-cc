package data

import (
	"context"
	"encoding/json"
	"os"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"
)

func numText(value Number) string {
	if !value.Valid {
		return "null"
	}
	return jsNumberString(value.Value)
}

func TestLiveDataj(t *testing.T) {
	if os.Getenv("JCC_LIVE") != "1" {
		t.Skip("设置 JCC_LIVE=1 才访问真实接口")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	version, err := ResolveVersion(ctx, DefaultSetID)
	if err != nil {
		t.Fatalf("取版本失败：%v", err)
	}
	t.Logf("resolveVersion(setId=%d)=%s", DefaultSetID, version)

	rank, err := FetchCompRank(ctx, DefaultSetID, true)
	if err != nil {
		t.Fatalf("拉梯队榜失败：%v", err)
	}
	t.Logf("comp/rank setId=%d gameVersion=%s comps=%d", rank.SetID, rank.GameVersion, len(rank.Comps))
	if len(rank.Comps) == 0 {
		t.Fatalf("梯队榜为空")
	}
	first := rank.Comps[0]
	t.Logf("第一条 name=%q compId=%q avgPlacement=%s top4Rate=%s topRate=%s pickRate=%s sampleCount=%s tier=%q heroes=%d traits=%d equips=%d",
		first.Name, first.CompID, numText(first.AvgPlacement), numText(first.Top4Rate), numText(first.TopRate),
		numText(first.PickRate), numText(first.SampleCount), first.Tier, len(first.Heroes), len(first.Traits), len(first.Equips))
	if len(first.Heroes) > 0 {
		hero := first.Heroes[0]
		t.Logf("首个英雄 id=%q heroId=%q heroName=%q price=%s isCarry=%v", hero.ID, hero.HeroID, hero.HeroName, numText(hero.Price), hero.IsCarry)
	}
	if len(first.Traits) > 0 {
		t.Logf("首个羁绊 id=%q name=%q", first.Traits[0].ID, first.Traits[0].Name)
	}
	if len(first.Equips) > 0 {
		t.Logf("首条装备 heroId=%q equipId=%q compHeroId=%q", first.Equips[0].HeroID, first.Equips[0].EquipID, first.Equips[0].CompHeroID)
	}

	var rawEnvelope struct {
		Code Number          `json:"code"`
		Data json.RawMessage `json:"data"`
	}
	link := buildURL("/comp/rank", []param{
		{Key: "setId", Value: strconv.Itoa(DefaultSetID)},
		{Key: "gameVersion", Value: version},
	})
	if err := FetchJSON(ctx, link, FetchOptions{}, &rawEnvelope); err != nil {
		t.Fatalf("直读原始 JSON 失败：%v", err)
	}
	var rawComps []map[string]any
	if err := json.Unmarshal(rawEnvelope.Data, &rawComps); err != nil {
		t.Fatalf("原始 comp/rank 解析失败：%v", err)
	}
	if len(rawComps) != len(rank.Comps) {
		t.Fatalf("原始行数 %d 与解码行数 %d 不一致", len(rawComps), len(rank.Comps))
	}
	for _, key := range []string{"compId", "name", "heroes", "traits", "equips", "top4Rate", "topRate", "pickRate", "avgPlacement", "sampleCount", "tier"} {
		if _, ok := rawComps[0][key]; !ok {
			t.Fatalf("原始首条缺少 TS 约定字段 %s：%v", key, rawKeys(rawComps[0]))
		}
	}
	t.Logf("原始首条字段名=%v", rawKeys(rawComps[0]))

	detail, err := FetchCompDetail(ctx, first.CompID.String(), version, DefaultSetID, true)
	if err != nil {
		t.Fatalf("拉阵容详情失败：%v", err)
	}
	desc := detail.Desc
	if len([]rune(desc)) > 40 {
		desc = string([]rune(desc)[:40]) + "…"
	}
	t.Logf("comp/%s name=%q tier=%q desc=%q gameCode=%q placementDistribution=%d position=%q",
		first.CompID, detail.Name, detail.Tier, desc, detail.GameCode, len(detail.PlacementDistribution), firstPosition(detail))
	if len(detail.PlacementDistribution) > 0 {
		entry := detail.PlacementDistribution[0]
		t.Logf("名次分布首项 ranking=%v count=%v", entry.Ranking, entry.Count)
	}

	heroes, err := FetchCompHeroes(ctx, first.CompID.String(), version, true)
	if err != nil {
		t.Fatalf("拉阵容英雄补充失败：%v", err)
	}
	t.Logf("comp/%s/heroes compId=%q heroes=%d", first.CompID, heroes.CompID, len(heroes.Heroes))
	if len(heroes.Heroes) > 0 {
		item := heroes.Heroes[0]
		t.Logf("英雄补充首项 heroName=%q sampleCount=%s top4Rate=%s starBreakdown=%d equipCountBreakdown=%d",
			item.HeroName, numText(item.SampleCount), numText(item.Top4Rate), len(item.StarBreakdown), len(item.EquipCountBreakdown))
	}

	trend, err := FetchCompTrend(ctx, first.CompID.String(), true)
	if err != nil {
		t.Fatalf("拉阵容趋势失败：%v", err)
	}
	t.Logf("comp/%s/trend compId=%q trend=%d", first.CompID, trend.CompID, len(trend.Trend))
	if len(trend.Trend) > 0 {
		point := trend.Trend[0]
		t.Logf("趋势首项 date=%q playRate=%s avgPlacement=%s top4Rate=%s", point.Date, numText(point.PlayRate), numText(point.AvgPlacement), numText(point.Top4Rate))
	}

	traits, err := FetchTraitStats(ctx, DefaultSetID)
	if err != nil {
		t.Fatalf("拉羁绊统计失败：%v", err)
	}
	t.Logf("trait 统计合并后行数=%d", len(traits))
	if len(traits) > 0 {
		row := traits[0]
		t.Logf("羁绊首行 traitId=%q name=%q sampleCount=%s avgPlacement=%s top4Rate=%s topRate=%s playRate=%s 档位数=%d 激活档=%q",
			row.TraitID, row.Name, numText(row.SampleCount), numText(row.AvgPlacement), numText(row.Top4Rate),
			numText(row.TopRate), numText(row.PlayRate), len(row.Tiers), row.TraitTierID)
		if len(row.Tiers) > 0 {
			t.Logf("羁绊首行首档 traitTierId=%q sampleCount=%s", row.Tiers[0].TraitTierID, numText(row.Tiers[0].SampleCount))
		}
	}

	hexComps, err := FetchHexComps(ctx, "3008", DefaultSetID)
	if err != nil {
		t.Fatalf("拉海克斯阵容列表失败：%v", err)
	}
	t.Logf("stats/hex/3008/comps 行数=%d", len(hexComps))
	if len(hexComps) > 0 {
		t.Logf("海克斯阵容首行 compId=%q name=%q sampleCount=%v avgPlacement=%s top4Rate=%s heroes=%d",
			hexComps[0].CompID, hexComps[0].Name, hexComps[0].SampleCount,
			numText(hexComps[0].AvgPlacement), numText(hexComps[0].Top4Rate), len(hexComps[0].Heroes))
		urls := StatsArtworkURLs(traits)
		t.Logf("羁绊统计图集条数=%d", len(urls))
	}

	explorer, err := FetchExplorer(ctx, ExplorerSelection{Heroes: []ExplorerTarget{{ID: "7559", Name: "娑娜"}}})
	if err != nil {
		t.Fatalf("检索失败：%v", err)
	}
	overview := "null"
	if explorer.Overview != nil {
		overview = numText(explorer.Overview.BattleCount) + "/" + numText(explorer.Overview.Top4Rate)
	}
	t.Logf("explorer setId=%d gameVersion=%s overviewBattleCount/top4Rate=%s comps=%d", explorer.SetID, explorer.GameVersion, overview, len(explorer.Comps))
}

func firstPosition(detail CompDetail) string {
	for _, hero := range detail.Heroes {
		if hero.Position != "" {
			return hero.Position
		}
	}
	return ""
}

func rawKeys(record map[string]any) string {
	keys := make([]string, 0, len(record))
	for key := range record {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return strings.Join(keys, ",")
}
