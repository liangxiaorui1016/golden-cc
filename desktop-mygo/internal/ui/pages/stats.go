package pages

import (
	"context"
	"errors"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/feedback"
	"github.com/ELY-Open-Source/CrychicUI/overlay"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/ui/components"
)

const (
	statsSortField             = "排序方式"
	statsSortSearch            = "搜索排序"
	statsSortEmpty             = "没有匹配的排序"
	statsSearchPrefix          = "搜索"
	statsRefreshLabel          = "刷新"
	statsClearSearch           = "清除搜索"
	statsEmptyHint             = "换一个关键词，或清除搜索条件。"
	statsCountSuffix           = " 条"
	statsUpdatedAt             = "更新于 "
	statsWaiting               = "正在读取统计…"
	statsPriceSuffix           = " 费"
	statsRoundsNone            = "阶段未知"
	statsTraitActive           = "激活 "
	statsEmptyPrefix           = "没有匹配“"
	statsEmptySuffix           = "”的"
	statsEmptyNone             = "暂无"
	statsEmptyTail             = "数据"
	statsLoadFailed            = "数据加载失败"
	statsOpenPrefix            = "查看"
	statsPreviewPrefix         = "预览"
	statsAugmentTitle          = "强化符文排行"
	statsAugmentStartLabel     = "开始统计"
	statsAugmentRerunLabel     = "重新统计"
	statsAugmentAborted        = "统计中断"
	statsAugmentRunningHead    = "正在统计 "
	statsAugmentRunningTail    = " 个强化符文，首次约 9 分钟。可以先去其它页面，回到这里会接着显示进度，统计完成自动出榜。"
	statsAugmentGuideText      = "云顶没有现成的强化符文排行接口，需要按当前版本逐个统计每个强化符文的对局数据，首次约 9 分钟。结果按版本和日期记在本机，24 小时内再次打开可直接查看。"
	statsRowHeight     float32 = 56
	statsIconSize      float32 = 36
	statsItemIconSize  float32 = 20
	statsHeroIconSize  float32 = 24
	statsRecommendW    float32 = 96
	statsAvgW          float32 = 48
	statsRateW         float32 = 56
	statsSampleW       float32 = 64
	statsNameGap       float32 = 10
	statsPreviewSize   float32 = 52
	statsPreviewWidth  float32 = 384
)

var statsSortLabels = []string{
	"平均排名（低→高）",
	"前四率（高→低）",
	"登顶率（高→低）",
	"出场率（高→低）",
	"场次（高→低）",
}

var statsSortKeys = []string{"avgPlacement", "top4Rate", "topRate", "playRate", "sampleCount"}

var statsAugmentPollInterval = 150 * time.Millisecond

var statsColumnLabels = []string{"均排", "前四", "登顶", "出场", "场次"}

var statsColumnWidths = []float32{statsAvgW, statsRateW, statsRateW, statsRateW, statsSampleW}

type statsMeta struct {
	Title       string
	Eyebrow     string
	Placeholder string
	Noun        string
}

func statsMetaOf(kind data.StatsKind) statsMeta {
	switch kind {
	case data.StatsEquip:
		return statsMeta{Title: "装备", Eyebrow: "资料库 · 成装", Placeholder: "搜索装备…", Noun: "装备"}
	case data.StatsHex:
		return statsMeta{Title: "海克斯", Eyebrow: "资料库 · 强化符文", Placeholder: "搜索海克斯…", Noun: "海克斯"}
	case data.StatsTrait:
		return statsMeta{Title: "羁绊", Eyebrow: "资料库 · 羁绊", Placeholder: "搜索羁绊…", Noun: "羁绊"}
	}
	return statsMeta{Title: "英雄", Eyebrow: "资料库 · 棋子", Placeholder: "搜索英雄…", Noun: "英雄"}
}

func statsKindOf(kind app.StatsKind) data.StatsKind {
	switch kind {
	case app.StatsEquip:
		return data.StatsEquip
	case app.StatsHex:
		return data.StatsHex
	case app.StatsTrait:
		return data.StatsTrait
	}
	return data.StatsHero
}

func statsSortKey(label string) string {
	for index, name := range statsSortLabels {
		if name == label {
			return statsSortKeys[index]
		}
	}
	return statsSortKeys[0]
}

type statsLoaded struct {
	Hero  []data.HeroStatsRow
	Equip []data.EquipStatsRow
	Hex   []data.HexStatsRow
	Trait []data.TraitStatsRow
}

func statsFetch(ctx context.Context, kind data.StatsKind) (statsLoaded, error) {
	var out statsLoaded
	switch kind {
	case data.StatsEquip:
		rows, err := data.PlatformEquipStats(ctx, data.PlatformQuery{})
		out.Equip = rows
		return out, err
	case data.StatsHex:
		rows, err := data.PlatformHexStats(ctx, data.PlatformQuery{})
		out.Hex = rows
		return out, err
	case data.StatsTrait:
		rows, err := data.PlatformTraitStats(ctx, data.PlatformQuery{})
		out.Trait = rows
		return out, err
	}
	rows, err := data.PlatformHeroStats(ctx, data.PlatformQuery{})
	out.Hero = rows
	return out, err
}

func statsLoadedCount(kind data.StatsKind, loaded *statsLoaded) int {
	if loaded == nil {
		return 0
	}
	switch kind {
	case data.StatsEquip:
		return len(loaded.Equip)
	case data.StatsHex:
		return len(loaded.Hex)
	case data.StatsTrait:
		return len(loaded.Trait)
	}
	return len(loaded.Hero)
}

type statsRecommend struct {
	Key     string
	Name    string
	Picture string
	Price   int
	Hero    bool
}

type statsRowView struct {
	Key          string
	Name         string
	Picture      string
	Icon         string
	Price        int
	Sub          string
	Recommended  []statsRecommend
	AvgPlacement *float64
	Top4Rate     *float64
	TopRate      *float64
	PlayRate     *float64
	SampleCount  *float64
	Search       string
}

func statsHeroRows(rows []data.HeroStatsRow) []statsRowView {
	out := make([]statsRowView, 0, len(rows))
	for _, row := range rows {
		view := statsRowView{
			Key:          string(row.HeroID),
			Name:         row.Name,
			Picture:      row.Picture,
			Price:        int(row.Price.Float()),
			AvgPlacement: row.AvgPlacement.Ptr(),
			Top4Rate:     row.Top4Rate.Ptr(),
			TopRate:      row.TopRate.Ptr(),
			PlayRate:     row.PlayRate.Ptr(),
			SampleCount:  row.SampleCount.Ptr(),
		}
		if row.Price.Valid {
			view.Sub = strconv.Itoa(int(row.Price.Float())) + statsPriceSuffix
		} else {
			view.Sub = compUnknown + statsPriceSuffix
		}
		parts := []string{row.Name}
		for _, equip := range row.RecommendedEquips {
			parts = append(parts, equip.Name)
			view.Recommended = append(view.Recommended, statsRecommend{
				Key:     string(equip.EquipID),
				Name:    equip.Name,
				Picture: equip.Picture,
			})
		}
		view.Search = strings.ToLower(strings.Join(parts, " "))
		out = append(out, view)
	}
	return out
}

func statsEquipRows(rows []data.EquipStatsRow) []statsRowView {
	out := make([]statsRowView, 0, len(rows))
	for _, row := range rows {
		view := statsRowView{
			Key:          string(row.EquipID),
			Name:         row.Name,
			Picture:      row.Picture,
			AvgPlacement: row.AvgPlacement.Ptr(),
			Top4Rate:     row.Top4Rate.Ptr(),
			TopRate:      row.TopRate.Ptr(),
			PlayRate:     row.PlayRate.Ptr(),
			SampleCount:  row.SampleCount.Ptr(),
		}
		parts := []string{row.Name}
		for _, hero := range row.RecommendedHeroes {
			parts = append(parts, hero.Name)
			view.Recommended = append(view.Recommended, statsRecommend{
				Key:     string(hero.HeroID),
				Name:    hero.Name,
				Picture: hero.Picture,
				Hero:    true,
			})
		}
		view.Search = strings.ToLower(strings.Join(parts, " "))
		out = append(out, view)
	}
	return out
}

func statsHexRows(rows []data.HexStatsRow, season *data.OfficialSeason) []statsRowView {
	out := make([]statsRowView, 0, len(rows))
	for _, row := range rows {
		view := statsRowView{
			Key:          string(row.HexID),
			Name:         row.Name,
			Icon:         row.Icon,
			AvgPlacement: row.AvgPlacement.Ptr(),
			Top4Rate:     row.Top4Rate.Ptr(),
			TopRate:      row.TopRate.Ptr(),
			PlayRate:     row.PlayRate.Ptr(),
			SampleCount:  row.SampleCount.Ptr(),
		}
		if platformTft() {
			view.Sub = data.TftHexQuality(season, string(row.HexID), row.Name)
			if view.Sub == "" {
				view.Sub = hexLabelTft
			}
		} else {
			view.Sub = statsHexRounds(row.Rounds)
		}
		parts := append([]string{row.Name}, row.Rounds...)
		view.Search = strings.ToLower(strings.Join(parts, " "))
		out = append(out, view)
	}
	return out
}

func statsHexRounds(rounds []string) string {
	trimmed := make([]string, 0, len(rounds))
	for _, round := range rounds {
		if text := strings.TrimSpace(round); text != "" {
			trimmed = append(trimmed, text)
		}
	}
	if len(trimmed) == 0 {
		return statsRoundsNone
	}
	return strings.Join(trimmed, " / ")
}

func statsTraitRows(rows []data.TraitStatsRow, season *data.OfficialSeason) []statsRowView {
	out := make([]statsRowView, 0, len(rows))
	for _, row := range rows {
		view := statsRowView{
			Key:          string(row.TraitID),
			Name:         row.Name,
			Picture:      row.Picture,
			Sub:          statsTraitThresholds(row, season),
			AvgPlacement: row.AvgPlacement.Ptr(),
			Top4Rate:     row.Top4Rate.Ptr(),
			TopRate:      row.TopRate.Ptr(),
			PlayRate:     row.PlayRate.Ptr(),
			SampleCount:  row.SampleCount.Ptr(),
		}
		view.Search = strings.ToLower(row.Name)
		out = append(out, view)
	}
	return out
}

func statsTraitThresholds(row data.TraitStatsRow, season *data.OfficialSeason) string {
	entries := data.TraitTierEntries(season, row.TraitID, row.Name)
	if len(entries) == 0 {
		return ""
	}
	first := entries[0]
	if list := first.Text("numList"); list != "" {
		parts := strings.Split(list, "|")
		trimmed := make([]string, 0, len(parts))
		for _, part := range parts {
			if text := strings.TrimSpace(part); text != "" {
				trimmed = append(trimmed, text)
			}
		}
		if len(trimmed) > 0 {
			return statsTraitActive + strings.Join(trimmed, " / ")
		}
	}
	if num := first.Str("num"); num != "" {
		return statsTraitActive + num
	}
	return ""
}

func statsRowsOf(kind data.StatsKind, loaded *statsLoaded, season *data.OfficialSeason) []statsRowView {
	if loaded == nil {
		return nil
	}
	switch kind {
	case data.StatsEquip:
		return statsEquipRows(loaded.Equip)
	case data.StatsHex:
		return statsHexRows(loaded.Hex, season)
	case data.StatsTrait:
		return statsTraitRows(loaded.Trait, season)
	}
	return statsHeroRows(loaded.Hero)
}

func statsValue(value *float64, fallback float64) float64 {
	if value == nil {
		return fallback
	}
	return *value
}

func statsMetric(row statsRowView, key string) float64 {
	switch key {
	case "top4Rate":
		return statsValue(row.Top4Rate, -1)
	case "topRate":
		return statsValue(row.TopRate, -1)
	case "playRate":
		return statsValue(row.PlayRate, -1)
	case "sampleCount":
		return statsValue(row.SampleCount, -1)
	}
	return statsValue(row.AvgPlacement, 999)
}

func statsFilterSort(rows []statsRowView, query string, sortLabel string) []statsRowView {
	key := statsSortKey(sortLabel)
	needle := strings.ToLower(strings.TrimSpace(query))
	out := make([]statsRowView, 0, len(rows))
	for _, row := range rows {
		if needle != "" && !strings.Contains(row.Search, needle) {
			continue
		}
		out = append(out, row)
	}
	sort.SliceStable(out, func(i, j int) bool {
		left := statsMetric(out[i], key)
		right := statsMetric(out[j], key)
		if left == right {
			return out[i].Name < out[j].Name
		}
		if key == "avgPlacement" {
			return left < right
		}
		return left > right
	})
	return out
}

type statsKey struct {
	Loaded   *statsLoaded
	Err      error
	Season   *data.OfficialSeason
	Query    string
	Sort     string
	Selected string
}

func statsSelectedRow(kind data.StatsKind, current statsKey) (data.StatsKind, statsRowView, bool) {
	if current.Selected == "" || kind == data.StatsHero {
		return kind, statsRowView{}, false
	}
	for _, row := range statsRowsOf(kind, current.Loaded, current.Season) {
		if row.Key == current.Selected {
			return kind, row, true
		}
	}
	return kind, statsRowView{}, false
}

func statsSubtitle(kind data.StatsKind, current statsKey) string {
	if current.Err != nil || current.Loaded == nil {
		return statsWaiting
	}
	return strconv.Itoa(statsLoadedCount(kind, current.Loaded)) + statsCountSuffix
}

func statsMetaText(current statsKey) string {
	if current.Err != nil || current.Loaded == nil {
		return ""
	}
	return statsUpdatedAt + clockShort()
}

func statsEmptyText(meta statsMeta, query string) string {
	if trimmed := strings.TrimSpace(query); trimmed != "" {
		return statsEmptyPrefix + trimmed + statsEmptySuffix + meta.Noun
	}
	return statsEmptyNone + meta.Noun + statsEmptyTail
}

func statsRecommendLabel(kind data.StatsKind) string {
	switch kind {
	case data.StatsHero:
		return "推荐装备"
	case data.StatsEquip:
		return "推荐英雄"
	}
	return ""
}

func statsCellStyle(width float32, muted bool) s.Attr {
	ink := s.Palette.Text
	if muted {
		ink = s.Palette.TextMuted
	}
	return s.Of(
		s.Width(width),
		s.NoShrink(true),
		s.TextAlign(s.End),
		s.FontSize(14),
		s.TextColor(ink),
	)
}

func statsToolbar(query *ui.Signal[string], sortLabel *ui.Signal[string], sortOpen *ui.Signal[bool], meta statsMeta) ui.Element {
	return ui.Row().Style(s.Of(
		s.Width(s.Fill),
		s.NoShrink(true),
		s.Wrap(true),
		s.Align(s.Center),
		s.Gap(8),
		s.Padding(12),
		s.Radius(16),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Background(s.Palette.Surface),
	)).Children(func() {
		ui.Box().Style(s.Of(s.Grow(1), s.MinWidth(192))).Children(func() {
			ui.SearchField(query).Placeholder(meta.Placeholder).Label(statsSearchPrefix + meta.Noun)
		})
		overlay.SelectMenu(statsSortField, statsSortLabels, sortLabel, sortOpen, overlay.SelectMenuOptions{
			Placeholder: statsSortLabels[0],
			Search:      statsSortSearch,
			Empty:       statsSortEmpty,
		})
	})
}

func statsHeaderRow(meta statsMeta, kind data.StatsKind) {
	ui.Row().Style(s.Of(
		s.Width(s.Fill),
		s.NoShrink(true),
		s.Align(s.Center),
		s.Gap(8),
		s.Padding(12, 8, 8, 8),
		s.BorderWidth(s.Pad(0, 0, 1, 0)),
		s.BorderColor(s.Palette.Border),
	)).Children(func() {
		ui.Box().Style(s.Of(s.Grow(1), s.MinWidth(0))).Children(func() {
			ui.Text(meta.Noun).Style(s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted)))
		})
		ui.Box().Style(s.Of(
			s.Width(statsRecommendW),
			s.NoShrink(true),
			s.Align(s.End),
		)).Children(func() {
			if label := statsRecommendLabel(kind); label != "" {
				ui.Text(label).Style(s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted)))
			}
		})
		for index, label := range statsColumnLabels {
			ui.Text(label).Style(s.Of(
				s.Width(statsColumnWidths[index]),
				s.NoShrink(true),
				s.TextAlign(s.End),
				s.FontSize(12),
				s.TextColor(s.Palette.TextMuted),
			))
		}
	})
}

func statsIcon(kind data.StatsKind, view statsRowView) ui.Element {
	switch kind {
	case data.StatsEquip:
		return components.GameIcon(components.IconProps{Name: view.Name, Picture: view.Picture, Size: statsIconSize})
	case data.StatsHex:
		return components.GameIcon(components.IconProps{Name: view.Name, Picture: view.Icon, Size: statsIconSize})
	case data.StatsTrait:
		return components.TraitIcon(components.IconProps{Name: view.Name, Picture: view.Picture, Size: statsIconSize})
	}
	return components.HeroPortrait(components.HeroPortraitProps{
		Name:    view.Name,
		Picture: view.Picture,
		Price:   view.Price,
		Size:    statsIconSize,
	})
}

func statsIdentity(kind data.StatsKind, view statsRowView, season *data.OfficialSeason) {
	ui.Row().Style(s.Of(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Gap(statsNameGap))).Children(func() {
		anchor := ui.Box().Style(s.Of(s.NoShrink(true))).Label(statsPreviewPrefix + view.Name).Children(func() {
			statsIcon(kind, view)
		})
		if kind != data.StatsHero {
			components.HoverCard(components.HoverCardProps{
				Label:  statsPreviewPrefix + view.Name,
				Anchor: anchor,
				Width:  statsPreviewWidth,
				Content: func() {
					components.StatsPreview(components.StatsPreviewProps{
						Kind: kind,
						Row: components.StatDetailRow{
							Name:         view.Name,
							Picture:      view.Picture,
							Icon:         view.Icon,
							EntityID:     view.Key,
							AvgPlacement: view.AvgPlacement,
							Top4Rate:     view.Top4Rate,
							PlayRate:     view.PlayRate,
						},
						Season: season,
						Size:   statsPreviewSize,
					})
				},
			})
		}
		ui.Column().Style(s.Of(s.Grow(1), s.MinWidth(0), s.Gap(2))).Children(func() {
			ui.Text(view.Name).Style(s.Of(
				s.FontSize(14),
				s.FontWeight(s.Medium),
				s.TextColor(s.Palette.Text),
				s.SingleLine(true),
			))
			if view.Sub != "" {
				ui.Text(view.Sub).Style(s.Of(
					s.FontSize(12),
					s.TextColor(s.Palette.TextMuted),
					s.SingleLine(true),
				))
			}
		})
	})
}

func statsRecommended(kind data.StatsKind, view statsRowView) {
	ui.Row().Style(s.Of(
		s.Width(statsRecommendW),
		s.NoShrink(true),
		s.Align(s.Center),
		s.Justify(s.End),
		s.Gap(4),
	)).Children(func() {
		limit := min(len(view.Recommended), 3)
		for _, item := range view.Recommended[:limit] {
			if item.Hero {
				components.HeroPortrait(components.HeroPortraitProps{
					Name:    item.Name,
					Picture: item.Picture,
					Size:    statsHeroIconSize,
				})
				continue
			}
			components.ItemIcon(components.IconProps{Name: item.Name, Picture: item.Picture, Size: statsItemIconSize})
		}
	})
}

func statsRow(kind data.StatsKind, view statsRowView, season *data.OfficialSeason, onOpen func()) ui.Element {
	clickable := kind != data.StatsHero
	attrs := []s.Attr{
		s.Width(s.Fill),
		s.NoShrink(true),
		s.Height(statsRowHeight),
		s.Align(s.Center),
		s.Gap(8),
		s.Padding(0, 8),
		s.BorderWidth(s.Pad(0, 0, 1, 0)),
		s.BorderColor(s.Palette.Border),
	}
	if clickable {
		attrs = append(attrs, s.Cursor(s.CursorPointer), s.Hover(s.Background(s.Palette.SurfaceHover)))
	}
	row := ui.Row().Style(s.Of(attrs...))
	if clickable {
		row = row.Label(statsOpenPrefix + view.Name).OnClick(onOpen)
	}
	return row.Children(func() {
		statsIdentity(kind, view, season)
		statsRecommended(kind, view)
		ui.Text(components.FormatNumber(view.AvgPlacement)).Style(s.Of(
			statsCellStyle(statsAvgW, false),
			s.FontWeight(s.Semibold),
		))
		ui.Text(components.FormatPercent(view.Top4Rate)).Style(statsCellStyle(statsRateW, false))
		ui.Text(components.FormatPercent(view.TopRate)).Style(statsCellStyle(statsRateW, false))
		ui.Text(components.FormatPlayRate(view.PlayRate)).Style(statsCellStyle(statsRateW, false))
		ui.Text(components.FormatCompact(view.SampleCount)).Style(statsCellStyle(statsSampleW, true))
	})
}

func statsDetailTarget(kind data.StatsKind, loaded *statsLoaded, view statsRowView) components.StatsDetailTarget {
	if loaded == nil {
		return components.StatsDetailTarget{Kind: kind, Name: view.Name}
	}
	switch kind {
	case data.StatsEquip:
		for _, row := range loaded.Equip {
			if string(row.EquipID) == view.Key {
				return components.StatsDetailFromEquip(row)
			}
		}
	case data.StatsHex:
		for _, row := range loaded.Hex {
			if string(row.HexID) == view.Key {
				return components.StatsDetailFromHex(row)
			}
		}
	case data.StatsTrait:
		for _, row := range loaded.Trait {
			if string(row.TraitID) == view.Key {
				return components.StatsDetailFromTrait(row)
			}
		}
	}
	return components.StatsDetailTarget{Kind: kind, Name: view.Name}
}

func statsDetailPanel(kind data.StatsKind, current statsKey, view statsRowView, onBack func()) ui.Element {
	return components.StatsDetail(components.StatsDetailProps{
		Target: statsDetailTarget(kind, current.Loaded, view),
		Season: current.Season,
		OnBack: onBack,
	})
}

func statsAugmentPercent(state data.TftAugmentTask) float64 {
	if state.Total <= 0 {
		return 0
	}
	return float64(state.Done) / float64(state.Total) * 100
}

func statsAugmentRunningText(state data.TftAugmentTask) string {
	return statsAugmentRunningHead + strconv.Itoa(state.Done) + "/" + strconv.Itoa(state.Total) + statsAugmentRunningTail
}

func statsAugmentNoteStyle() s.Attr {
	return s.Of(s.FontSize(14), s.LineHeight(1.6), s.TextColor(s.Palette.TextMuted))
}

func statsAugmentPanel(task *ui.Signal[data.TftAugmentTask], start func()) ui.Element {
	accent := app.Tokens.Chart[2]
	return ui.Box().Style(s.Of(s.Width(s.Fill), s.Padding(0, 24, 24, 24))).Children(func() {
		components.Panel(components.PanelProps{
			Extra: []s.Attr{s.Gap(12), s.Padding(20)},
			Children: func() {
				components.SectionHeader(components.SectionHeaderProps{Title: statsAugmentTitle, Accent: accent})
				ui.DynamicOn(func() data.TftAugmentTask { return task.Get() }, func(state data.TftAugmentTask) {
					if state.Running {
						ui.Text(statsAugmentRunningText(state)).Style(statsAugmentNoteStyle())
						percent := statsAugmentPercent(state)
						components.MeterBar(&percent, accent)
					} else {
						ui.Text(statsAugmentGuideText).Style(statsAugmentNoteStyle())
						ui.Row().Style(s.Of(s.Align(s.Center), s.Gap(8))).Children(func() {
							button.Solid(statsAugmentStartLabel, start)
						})
					}
					if state.Error == "" {
						return
					}
					ui.Column().Style(s.Of(s.Gap(4))).Children(func() {
						ui.Text(statsAugmentAborted).Style(s.Of(
							s.FontSize(14),
							s.FontWeight(s.Medium),
							s.TextColor(app.Tokens.Down),
						))
						ui.Text(components.ErrorText(errors.New(state.Error))).Style(statsAugmentNoteStyle())
					})
				})
			},
		})
	})
}

func Stats(a *app.App) ui.Element {
	kind := statsKindOf(a.Current().Kind)
	meta := statsMetaOf(kind)
	query := ui.NewSignal("")
	sortLabel := ui.NewSignal(statsSortLabels[0])
	sortOpen := ui.NewSignal(false)
	selected := ui.NewSignal("")
	dataRes := newResource(func(ctx context.Context) (statsLoaded, error) {
		return statsFetch(ctx, kind)
	})
	seasonRes := newResource(func(ctx context.Context) (*data.OfficialSeason, error) {
		if kind == data.StatsHero {
			return nil, nil
		}
		return data.PlatformSeason(ctx, data.PlatformQuery{})
	})
	state := func() statsKey {
		return statsKey{
			Loaded:   dataRes.loaded(),
			Err:      dataRes.failed(),
			Season:   deref(seasonRes.loaded()),
			Query:    query.Get(),
			Sort:     sortLabel.Get(),
			Selected: selected.Get(),
		}
	}
	hasDetail := func() bool {
		_, _, ok := statsSelectedRow(kind, state())
		return ok
	}
	clear := func() {
		query.Set("")
	}
	return components.PageEnter(func() {
		host := ui.Current()
		augmentTask := ui.NewSignal(data.TftAugmentTaskState())
		watching := false
		watch := func() {
			if watching {
				return
			}
			watching = true
			initial := data.TftAugmentTaskState().Stamp
			go func() {
				for {
					time.Sleep(statsAugmentPollInterval)
					next := data.TftAugmentTaskState()
					host.Post(func() { augmentTask.Set(next) })
					if next.Running {
						continue
					}
					host.Post(func() {
						watching = false
						if next.Stamp > initial {
							dataRes.reload()
						}
					})
					return
				}
			}()
		}
		startAugment := func() {
			data.TftAugmentBoardStart()
			augmentTask.Set(data.TftAugmentTaskState())
			watch()
		}
		guiding := func() bool {
			if !platformTft() || kind != data.StatsHex || dataRes.failed() != nil {
				return false
			}
			loaded := dataRes.loaded()
			return loaded != nil && len(loaded.Hex) == 0
		}
		if platformTft() && data.TftAugmentTaskState().Running {
			watch()
		}
		ui.Show(func() bool { return !hasDetail() }, func() {
			ui.Column().Style(s.Of(s.Width(s.Fill), s.NoShrink(true))).Children(func() {
				ui.DynamicOn(func() statsKey { return state() }, func(current statsKey) {
					components.PageHeader(components.Head{
						Title:    meta.Title,
						Eyebrow:  meta.Eyebrow,
						Subtitle: statsSubtitle(kind, current),
						Meta:     statsMetaText(current),
						Actions: func() {
							ui.Row().Style(s.Of(s.Align(s.Center), s.Gap(8))).Children(func() {
								if platformTft() && kind == data.StatsHex && current.Loaded != nil && len(current.Loaded.Hex) > 0 {
									button.LoadingButton(statsAugmentRerunLabel, func() bool {
										return augmentTask.Get().Running
									}, startAugment)
								}
								button.Ghost(statsRefreshLabel, dataRes.reload)
							})
						},
					})
				})
				ui.Show(func() bool { return !guiding() }, func() {
					ui.Row().Style(s.Of(s.Width(s.Fill), s.NoShrink(true), s.Padding(0, 24, 0, 24))).Children(func() {
						statsToolbar(query, sortLabel, sortOpen, meta)
					})
				})
			})
			ui.Show(guiding, func() {
				statsAugmentPanel(augmentTask, startAugment)
			}, func() {
				ui.DynamicOn(func() statsKey { return state() }, func(current statsKey) {
					statsListBody(kind, meta, current, dataRes.reload, clear, func(key string) { selected.Set(key) })
				})
			})
		}, func() {
			ui.DynamicOn(func() statsKey { return state() }, func(current statsKey) {
				_, view, ok := statsSelectedRow(kind, current)
				if !ok {
					return
				}
				statsDetailPanel(kind, current, view, func() { selected.Set("") })
			})
		})
	})
}

func statsListBody(kind data.StatsKind, meta statsMeta, current statsKey, reload func(), clear func(), open func(key string)) {
	if current.Err != nil {
		ui.Row().Style(s.Of(s.Width(s.Fill), s.Padding(0, 24, 16, 24))).Children(func() {
			pageAlert(meta.Noun+statsLoadFailed, current.Err, reload)
		})
		return
	}
	if current.Loaded == nil {
		components.LoadingRows(0)
		return
	}
	rows := statsFilterSort(statsRowsOf(kind, current.Loaded, current.Season), current.Query, current.Sort)
	if len(rows) == 0 {
		ui.Column().Style(s.Of(s.Width(s.Fill), s.Grow(1), s.Align(s.Center), s.Justify(s.Center))).Children(func() {
			feedback.EmptyState("search", statsEmptyText(meta, current.Query), statsEmptyHint, statsClearSearch, clear)
		})
		return
	}
	ui.Box().Style(s.Of(
		s.Grow(1),
		s.MinHeight(0),
		s.Padding(0, 24, 24, 24),
	)).Children(func() {
		ui.Column().Style(s.Of(
			s.Width(s.Fill),
			s.Grow(1),
			s.MinHeight(0),
			s.Overflow(s.Clip),
			s.Radius(16),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.Background(s.Palette.Surface),
		)).Children(func() {
			statsHeaderRow(meta, kind)
			ui.ScrollView().Style(s.Of(s.Grow(1), s.MinHeight(0))).Children(func() {
				ui.Column().Style(s.Of(s.Width(s.Fill), s.Padding(0, 8, 8, 8))).Children(func() {
					for _, row := range rows {
						item := row
						statsRow(kind, item, current.Season, func() { open(item.Key) })
					}
				})
			})
		})
	})
}
