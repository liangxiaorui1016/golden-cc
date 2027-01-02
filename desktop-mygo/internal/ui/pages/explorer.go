package pages

import (
	"context"
	"slices"
	"sort"
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/ui/components"
)

const (
	explorerTitle       = "数据检索"
	explorerEyebrow     = "按手牌反查阵容"
	explorerSubtitle    = "选择已有的英雄、装备、羁绊或海克斯，多个条件按「同时满足」匹配可用阵容。"
	explorerCondition   = "检索条件"
	explorerStart       = "开始检索"
	explorerClear       = "清空条件"
	explorerResultsHead = "检索结果"
	explorerEmptyTitle  = "从手牌开始反查"
	explorerEmptyText   = "选择至少一个英雄、装备、羁绊或海克斯，再点「开始检索」。"
	explorerNoMatch     = "没有同时满足这些条件的阵容，去掉一个条件再试一次。"
	explorerOptionsFail = "检索条件加载失败"
	explorerQueryFail   = "检索失败"
	explorerWaiting     = "正在读取检索条件…"
	explorerHeroField   = "选择英雄（可多选）"
	explorerEquipField  = "选择装备（可多选）"
	explorerTraitField  = "选择羁绊（可多选）"
	explorerFieldPrefix = "选择"
	explorerFieldTailX  = "（可多选）"
	explorerFieldTail   = "…"
	explorerRemoveText  = "移除 "
	explorerRemoveMark  = "×"
	explorerHeroName    = "英雄"
	explorerEquipName   = "装备"
	explorerTraitName   = "羁绊"
	explorerPickedHead  = "已选 "
	explorerPickedTail  = " 项 · 多条件为「同时满足」"
	explorerCompUnit    = " 套"
	explorerHitLabel    = "命中阵容"
	explorerBattleLabel = "相关对局"
	explorerAvgLabel    = "平均排名"
	explorerTop4Label   = "前四率"
	explorerTopLabel    = "登顶率"
)

type explorerKind string

const (
	explorerHero  explorerKind = "hero"
	explorerEquip explorerKind = "equip"
	explorerTrait explorerKind = "trait"
	explorerHex   explorerKind = "hex"
)

var explorerKinds = []explorerKind{explorerHero, explorerEquip, explorerTrait, explorerHex}

func explorerKindLabel(kind explorerKind) string {
	switch kind {
	case explorerHero:
		return explorerHeroName
	case explorerEquip:
		return explorerEquipName
	case explorerTrait:
		return explorerTraitName
	}
	return platformHexLabel()
}

func explorerKindField(kind explorerKind) string {
	switch kind {
	case explorerHero:
		return explorerHeroField
	case explorerEquip:
		return explorerEquipField
	case explorerTrait:
		return explorerTraitField
	}
	return explorerFieldPrefix + platformHexLabel() + explorerFieldTailX
}

type explorerOption struct {
	Name    string
	ID      string
	Samples float64
}

type explorerOptions map[explorerKind][]explorerOption

func explorerCompact(rows []explorerOption) []explorerOption {
	byName := map[string]explorerOption{}
	for _, row := range rows {
		if row.Name == "" || row.ID == "" {
			continue
		}
		previous, ok := byName[row.Name]
		if !ok || row.Samples > previous.Samples {
			byName[row.Name] = row
		}
	}
	out := make([]explorerOption, 0, len(byName))
	for _, option := range byName {
		out = append(out, option)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Samples == out[j].Samples {
			return out[i].Name < out[j].Name
		}
		return out[i].Samples > out[j].Samples
	})
	return out
}

func explorerChoiceOptions(season *data.OfficialSeason) explorerOptions {
	choices := data.TftExplorerChoices(season)
	rows := func(items []data.TftExplorerChoice) []explorerOption {
		out := make([]explorerOption, 0, len(items))
		for _, item := range items {
			out = append(out, explorerOption{Name: item.Name, ID: item.Key})
		}
		return out
	}
	return explorerOptions{
		explorerHero:  explorerCompact(rows(choices.Hero)),
		explorerEquip: explorerCompact(rows(choices.Equip)),
		explorerTrait: explorerCompact(rows(choices.Trait)),
		explorerHex:   explorerCompact(rows(choices.Augment)),
	}
}

func fetchExplorerOptions(ctx context.Context) (explorerOptions, error) {
	if platformTft() {
		season, err := data.PlatformSeason(ctx, data.PlatformQuery{})
		if err != nil {
			return nil, err
		}
		return explorerChoiceOptions(season), nil
	}
	query := data.PlatformQuery{}
	heroes, err := data.PlatformHeroStats(ctx, query)
	if err != nil {
		return nil, err
	}
	equips, err := data.PlatformEquipStats(ctx, query)
	if err != nil {
		return nil, err
	}
	traits, err := data.PlatformTraitStats(ctx, query)
	if err != nil {
		return nil, err
	}
	hexes, err := data.PlatformHexStats(ctx, query)
	if err != nil {
		return nil, err
	}
	heroRows := make([]explorerOption, 0, len(heroes))
	for i := range heroes {
		row := heroes[i]
		heroRows = append(heroRows, explorerOption{
			Name:    row.Name,
			ID:      string(row.HeroID),
			Samples: numberOr(row.SampleCount, 0),
		})
	}
	equipRows := make([]explorerOption, 0, len(equips))
	for i := range equips {
		row := equips[i]
		equipRows = append(equipRows, explorerOption{
			Name:    row.Name,
			ID:      string(row.EquipID),
			Samples: numberOr(row.SampleCount, 0),
		})
	}
	traitRows := make([]explorerOption, 0, len(traits))
	for i := range traits {
		row := traits[i]
		id := string(row.TraitTierID)
		if id == "" {
			id = string(row.TraitID)
		}
		traitRows = append(traitRows, explorerOption{
			Name:    row.Name,
			ID:      id,
			Samples: numberOr(row.SampleCount, 0),
		})
	}
	hexRows := make([]explorerOption, 0, len(hexes))
	for i := range hexes {
		row := hexes[i]
		hexRows = append(hexRows, explorerOption{
			Name:    row.Name,
			ID:      string(row.HexID),
			Samples: numberOr(row.SampleCount, 0),
		})
	}
	return explorerOptions{
		explorerHero:  explorerCompact(heroRows),
		explorerEquip: explorerCompact(equipRows),
		explorerTrait: explorerCompact(traitRows),
		explorerHex:   explorerCompact(hexRows),
	}, nil
}

func explorerOptionNames(options *explorerOptions, kind explorerKind) []string {
	if options == nil {
		return nil
	}
	rows := (*options)[kind]
	names := make([]string, 0, len(rows))
	for _, row := range rows {
		names = append(names, row.Name)
	}
	return names
}

func explorerTargets(options explorerOptions, kind explorerKind, names []string) []data.ExplorerTarget {
	rows := options[kind]
	byName := make(map[string]explorerOption, len(rows))
	for _, row := range rows {
		byName[row.Name] = row
	}
	out := make([]data.ExplorerTarget, 0, len(names))
	for _, name := range names {
		row, ok := byName[name]
		if !ok {
			continue
		}
		out = append(out, data.ExplorerTarget{ID: data.FlexID(row.ID), Name: row.Name})
	}
	return out
}

func explorerSelection(options *explorerOptions, picks map[explorerKind]*ui.Signal[[]string]) data.ExplorerSelection {
	if options == nil {
		return data.ExplorerSelection{}
	}
	return data.ExplorerSelection{
		Heroes: explorerTargets(*options, explorerHero, picks[explorerHero].Peek()),
		Equips: explorerTargets(*options, explorerEquip, picks[explorerEquip].Peek()),
		Traits: explorerTargets(*options, explorerTrait, picks[explorerTrait].Peek()),
		Hexes:  explorerTargets(*options, explorerHex, picks[explorerHex].Peek()),
	}
}

func explorerPickedCount(picks map[explorerKind]*ui.Signal[[]string]) int {
	total := 0
	for _, kind := range explorerKinds {
		total += len(picks[kind].Get())
	}
	return total
}

func explorerPickedText(count int) string {
	return explorerPickedHead + strconv.Itoa(count) + explorerPickedTail
}

type explorerQuery struct {
	value   *ui.Signal[*data.ExplorerResult]
	failure *ui.Signal[error]
	pending *ui.Signal[bool]
	asked   *ui.Signal[bool]
	last    data.ExplorerSelection
	hasLast bool
}

func newExplorerQuery() *explorerQuery {
	return &explorerQuery{
		value:   ui.NewSignal[*data.ExplorerResult](nil),
		failure: ui.NewSignal[error](nil),
		pending: ui.NewSignal[bool](false),
		asked:   ui.NewSignal[bool](false),
	}
}

func (q *explorerQuery) run(selection data.ExplorerSelection) {
	host := ui.Current()
	q.last = selection
	q.hasLast = true
	q.asked.Set(true)
	q.pending.Set(true)
	q.failure.Set(nil)
	go func() {
		value, err := data.PlatformExplorer(context.Background(), data.PlatformQuery{}, selection)
		host.Post(func() {
			q.pending.Set(false)
			if err != nil {
				q.value.Set(nil)
				q.failure.Set(err)
				return
			}
			q.failure.Set(nil)
			q.value.Set(&value)
		})
	}()
}

func (q *explorerQuery) retry() {
	if q.hasLast {
		q.run(q.last)
	}
}

func (q *explorerQuery) clear() {
	q.hasLast = false
	q.asked.Set(false)
	q.pending.Set(false)
	q.failure.Set(nil)
	q.value.Set(nil)
}

type explorerOptionsKey struct {
	Options *explorerOptions
	Err     error
}

type explorerResultKey struct {
	Result *data.ExplorerResult
	Err    error
	Busy   bool
	Asked  bool
}

func explorerCombo(options *explorerOptions, kind explorerKind, picks map[explorerKind]*ui.Signal[[]string]) ui.Element {
	return ui.Column().Style(s.Of(s.MinWidth(220), s.Grow(1), s.Gap(6))).Children(func() {
		ui.Text(explorerKindLabel(kind)).Style(s.Of(
			s.FontSize(12),
			s.FontWeight(s.Medium),
			s.TextColor(s.Palette.TextMuted),
		))
		ui.DynamicOnFunc(func() []string { return explorerOptionNames(options, kind) }, func(names []string) {
			if len(names) == 0 {
				ui.Text(explorerWaiting).Style(s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted)))
				return
			}
			explorerComboField(kind, names, picks[kind])
		}, slices.Equal)
	})
}

func explorerComboField(kind explorerKind, names []string, chosen *ui.Signal[[]string]) {
	host := ui.Current()
	draft := ui.NewSignal("")
	ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(8))).Children(func() {
		ui.Show(func() bool { return len(chosen.Get()) > 0 }, func() {
			ui.Row().Style(s.Of(s.Width(s.Fill), s.Wrap(true), s.Align(s.Center), s.Gap(8))).Children(func() {
				ui.For(func() []int {
					rows := make([]int, len(chosen.Get()))
					for i := range rows {
						rows[i] = i
					}
					return rows
				}, func(i int) int { return i }, func(i int) {
					name := func() string {
						all := chosen.Get()
						if i < len(all) {
							return all[i]
						}
						return ""
					}
					ui.Box().Style(s.Of(
						s.Direction(s.Horizontal),
						s.Align(s.Center),
						s.Gap(4),
						s.Padding(4, 8),
						s.Radius(999),
						s.Background(s.Palette.Accent.Alpha(0.12)),
						s.TextColor(s.Palette.Accent),
					)).Children(func() {
						ui.Text(name)
						remove := ui.ButtonBase().Label(explorerRemoveText + name()).Style(s.Of(
							s.Direction(s.Horizontal),
							s.Align(s.Center),
							s.Justify(s.Center),
							s.NoShrink(true),
							s.TextColor(s.Palette.Accent),
						))
						kit.OnClick(kit.Press(remove), sound.Delete, func() {
							chosen.Set(slices.Delete(slices.Clone(chosen.Peek()), i, i+1))
						}).Children(func() { ui.Text(explorerRemoveMark) })
					})
				})
			})
		})
		combo := ui.Combobox(draft, names)
		combo.Label(explorerKindField(kind)).Placeholder(explorerKindField(kind) + explorerFieldTail).Style(s.Width(s.Fill))
		combo.OnChange(func() {
			value := draft.Peek()
			if !slices.Contains(names, value) {
				return
			}
			chosen.Set(append(slices.Clone(chosen.Peek()), value))
			host.Post(func() { draft.Set("") })
		})
	})
}

func explorerStartButton(picks map[explorerKind]*ui.Signal[[]string], busy *ui.Signal[bool], start func()) ui.Element {
	btn := ui.ButtonBase().Label(explorerStart).Style(s.Of(
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.NoShrink(true),
		s.Gap(6),
		s.Padding(6, 14),
		s.Radius(kit.Radius(1)),
		s.TextColor(s.Palette.AccentText),
		s.Background(s.Palette.Accent),
		s.Hover(s.Background(s.Palette.AccentHover)),
		s.Pressed(s.Background(s.Palette.AccentPressed)),
	)).Disabled(func() bool {
		return explorerPickedCount(picks) == 0 || busy.Get()
	})
	return kit.OnClick(kit.Press(btn), sound.Tap, start).Children(func() {
		ui.Icon(func() *ui.SVG {
			if busy.Get() {
				return icon.Must("loader-circle")
			}
			return icon.Must("search")
		}).Style(s.Of(s.Width(16), s.Height(16), s.NoShrink(true)))
		ui.Text(explorerStart).Style(s.SingleLine(true))
	})
}

func explorerConditions(options *explorerOptions, picks map[explorerKind]*ui.Signal[[]string], query *explorerQuery) ui.Element {
	return components.Panel(components.PanelProps{
		Extra: []s.Attr{s.Width(s.Fill), s.NoShrink(true), s.Gap(12), s.Padding(16)},
		Children: func() {
			components.SectionHeader(components.SectionHeaderProps{Title: explorerCondition})
			ui.Row().Style(s.Of(s.Width(s.Fill), s.Wrap(true), s.Gap(12))).Children(func() {
				for _, kind := range explorerKinds {
					explorerCombo(options, kind, picks)
				}
			})
			ui.Row().Style(s.Of(s.Width(s.Fill), s.Wrap(true), s.Align(s.Center), s.Gap(8))).Children(func() {
				start := func() {
					selection := explorerSelection(options, picks)
					if len(selection.Heroes)+len(selection.Equips)+len(selection.Traits)+len(selection.Hexes) == 0 {
						return
					}
					query.run(selection)
				}
				explorerStartButton(picks, query.pending, start)
				button.Outline(explorerClear, func() {
					for _, kind := range explorerKinds {
						picks[kind].Set(nil)
					}
					query.clear()
				})
				ui.DynamicOn(func() int { return explorerPickedCount(picks) }, func(count int) {
					ui.Text(explorerPickedText(count)).Style(s.Of(
						s.FontSize(12),
						s.TextColor(s.Palette.TextMuted),
					))
				})
			})
		},
	})
}

func explorerStatStrip(result *data.ExplorerResult, compCount int) ui.Element {
	var battles, avg, top4, top *float64
	if result.Overview != nil {
		battles = result.Overview.BattleCount.Ptr()
		avg = result.Overview.AvgPlacement.Ptr()
		top4 = result.Overview.Top4Rate.Ptr()
		top = result.Overview.TopRate.Ptr()
	}
	return components.StatStrip(components.StatStripProps{Items: []components.StatStripItem{
		{Label: explorerHitLabel, Value: strconv.Itoa(compCount) + explorerCompUnit},
		{Label: explorerBattleLabel, Value: components.FormatCompact(battles)},
		{Label: explorerAvgLabel, Value: components.FormatNumber(avg)},
		{Label: explorerTop4Label, Value: components.FormatPercent(top4)},
		{Label: explorerTopLabel, Value: components.FormatPercent(top)},
	}})
}

func explorerWaitingPanel() ui.Element {
	return components.Panel(components.PanelProps{
		Extra: []s.Attr{s.Width(s.Fill), s.Gap(8), s.Padding(32, 24), s.Align(s.Center), s.Justify(s.Center)},
		Children: func() {
			ui.Box().Style(s.Of(
				s.Width(44),
				s.Height(44),
				s.NoShrink(true),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.Radius(16),
				s.Background(s.Palette.Background),
			)).Children(func() {
				ui.Icon(icon.Must("search")).Style(s.Of(
					s.Width(20),
					s.Height(20),
					s.TextColor(s.Palette.TextMuted),
				))
			})
			ui.Text(explorerEmptyTitle).Style(s.Of(
				s.FontSize(14),
				s.FontWeight(s.Medium),
				s.TextColor(s.Palette.Text),
			))
			ui.Text(explorerEmptyText).Style(s.Of(
				s.FontSize(12),
				s.TextColor(s.Palette.TextMuted),
				s.TextAlign(s.Center),
			))
		},
	})
}

func explorerResultsView(current explorerResultKey, a *app.App, season *data.OfficialSeason, reload func()) {
	ui.ScrollView().Style(s.Of(s.Grow(1), s.MinHeight(0))).Children(func() {
		ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(16), s.Padding(0, 24, 24, 24))).Children(func() {
			switch {
			case current.Err != nil:
				pageAlert(explorerQueryFail, current.Err, reload)
			case current.Busy:
				components.LoadingCards(0)
			case !current.Asked || current.Result == nil:
				explorerWaitingPanel()
			default:
				explorerResultsBody(current.Result, a, season)
			}
		})
	})
}

func explorerPickScale(comp data.CompSummary) data.CompSummary {
	if platformTft() {
		return comp
	}
	value := comp.PickRate.Ptr()
	if value == nil {
		return comp
	}
	comp.PickRate = data.Num(*value * 8)
	return comp
}

func explorerResultsBody(result *data.ExplorerResult, a *app.App, season *data.OfficialSeason) {
	comps := data.CompVisible(result.Comps)
	ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(12))).Children(func() {
		components.SectionHeader(components.SectionHeaderProps{Title: explorerResultsHead})
		explorerStatStrip(result, len(comps))
		if len(comps) == 0 {
			components.EmptyHint(components.EmptyHintProps{Text: explorerNoMatch})
			return
		}
		ui.Row().Style(s.Of(s.Width(s.Fill), s.Wrap(true), s.Gap(16))).Children(func() {
			for _, comp := range comps {
				item := explorerPickScale(comp)
				components.CompCard(components.CompCardProps{
					Comp:   item,
					Season: season,
					OnOpen: func() { a.OpenComp(string(item.CompID), result.GameVersion, item.Name) },
				})
			}
		})
	})
}

func Explorer(a *app.App) ui.Element {
	options := newResource(fetchExplorerOptions)
	season := newResource(func(ctx context.Context) (*data.OfficialSeason, error) {
		return data.PlatformSeason(ctx, data.PlatformQuery{})
	})
	picks := map[explorerKind]*ui.Signal[[]string]{}
	for _, kind := range explorerKinds {
		picks[kind] = ui.NewSignalFunc[[]string](nil, nil)
	}
	query := newExplorerQuery()
	optionsKey := func() explorerOptionsKey {
		return explorerOptionsKey{Options: options.loaded(), Err: options.failed()}
	}
	resultKey := func() explorerResultKey {
		return explorerResultKey{
			Result: query.value.Get(),
			Err:    query.failure.Get(),
			Busy:   query.pending.Get(),
			Asked:  query.asked.Get(),
		}
	}
	return components.PageEnter(func() {
		ui.Column().Style(s.Of(s.Width(s.Fill), s.NoShrink(true))).Children(func() {
			components.PageHeader(components.Head{
				Title:    explorerTitle,
				Eyebrow:  explorerEyebrow,
				Subtitle: explorerSubtitle,
			})
			ui.DynamicOn(optionsKey, func(current explorerOptionsKey) {
				if current.Err != nil {
					ui.Row().Style(s.Of(s.Width(s.Fill), s.Padding(0, 24, 16, 24))).Children(func() {
						pageAlert(explorerOptionsFail, current.Err, options.reload)
					})
					return
				}
				ui.Row().Style(s.Of(s.Width(s.Fill), s.NoShrink(true), s.Padding(0, 24, 0, 24))).Children(func() {
					explorerConditions(current.Options, picks, query)
				})
			})
		})
		ui.DynamicOn(resultKey, func(current explorerResultKey) {
			explorerResultsView(current, a, deref(season.loaded()), query.retry)
		})
	})
}
