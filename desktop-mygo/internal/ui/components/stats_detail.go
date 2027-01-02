package components

import (
	"context"
	"strconv"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
)

const (
	statDetailEquipLabel           = "装备"
	statDetailHexLabel             = "海克斯"
	statDetailTraitLabel           = "羁绊"
	statDetailBackPrefix           = "返回"
	statDetailBackSuffix           = "列表"
	statDetailNoDesc               = "暂无说明"
	statDetailHexTft               = "强化符文"
	statDetailGuestLabel           = "当前客串"
	statDetailRecipeTitle          = "合成路径"
	statDetailHeroesTitle          = "推荐英雄"
	statDetailRoundsTitle          = "适用阶段"
	statDetailNoRounds             = "暂无阶段数据"
	statDetailTiersTitle           = "激活档位"
	statDetailNoTierStats          = "暂无数据"
	statDetailLevelPrefix          = "强化等级 "
	statDetailTierSuffix           = " 档"
	statDetailGuestColon           = "当前客串："
	statDetailGuestColonEn         = "当前客串:"
	statDetailRoundDash            = "—"
	statDetailPlusIcon             = "plus"
	statDetailArrowIcon            = "arrow-down"
	statDetailRecipeMin    float32 = 320
	statDetailHeroesMin    float32 = 420
	statDetailPartIcon     float32 = 52
	statDetailResultIcon   float32 = 56
	statDetailPartNameW    float32 = 96
	statDetailTierIcon     float32 = 40
	statDetailTierStatsW   float32 = 80
	statDetailRoundMin     float32 = 150
)

type statLoad[T any] struct {
	value *ui.Signal[*T]
}

func newStatLoad[T any](fetch func(ctx context.Context) (T, error)) *statLoad[T] {
	load := &statLoad[T]{value: ui.NewSignal[*T](nil)}
	host := ui.Current()
	go func() {
		value, err := fetch(context.Background())
		if err != nil {
			return
		}
		host.Post(func() {
			load.value.Set(&value)
		})
	}()
	return load
}

func (l *statLoad[T]) loaded() *T {
	return l.value.Get()
}

type StatsDetailTarget struct {
	Kind              data.StatsKind
	Name              string
	Picture           string
	Icon              string
	EntityID          string
	AvgPlacement      *float64
	Top4Rate          *float64
	TopRate           *float64
	PlayRate          *float64
	SampleCount       *float64
	Rounds            []string
	RoundStats        []data.RoundStat
	Tiers             []data.TraitTierStatsRow
	RecommendedHeroes []data.RecommendedHero
}

func StatsDetailFromEquip(row data.EquipStatsRow) StatsDetailTarget {
	return StatsDetailTarget{
		Kind:              data.StatsEquip,
		Name:              row.Name,
		Picture:           row.Picture,
		EntityID:          string(row.EquipID),
		AvgPlacement:      row.AvgPlacement.Ptr(),
		Top4Rate:          row.Top4Rate.Ptr(),
		TopRate:           row.TopRate.Ptr(),
		PlayRate:          row.PlayRate.Ptr(),
		SampleCount:       row.SampleCount.Ptr(),
		RecommendedHeroes: row.RecommendedHeroes,
	}
}

func StatsDetailFromHex(row data.HexStatsRow) StatsDetailTarget {
	return StatsDetailTarget{
		Kind:         data.StatsHex,
		Name:         row.Name,
		Icon:         row.Icon,
		EntityID:     string(row.HexID),
		AvgPlacement: row.AvgPlacement.Ptr(),
		Top4Rate:     row.Top4Rate.Ptr(),
		TopRate:      row.TopRate.Ptr(),
		PlayRate:     row.PlayRate.Ptr(),
		SampleCount:  row.SampleCount.Ptr(),
		Rounds:       row.Rounds,
		RoundStats:   row.RoundStats,
	}
}

func StatsDetailFromTrait(row data.TraitStatsRow) StatsDetailTarget {
	return StatsDetailTarget{
		Kind:         data.StatsTrait,
		Name:         row.Name,
		Picture:      row.Picture,
		EntityID:     string(row.TraitID),
		AvgPlacement: row.AvgPlacement.Ptr(),
		Top4Rate:     row.Top4Rate.Ptr(),
		TopRate:      row.TopRate.Ptr(),
		PlayRate:     row.PlayRate.Ptr(),
		SampleCount:  row.SampleCount.Ptr(),
		Tiers:        row.Tiers,
	}
}

type StatsDetailProps struct {
	Target    StatsDetailTarget
	Season    *data.OfficialSeason
	OnBack    func()
	BackLabel string
	HexInfoID string
}

func statDetailLabel(kind data.StatsKind) string {
	switch kind {
	case data.StatsEquip:
		return statDetailEquipLabel
	case data.StatsHex:
		return statDetailHexLabel
	}
	return statDetailTraitLabel
}

func statDetailMediaKind(kind data.StatsKind) data.MediaKind {
	switch kind {
	case data.StatsEquip:
		return data.MediaEquip
	case data.StatsHex:
		return data.MediaHex
	}
	return data.MediaTrait
}

func statDetailHexID(props StatsDetailProps) string {
	if props.HexInfoID != "" {
		return props.HexInfoID
	}
	return props.Target.EntityID
}

func statDetailTft() bool {
	return data.CurrentPlatform() == data.PlatformTft
}

func statDetailShowDesc(target StatsDetailTarget, parts data.TraitParts) bool {
	if len(parts.Lines) > 0 || len(parts.Picks) > 0 {
		return true
	}
	return target.Kind != data.StatsHex || !statDetailTft()
}

func statDetailShowStrip(target StatsDetailTarget) bool {
	if target.Kind != data.StatsHex || !statDetailTft() {
		return true
	}
	return target.SampleCount != nil && *target.SampleCount > 0
}

func statDetailChip(props StatsDetailProps) string {
	target := props.Target
	switch target.Kind {
	case data.StatsEquip:
		if kind := data.EquipEntry(props.Season, target.EntityID, target.Name).Text("type"); kind != "" {
			return kind
		}
		return statDetailEquipLabel
	case data.StatsHex:
		if statDetailTft() {
			if label := data.TftHexQuality(props.Season, statDetailHexID(props), target.Name); label != "" {
				return label
			}
			return statDetailHexTft
		}
		entry := data.HexEntry(props.Season, statDetailHexID(props), target.Name)
		if level := entry.Text("level"); level != "" {
			return statDetailLevelPrefix + level
		}
		return statDetailHexLabel
	}
	if count := len(data.TraitTiers(data.TraitTierEntries(props.Season, target.EntityID, target.Name))); count > 0 {
		return strconv.Itoa(count) + statDetailTierSuffix
	}
	return statDetailTraitLabel
}

func statDetailPicture(props StatsDetailProps) string {
	target := props.Target
	switch target.Kind {
	case data.StatsEquip:
		return target.Picture
	case data.StatsHex:
		entry := data.HexEntry(props.Season, statDetailHexID(props), target.Name)
		return firstNonEmpty(entry.Icon(), entry.Picture(), target.Icon)
	}
	return target.Picture
}

func statDetailParts(props StatsDetailProps) data.TraitParts {
	target := props.Target
	switch target.Kind {
	case data.StatsEquip:
		lines := data.EquipDescriptionParts(data.EquipEntry(props.Season, target.EntityID, target.Name))
		return data.TraitParts{Lines: lines, Picks: []string{}}
	case data.StatsHex:
		lines := data.HexDescriptionParts(data.HexEntry(props.Season, statDetailHexID(props), target.Name))
		return data.TraitParts{Lines: lines, Picks: []string{}}
	}
	return data.TraitDescriptionParts(data.TraitTierEntries(props.Season, target.EntityID, target.Name))
}

func statDetailHeroes(props StatsDetailProps) []HeroItem {
	target := props.Target
	if target.Kind != data.StatsEquip {
		return nil
	}
	out := make([]HeroItem, 0, len(target.RecommendedHeroes))
	for _, hero := range target.RecommendedHeroes {
		out = append(out, HeroItem{
			Name:    hero.Name,
			Picture: firstNonEmpty(hero.Picture, HeroPicture(props.Season, string(hero.HeroID))),
		})
	}
	return out
}

func statDetailTraitHeroes(props StatsDetailProps) []HeroItem {
	if props.Target.Kind != data.StatsTrait {
		return nil
	}
	rows := data.TraitHeroes(props.Season, props.Target.EntityID)
	out := make([]HeroItem, 0, len(rows))
	for _, hero := range rows {
		out = append(out, HeroItem{
			Name:    hero.Name,
			Picture: hero.Picture,
			Price:   int(hero.Price.Float()),
		})
	}
	return out
}

func statComparable(value string) string {
	head := value
	if index := strings.Index(head, statDetailGuestColon); index >= 0 {
		head = head[:index]
	}
	if index := strings.Index(head, statDetailGuestColonEn); index >= 0 {
		head = head[:index]
	}
	return strings.Join(strings.Fields(head), "")
}

func statTierText(tier data.StatTraitTier, count int, main string) string {
	if count != 1 {
		return tier.Text
	}
	if text := statComparable(tier.Text); text != "" && text == main {
		return ""
	}
	return tier.Text
}

func statTierStats(tier data.StatTraitTier, rows []data.TraitTierStatsRow) *data.TraitTierStatsRow {
	if tier.ID == "" {
		return nil
	}
	for index := range rows {
		if string(rows[index].TraitTierID) == tier.ID {
			return &rows[index]
		}
	}
	return nil
}

func statTierRow(tier data.StatTraitTier, count int, main string, rows []data.TraitTierStatsRow) StatTierRow {
	return StatTierRow{
		Text:  statTierText(tier, count, main),
		Stats: statTierStats(tier, rows),
		Tier:  tier,
	}
}

type StatTierRow struct {
	Tier  data.StatTraitTier
	Text  string
	Stats *data.TraitTierStatsRow
}

func statTierRows(props StatsDetailProps, tiers []data.StatTraitTier, main string) []StatTierRow {
	out := make([]StatTierRow, 0, len(tiers))
	for _, tier := range tiers {
		out = append(out, statTierRow(tier, len(tiers), main, props.Target.Tiers))
	}
	return out
}

func StatsDetail(props StatsDetailProps) ui.Element {
	target := props.Target
	parts := statDetailParts(props)
	tiers := data.TraitTiers(data.TraitTierEntries(props.Season, target.EntityID, target.Name))
	rows := statTierRows(props, tiers, statComparable(strings.Join(parts.Lines, "")))
	backLabel := props.BackLabel
	if backLabel == "" {
		backLabel = statDetailBackPrefix + statDetailLabel(target.Kind) + statDetailBackSuffix
	}
	accent := statKindAccent(target.Kind)
	return ui.Column().Style(s.Of(s.Grow(1), s.MinHeight(0), s.MinWidth(0))).Children(func() {
		ui.ScrollView().Style(s.Of(s.Grow(1), s.MinHeight(0))).Children(func() {
			ui.Column().Style(s.Of(
				s.Width(s.Fill),
				s.Gap(16),
				s.Padding(16, 24, 24, 24),
			)).Children(func() {
				DetailHero(DetailHeroProps{
					Kind:      target.Kind,
					Name:      target.Name,
					Chip:      statDetailChip(props),
					Picture:   statDetailPicture(props),
					Heroes:    statDetailTraitHeroes(props),
					OnBack:    props.OnBack,
					BackLabel: backLabel,
				})
				if statDetailShowDesc(target, parts) {
					statDetailDescPanel(parts)
				}
				if statDetailShowStrip(target) {
					statDetailStrip(target)
				}
				switch target.Kind {
				case data.StatsEquip:
					statDetailEquipPanels(props, accent)
				case data.StatsHex:
					statDetailHexPanels(props, accent)
				default:
					statDetailTraitPanel(rows, accent)
				}
				if !statDetailTft() {
					VideoSection(VideoSectionProps{
						Kind:   statDetailMediaKind(target.Kind),
						Name:   target.Name,
						Season: props.Season,
					})
				}
			})
		})
	})
}

func statDetailDescPanel(parts data.TraitParts) ui.Element {
	return Panel(PanelProps{Extra: []s.Attr{s.Gap(12), s.Padding(16)}, Children: func() {
		if len(parts.Lines) == 0 {
			ui.Text(statDetailNoDesc).Style(s.Of(s.FontSize(15), s.LineHeight(1.6), s.TextColor(s.Palette.TextMuted)))
		} else {
			ui.Column().Style(s.Of(s.MaxWidth(672), s.Gap(8))).Children(func() {
				for _, line := range parts.Lines {
					ui.Text(line).Style(s.Of(s.FontSize(15), s.LineHeight(1.6), s.TextColor(s.Palette.Text)))
				}
			})
		}
		if len(parts.Picks) == 0 {
			return
		}
		ui.Row().Style(s.Of(
			s.Width(s.Fill),
			s.Wrap(true),
			s.Align(s.Center),
			s.Gap(8),
			s.PaddingTop(12),
			s.BorderWidth(s.Pad(1, 0, 0, 0)),
			s.BorderColor(s.Palette.Border),
		)).Children(func() {
			ui.Text(statDetailGuestLabel).Style(s.Of(
				s.FontSize(12),
				s.FontWeight(s.Medium),
				s.TextColor(s.Palette.TextMuted),
			))
			for _, pick := range parts.Picks {
				ui.Box().Style(s.Of(s.Padding(2, 10), s.Radius(999), s.Background(s.Palette.SurfaceHover))).Children(func() {
					ui.Text(pick).Style(s.Of(
						s.FontSize(12),
						s.FontWeight(s.Medium),
						s.TextColor(s.Palette.Text),
						s.SingleLine(true),
					))
				})
			}
		})
	}})
}

func statDetailStrip(target StatsDetailTarget) ui.Element {
	return StatStrip(StatStripProps{Items: []StatStripItem{
		{Label: "平均排名", Value: FormatNumber(target.AvgPlacement)},
		{
			Label: "前四率",
			Value: FormatPercent(target.Top4Rate),
			Meter: &StatStripMeter{Value: target.Top4Rate, Tone: app.Tokens.Chart[0]},
		},
		{
			Label: "登顶率",
			Value: FormatPercent(target.TopRate),
			Meter: &StatStripMeter{Value: target.TopRate, Tone: app.Tokens.Chart[1]},
		},
		{
			Label: "出场率",
			Value: FormatPlayRate(target.PlayRate),
			Meter: &StatStripMeter{Value: pickRateMeter(target.PlayRate), Tone: app.Tokens.Chart[2]},
		},
		{Label: "场次", Value: FormatCompact(target.SampleCount)},
	}})
}

func statDetailEquipPanels(props StatsDetailProps, accent s.Color) {
	target := props.Target
	recipe := data.EquipRecipe(props.Season, data.EquipEntry(props.Season, target.EntityID, target.Name))
	heroes := statDetailHeroes(props)
	if len(recipe) == 0 && len(heroes) == 0 {
		return
	}
	ui.Row().Style(s.Of(s.Width(s.Fill), s.Wrap(true), s.Align(s.Start), s.Gap(16))).Children(func() {
		if len(recipe) > 0 {
			statDetailRecipePanel(target, recipe, accent)
		}
		if len(heroes) > 0 {
			statDetailHeroesPanel(heroes, 2, statDetailHeroesMin, accent)
		}
	})
}

func statDetailRecipePanel(target StatsDetailTarget, recipe []data.StatRecipePart, accent s.Color) ui.Element {
	return Panel(PanelProps{
		Extra: []s.Attr{s.MinWidth(statDetailRecipeMin), s.Grow(1), s.Gap(12), s.Padding(16)},
		Children: func() {
			SectionHeader(SectionHeaderProps{Title: statDetailRecipeTitle, Accent: accent})
			ui.Column().Style(s.Of(
				s.Align(s.Start),
				s.Gap(4),
				s.Padding(12),
				s.Radius(12),
				s.Background(s.Palette.Background),
			)).Children(func() {
				ui.Row().Style(s.Of(s.Align(s.Center), s.Gap(12))).Children(func() {
					statDetailRecipePart(recipe[0], statDetailPartIcon)
					if len(recipe) > 1 {
						ui.Icon(icon.Must(statDetailPlusIcon)).Style(s.Of(
							s.Width(16),
							s.Height(16),
							s.TextColor(s.Palette.TextMuted),
						))
						statDetailRecipePart(recipe[1], statDetailPartIcon)
					}
				})
				ui.Icon(icon.Must(statDetailArrowIcon)).Style(s.Of(
					s.Width(16),
					s.Height(16),
					s.TextColor(s.Palette.TextMuted),
				))
				statDetailRecipePart(data.StatRecipePart{Name: target.Name, Picture: target.Picture}, statDetailResultIcon)
			})
		},
	})
}

func statDetailRecipePart(part data.StatRecipePart, size float32) {
	ui.Column().Style(s.Of(s.Align(s.Center), s.Gap(4))).Children(func() {
		ItemIcon(IconProps{Name: part.Name, Picture: part.Picture, Size: size})
		ui.Text(part.Name).Style(s.Of(
			s.Width(statDetailPartNameW),
			s.TextAlign(s.Center),
			s.FontSize(12),
			s.TextColor(s.Palette.TextMuted),
			s.SingleLine(true),
		))
	})
}

func statDetailHeroesPanel(heroes []HeroItem, grow float32, minWidth float32, accent s.Color) ui.Element {
	return Panel(PanelProps{
		Extra: []s.Attr{s.MinWidth(minWidth), s.Grow(grow), s.Gap(12), s.Padding(16)},
		Children: func() {
			SectionHeader(SectionHeaderProps{Title: statDetailHeroesTitle, Accent: accent})
			HeroGrid(heroes)
		},
	})
}

func statDetailHexPanels(props StatsDetailProps, accent s.Color) {
	if !statDetailTft() {
		statDetailHexHeroes(props, accent)
	}
	if statDetailTft() && len(props.Target.RoundStats) == 0 {
		return
	}
	statDetailRoundPanel(props.Target.RoundStats, accent)
}

func statDetailHexHeroes(props StatsDetailProps, accent s.Color) {
	hexID := statDetailHexID(props)
	if hexID == "" {
		return
	}
	load := newStatLoad(func(ctx context.Context) ([]data.HexCompRow, error) {
		return data.FetchHexComps(ctx, hexID, data.DefaultSetID)
	})
	ui.DynamicOn(func() *[]data.HexCompRow { return load.loaded() }, func(comps *[]data.HexCompRow) {
		if comps == nil {
			return
		}
		rows := data.HexHeroes(*comps, props.Season, 0)
		if len(rows) == 0 {
			return
		}
		heroes := make([]HeroItem, 0, len(rows))
		for _, hero := range rows {
			heroes = append(heroes, HeroItem{
				Name:    hero.Name,
				Picture: hero.Picture,
				Price:   int(hero.Price.Float()),
			})
		}
		statDetailHeroesPanel(heroes, 0, 0, accent)
	})
}

func statDetailRoundPanel(stats []data.RoundStat, accent s.Color) ui.Element {
	if len(stats) == 0 {
		return ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(8))).Children(func() {
			SectionHeader(SectionHeaderProps{Title: statDetailRoundsTitle, Accent: accent})
			ui.Text(statDetailNoRounds).Style(s.Of(s.FontSize(14), s.TextColor(s.Palette.TextMuted)))
		})
	}
	return Panel(PanelProps{Extra: []s.Attr{s.Gap(12), s.Padding(16)}, Children: func() {
		SectionHeader(SectionHeaderProps{Title: statDetailRoundsTitle, Accent: accent})
		ui.Row().Style(s.Of(s.Width(s.Fill), s.Wrap(true), s.Gap(12))).Children(func() {
			for _, stat := range stats {
				statDetailRoundCell(stat, accent)
			}
		})
	}})
}

func statDetailRoundCell(stat data.RoundStat, accent s.Color) ui.Element {
	label := stat.RoundLabel
	if label == "" {
		label = statDetailRoundDash
	}
	return ui.Column().Style(s.Of(
		s.MinWidth(statDetailRoundMin),
		s.Grow(1),
		s.Gap(6),
		s.Padding(12),
		s.Radius(12),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Background(s.Palette.Background),
	)).Label("阶段 " + label + " 前四率 " + FormatPercent(stat.Top4Rate.Ptr()) + " " + FormatCompact(stat.SampleCount.Ptr()) + " 场").Children(func() {
		ui.Text(label).Style(s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted)))
		ui.Text(FormatPercent(stat.Top4Rate.Ptr())).Style(s.Of(
			s.FontSize(20),
			s.FontWeight(s.Semibold),
			s.TextColor(s.Palette.Text),
		))
		MeterBar(stat.Top4Rate.Ptr(), accent)
		ui.Text(FormatCompact(stat.SampleCount.Ptr()) + " 场").Style(s.Of(
			s.FontSize(12),
			s.TextColor(s.Palette.TextMuted),
		))
	})
}

func statDetailTraitPanel(rows []StatTierRow, accent s.Color) ui.Element {
	if len(rows) == 0 {
		return ui.Column()
	}
	showStats := false
	for _, row := range rows {
		if row.Stats != nil {
			showStats = true
			break
		}
	}
	return Panel(PanelProps{Extra: []s.Attr{s.Gap(12), s.Padding(16)}, Children: func() {
		SectionHeader(SectionHeaderProps{Title: statDetailTiersTitle, Accent: accent})
		ui.Column().Style(s.Of(s.Width(s.Fill))).Children(func() {
			for index, row := range rows {
				statDetailTierRow(row, index < len(rows)-1, showStats)
			}
		})
	}})
}

func statDetailTierRow(row StatTierRow, divided bool, showStats bool) {
	attrs := []s.Attr{
		s.Width(s.Fill),
		s.Align(s.Center),
		s.Gap(12),
		s.Padding(10, 0),
	}
	if divided {
		attrs = append(attrs, s.BorderWidth(s.Pad(0, 0, 1, 0)), s.BorderColor(s.Palette.Border))
	}
	ui.Row().Style(s.Of(attrs...)).Children(func() {
		TraitTierIcon(TraitTierIconProps{Threshold: row.Tier.Threshold, Color: row.Tier.Color, Size: statDetailTierIcon})
		if row.Text != "" {
			ui.Text(row.Text).Style(s.Of(
				s.Grow(1),
				s.MinWidth(0),
				s.FontSize(14),
				s.LineHeight(1.6),
				s.TextColor(s.Palette.TextMuted),
			))
		}
		if !showStats {
			return
		}
		ui.Column().Style(s.Of(s.Width(statDetailTierStatsW), s.NoShrink(true), s.Align(s.End), s.Gap(2))).Children(func() {
			if row.Stats == nil {
				ui.Text(statDetailNoTierStats).Style(s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted)))
				return
			}
			ui.Text(FormatNumber(row.Stats.AvgPlacement.Ptr())).Style(s.Of(
				s.FontSize(14),
				s.FontWeight(s.Semibold),
				s.TextColor(s.Palette.Text),
			))
			ui.Text(FormatCompact(row.Stats.SampleCount.Ptr()) + " 场").Style(s.Of(
				s.FontSize(12),
				s.TextColor(s.Palette.TextMuted),
			))
		})
	})
}
