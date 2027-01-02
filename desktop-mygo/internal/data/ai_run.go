package data

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	AiSkillMetaComps   = "meta-comps"
	AiSkillEquipPlan   = "equip-plan"
	AiSkillHexPlan     = "hex-plan"
	AiSkillPacing      = "pacing"
	AiSkillReverseComp = "reverse-comp"
	AiSkillReview      = "review"

	AiChatTimeout       = 120 * time.Second
	AiChatErrorRunes    = 200
	AiTestTimeout       = 15 * time.Second
	AiTestErrorRunes    = 120
	AiContextRuneLimit  = 6000
	aiChatDrainLimit    = 1 << 20
	aiTrendRankLimit    = 12
	aiContextPercent    = 1
	aiContextPlaceDigit = 2
)

var aiChatClient = &http.Client{Timeout: AiChatTimeout}

var aiTestClient = &http.Client{Timeout: AiTestTimeout}

type AiConfig struct {
	BaseURL string `json:"baseUrl"`
	APIKey  string `json:"apiKey"`
	Model   string `json:"model"`
}

func (c AiConfig) Ready() bool {
	return strings.TrimSpace(c.BaseURL) != "" && strings.TrimSpace(c.APIKey) != "" && strings.TrimSpace(c.Model) != ""
}

type AiChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type AiInput struct {
	SkillID    string
	CompID     string
	CompName   string
	HandText   string
	ReviewText string
}

type aiChatRequest struct {
	Model    string          `json:"model"`
	Messages []AiChatMessage `json:"messages"`
	Stream   bool            `json:"stream"`
}

type aiChatResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

func AiChatEndpoint(baseURL string) string {
	return strings.TrimRight(strings.TrimSpace(baseURL), "/") + "/chat/completions"
}

func AiModelsEndpoint(baseURL string) string {
	return strings.TrimRight(strings.TrimSpace(baseURL), "/") + "/models"
}

func TestAiConfig(ctx context.Context, cfg AiConfig) error {
	trimmed := AiConfig{
		BaseURL: strings.TrimSpace(cfg.BaseURL),
		APIKey:  strings.TrimSpace(cfg.APIKey),
		Model:   strings.TrimSpace(cfg.Model),
	}
	if !trimmed.Ready() {
		return errors.New("请先填写接口地址、API Key 和模型")
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, AiModelsEndpoint(trimmed.BaseURL), nil)
	if err != nil {
		return err
	}
	request.Header.Set("Accept", "application/json")
	request.Header.Set("Authorization", "Bearer "+trimmed.APIKey)
	response, err := aiTestClient.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(response.Body, aiChatDrainLimit))
	if err != nil {
		return err
	}
	if response.StatusCode < 200 || response.StatusCode > 299 {
		return fmt.Errorf("接口返回 %d：%s", response.StatusCode, aiClipText(string(raw), AiTestErrorRunes))
	}
	return nil
}

func aiClipText(text string, limit int) string {
	trimmed := strings.TrimSpace(text)
	if limit <= 0 || utf8.RuneCountInString(trimmed) <= limit {
		return trimmed
	}
	runes := []rune(trimmed)
	return string(runes[:limit]) + "…"
}

func RunAiChat(ctx context.Context, cfg AiConfig, messages []AiChatMessage) (string, error) {
	if strings.TrimSpace(cfg.BaseURL) == "" || strings.TrimSpace(cfg.Model) == "" {
		return "", errors.New("请先在设置页配置 AI 模型")
	}
	if len(messages) == 0 {
		return "", errors.New("没有可以发送的内容")
	}
	payload, err := json.Marshal(aiChatRequest{
		Model:    strings.TrimSpace(cfg.Model),
		Messages: messages,
		Stream:   false,
	})
	if err != nil {
		return "", err
	}
	endpoint := AiChatEndpoint(cfg.BaseURL)
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return "", err
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "application/json")
	request.Header.Set("Authorization", "Bearer "+strings.TrimSpace(cfg.APIKey))
	response, err := aiChatClient.Do(request)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(response.Body, aiChatDrainLimit))
	if err != nil {
		return "", err
	}
	if response.StatusCode < 200 || response.StatusCode > 299 {
		return "", fmt.Errorf("模型接口返回 %d：%s", response.StatusCode, aiClipText(string(raw), AiChatErrorRunes))
	}
	var parsed aiChatResponse
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return "", fmt.Errorf("模型接口返回了无法解析的内容：%s", aiClipText(string(raw), AiChatErrorRunes))
	}
	if len(parsed.Choices) == 0 {
		return "", errors.New("模型没有返回内容，请检查模型名称")
	}
	text := strings.TrimSpace(parsed.Choices[0].Message.Content)
	if text == "" {
		return "", errors.New("模型返回了空内容，请稍后再试")
	}
	return text, nil
}

func aiPercentText(value Number, digits int) string {
	if !value.Valid {
		return "—"
	}
	return strconv.FormatFloat(value.Value, 'f', digits, 64) + "%"
}

func aiPickText(value Number) string {
	if !value.Valid {
		return "—"
	}
	if CurrentPlatform() == PlatformTft {
		return strconv.FormatFloat(value.Value, 'f', aiContextPercent, 64) + "%"
	}
	return strconv.FormatFloat(value.Value, 'f', aiContextPlaceDigit, 64) + "/8"
}

func aiNumberText(value Number, digits int) string {
	if !value.Valid {
		return "—"
	}
	return strconv.FormatFloat(value.Value, 'f', digits, 64)
}

func aiCountText(value Number) string {
	if !value.Valid {
		return "—"
	}
	return strconv.FormatFloat(value.Value, 'f', 0, 64)
}

func AiRankOrder(comps []CompSummary) []CompSummary {
	out := make([]CompSummary, 0, len(comps))
	for _, comp := range comps {
		if CompEnoughSamples(comp) {
			out = append(out, comp)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		left := out[i]
		right := out[j]
		leftValid := left.AvgPlacement.Valid
		rightValid := right.AvgPlacement.Valid
		if leftValid != rightValid {
			return leftValid
		}
		if leftValid && left.AvgPlacement.Value != right.AvgPlacement.Value {
			return left.AvgPlacement.Value < right.AvgPlacement.Value
		}
		if left.Top4Rate.Valid && right.Top4Rate.Valid && left.Top4Rate.Value != right.Top4Rate.Value {
			return left.Top4Rate.Value > right.Top4Rate.Value
		}
		return left.Name < right.Name
	})
	return out
}

func AiStrongest(comps []CompSummary) (CompSummary, bool) {
	ordered := AiRankOrder(comps)
	if len(ordered) == 0 {
		return CompSummary{}, false
	}
	return ordered[0], true
}

func aiCompRankLines(rank CompRankResult) []string {
	ordered := AiRankOrder(rank.Comps)
	if len(ordered) == 0 {
		return []string{"暂无阵容排行数据。"}
	}
	lines := make([]string, 0, len(ordered)+1)
	lines = append(lines, fmt.Sprintf("共 %d 套阵容，按场均排名从强到弱：", len(ordered)))
	for index, comp := range ordered {
		lines = append(lines, fmt.Sprintf("%d. %s | 场均排名 %s | 前四率 %s | 登顶率 %s | 出场率 %s | 场次 %s",
			index+1,
			comp.Name,
			aiNumberText(comp.AvgPlacement, aiContextPlaceDigit),
			aiPercentText(comp.Top4Rate, aiContextPercent),
			aiPercentText(comp.TopRate, aiContextPercent),
			aiPickText(comp.PickRate),
			aiCountText(comp.SampleCount),
		))
	}
	return lines
}

func aiDeltaText(row TrendRow, percent bool, digits int) string {
	if !row.HasDelta {
		return "—"
	}
	text := strconv.FormatFloat(row.Delta, 'f', digits, 64)
	if row.Delta > 0 {
		text = "+" + text
	}
	if percent {
		text += "%"
	}
	return text
}

func aiTrendIndex(rows []TrendRow) map[string]TrendRow {
	out := make(map[string]TrendRow, len(rows))
	for _, row := range rows {
		out[string(row.Comp.CompID)] = row
	}
	return out
}

func aiTrendLines(res CompTrendsResult) []string {
	platform := CurrentPlatform()
	top4 := PlatformRankTrends(platform, res, TrendMetricTop4)
	pick := aiTrendIndex(PlatformRankTrends(platform, res, TrendMetricPick))
	place := aiTrendIndex(PlatformRankTrends(platform, res, TrendMetricPlace))
	if len(top4) == 0 {
		return []string{"暂无趋势数据。"}
	}
	lines := []string{"每套阵容：近 3 天对比前 3 天，正数表示变好。"}
	limit := len(top4)
	if limit > aiTrendRankLimit {
		limit = aiTrendRankLimit
	}
	pickPercent := platform == PlatformTft
	pickDigits := aiContextPlaceDigit
	if pickPercent {
		pickDigits = aiContextPercent
	}
	for _, row := range top4[:limit] {
		id := string(row.Comp.CompID)
		pickRow := pick[id]
		placeRow := place[id]
		lines = append(lines, fmt.Sprintf("%s | 前四率Δ %s | 出场率Δ %s | 场均排名Δ %s",
			row.Comp.Name,
			aiDeltaText(row, true, aiContextPercent),
			aiDeltaText(pickRow, pickPercent, pickDigits),
			aiDeltaText(placeRow, false, aiContextPlaceDigit),
		))
	}
	return lines
}

func aiFindComp(rank CompRankResult, input AiInput) (CompSummary, bool) {
	for _, comp := range rank.Comps {
		if input.CompID != "" && string(comp.CompID) == input.CompID {
			return comp, true
		}
	}
	for _, comp := range rank.Comps {
		if input.CompName != "" && comp.Name == input.CompName {
			return comp, true
		}
	}
	return CompSummary{}, false
}

func aiHeroLines(detail CompDetail) []string {
	names := make([]string, 0, len(detail.Heroes))
	for _, hero := range detail.Heroes {
		label := hero.HeroName
		if label == "" {
			continue
		}
		if hero.Price.Valid {
			label += "(" + strconv.FormatFloat(hero.Price.Value, 'f', 0, 64) + "费)"
		}
		if hero.IsCarry {
			label += "[主C]"
		} else if hero.IsSubCarry {
			label += "[副C]"
		}
		names = append(names, label)
	}
	if len(names) == 0 {
		return nil
	}
	return []string{"英雄：" + strings.Join(names, "、")}
}

func aiCompDetailLines(ctx context.Context, comp CompSummary, version string) []string {
	lines := []string{
		"",
		"## 分析阵容：" + comp.Name,
		fmt.Sprintf("场均排名 %s | 前四率 %s | 登顶率 %s | 出场率 %s | 场次 %s",
			aiNumberText(comp.AvgPlacement, aiContextPlaceDigit),
			aiPercentText(comp.Top4Rate, aiContextPercent),
			aiPercentText(comp.TopRate, aiContextPercent),
			aiPickText(comp.PickRate),
			aiCountText(comp.SampleCount),
		),
	}
	detail, err := FetchCompDetail(ctx, string(comp.CompID), version, DefaultSetID, false)
	if err != nil {
		lines = append(lines, "这套阵容的详情读取失败。")
		return lines
	}
	lines = append(lines, aiHeroLines(detail)...)
	traits := make([]string, 0, len(detail.Traits))
	for _, trait := range detail.Traits {
		if trait.Name != "" {
			traits = append(traits, trait.Name)
		}
	}
	if len(traits) > 0 {
		lines = append(lines, "羁绊："+strings.Join(traits, "、"))
	}
	if strings.TrimSpace(detail.Desc) != "" {
		lines = append(lines, "说明："+strings.Join(strings.Fields(detail.Desc), " "))
	}
	if equips, err := FetchCompEquips(ctx, string(comp.CompID), version, false); err == nil && len(equips.Equips) > 0 {
		lines = append(lines, "", "## 携带装备统计")
		for _, item := range equips.Equips {
			lines = append(lines, fmt.Sprintf("%s | 阵内占比 %s | 前四率 %s | 场均排名 %s",
				item.Name,
				aiPercentText(item.PlayRate, aiContextPlaceDigit),
				aiPercentText(item.Top4Rate, aiContextPercent),
				aiNumberText(item.AvgPlacement, aiContextPlaceDigit),
			))
		}
	}
	if hexes, err := FetchCompHexes(ctx, string(comp.CompID), version, false); err == nil && len(hexes.Hexes) > 0 {
		lines = append(lines, "", "## 海克斯统计")
		for _, item := range hexes.Hexes {
			label := item.Name
			if len(item.Rounds) > 0 {
				label += "(" + strings.Join(item.Rounds, "/") + ")"
			}
			lines = append(lines, fmt.Sprintf("%s | 阵内占比 %s | 前四率 %s | 场均排名 %s",
				label,
				aiPercentText(item.PlayRate, aiContextPlaceDigit),
				aiPercentText(item.Top4Rate, aiContextPercent),
				aiNumberText(item.AvgPlacement, aiContextPlaceDigit),
			))
		}
	}
	return lines
}

func aiHandLines(handText string, rank CompRankResult) []string {
	lines := []string{"", "## 我的手牌", strings.TrimSpace(handText)}
	text := strings.TrimSpace(handText)
	if text == "" {
		lines = append(lines, "（我还没有填写手牌。）")
		return lines
	}
	matched := []string{}
	for _, comp := range AiRankOrder(rank.Comps) {
		hits := []string{}
		for _, hero := range comp.Heroes {
			if hero.HeroName != "" && strings.Contains(text, hero.HeroName) {
				hits = append(hits, hero.HeroName)
			}
		}
		if len(hits) == 0 {
			continue
		}
		matched = append(matched, fmt.Sprintf("%s | 命中英雄：%s | 前四率 %s | 场均排名 %s",
			comp.Name,
			strings.Join(hits, "、"),
			aiPercentText(comp.Top4Rate, aiContextPercent),
			aiNumberText(comp.AvgPlacement, aiContextPlaceDigit),
		))
	}
	if len(matched) == 0 {
		lines = append(lines, "", "## 手牌命中的阵容", "当前阵容排行里没有匹配到手牌英雄的阵容。")
		return lines
	}
	lines = append(lines, "", "## 手牌命中的阵容")
	lines = append(lines, matched...)
	return lines
}

func aiTruncateContext(lines []string, limit int) string {
	total := 0
	kept := make([]string, 0, len(lines))
	for _, line := range lines {
		size := utf8.RuneCountInString(line) + 1
		if limit > 0 && total+size > limit {
			kept = append(kept, "（数据过长，已按行截断。）")
			break
		}
		total += size
		kept = append(kept, line)
	}
	return strings.Join(kept, "\n")
}

func BuildAiContext(ctx context.Context, input AiInput) (string, error) {
	lines := []string{}
	rank, rankErr := FetchCompRank(ctx, DefaultSetID, false)
	version := rank.GameVersion
	if version == "" {
		if resolved, err := ResolveVersion(ctx, DefaultSetID); err == nil {
			version = resolved
		}
	}
	if version != "" {
		lines = append(lines, "当前版本："+version)
	}
	if rankErr != nil {
		lines = append(lines, "阵容排行读取失败。")
	} else {
		lines = append(lines, "", "## 阵容排行")
		lines = append(lines, aiCompRankLines(rank)...)
	}
	if trends, err := FetchCompTrends(ctx, DefaultSetID, false); err == nil {
		lines = append(lines, "", "## 近 3 天对比前 3 天")
		lines = append(lines, aiTrendLines(trends)...)
	} else {
		lines = append(lines, "", "## 近 3 天对比前 3 天", "趋势数据读取失败。")
	}
	switch input.SkillID {
	case AiSkillEquipPlan, AiSkillHexPlan, AiSkillPacing:
		if comp, ok := aiFindComp(rank, input); ok {
			lines = append(lines, aiCompDetailLines(ctx, comp, version)...)
		} else if input.CompName != "" {
			lines = append(lines, "", "## 分析阵容："+input.CompName, "没有在阵容排行里找到这套阵容。")
		}
	case AiSkillReverseComp:
		lines = append(lines, aiHandLines(input.HandText, rank)...)
	case AiSkillReview:
		lines = append(lines, "", "## 我的最近战绩", strings.TrimSpace(input.ReviewText))
		if strings.TrimSpace(input.ReviewText) == "" {
			lines = append(lines, "（我还没有填写战绩。）")
		}
	}
	text := aiTruncateContext(lines, AiContextRuneLimit)
	if strings.TrimSpace(text) == "" {
		if rankErr != nil {
			return "", rankErr
		}
		return "", errors.New("没有读到可用的数据")
	}
	return text, nil
}
