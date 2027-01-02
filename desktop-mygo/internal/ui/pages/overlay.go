package pages

import (
	"context"
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/choice"
	"github.com/ELY-Open-Source/CrychicUI/feedback"
	"github.com/ELY-Open-Source/CrychicUI/typography"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/overlay"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/ui/components"
)

const (
	overlayTitle          = "悬浮窗"
	overlayEyebrow        = "工具"
	overlayHeadline       = "对局悬浮窗"
	overlayStart          = "开启悬浮窗"
	overlayStop           = "关闭悬浮窗"
	overlaySwitch         = "悬浮窗开关"
	overlayGroupStyle     = "样式"
	overlayGroupSource    = "阵容来源"
	overlayGroupSwitch    = "切换阵容"
	overlayStyleField     = "悬浮窗样式"
	overlaySourceField    = "悬浮窗阵容来源"
	overlayStripLabel     = "紧凑条"
	overlayPanelLabel     = "完整面板"
	overlayRankLabel      = "强势阵容"
	overlayFavoritesLabel = "我的收藏"
	overlayPrev           = "上一套"
	overlayNext           = "下一套"
	overlayPrevLabel      = "上一套阵容"
	overlayNextLabel      = "下一套阵容"
	overlayHotkeyToggle   = "显示/隐藏"
	overlayHotkeyNext     = "下一套"
	overlayUnavailable    = "悬浮窗不可用"
	overlayHotkeyBusy     = "热键被占用"
	overlayEmptyFavorites = "还没有收藏阵容"
	overlayEmptyRank      = "暂无阵容"
	overlaySpinner        = "加载中"
	overlayCountPrefix    = "第 "
	overlayCountMiddle    = " / 共 "
	overlayCountSuffix    = " 套"
	overlayCardPrefix     = "第 "
	overlayCardMiddle     = " 套 "
	overlayCardHeroLimit  = 10
	overlayCardColumns    = 5
	overlayCardHeroSize   = 48
	overlayCardHeroRow    = 55
	overlayCardHeroHeight = overlayCardHeroRow*2 + 4
	overlayCardHeroGap    = 4
	overlayCardMinWidth   = 300
	overlayLogoSize       = 32
	overlayKeySeparator   = "+"
)

var overlayStyleLabels = []string{overlayStripLabel, overlayPanelLabel}

var overlaySourceLabels = []string{overlayRankLabel, overlayFavoritesLabel}

func overlayToggleCaps() []string {
	return splitCaps(app.OverlayToggleKey)
}

func overlayNextCaps() []string {
	return splitCaps(app.OverlayNextKey)
}

func splitCaps(shortcut string) []string {
	caps := []string{}
	part := ""
	for _, ch := range shortcut {
		if ch == '+' {
			if part != "" {
				caps = append(caps, part)
			}
			part = ""
			continue
		}
		part += string(ch)
	}
	if part != "" {
		caps = append(caps, part)
	}
	out := make([]string, 0, len(caps))
	for _, item := range caps {
		if item == "CmdOrCtrl" {
			out = append(out, "Ctrl")
			continue
		}
		out = append(out, item)
	}
	return out
}

func overlayStyleLabel(style app.OverlayStyle) string {
	if style == app.OverlayStylePanel {
		return overlayPanelLabel
	}
	return overlayStripLabel
}

func overlayStyleValue(label string) app.OverlayStyle {
	if label == overlayPanelLabel {
		return app.OverlayStylePanel
	}
	return app.OverlayStyleStrip
}

func overlaySourceLabel(source app.OverlaySource) string {
	if source == app.OverlaySourceFavorites {
		return overlayFavoritesLabel
	}
	return overlayRankLabel
}

func overlaySourceValue(label string) app.OverlaySource {
	if label == overlayFavoritesLabel {
		return app.OverlaySourceFavorites
	}
	return app.OverlaySourceRank
}

func overlayEmptyText(source string) string {
	if source == string(app.OverlaySourceFavorites) {
		return overlayEmptyFavorites
	}
	return overlayEmptyRank
}

func overlayDetailKey(item app.OverlayComp) string {
	return item.GameVersion + "\x00" + item.CompID
}

func overlayCountText(ov *app.OverlayState) string {
	total := ov.Count().Get()
	position := ov.Index().Get()
	if position > total-1 {
		position = total - 1
	}
	if position < 0 {
		position = 0
	}
	return overlayCountPrefix + strconv.Itoa(position+1) + overlayCountMiddle + strconv.Itoa(total) + overlayCountSuffix
}

func overlayStatusText(ov *app.OverlayState) string {
	if !ov.WindowOK().Get() {
		return overlayUnavailable
	}
	hotkeys := ov.Hotkeys().Get()
	if hotkeys.Toggle == app.OverlayHotkeyBusy || hotkeys.Next == app.OverlayHotkeyBusy {
		return overlayHotkeyBusy
	}
	return ""
}

func overlayCardLabel(item app.OverlayComp, position int) string {
	return overlayCardPrefix + strconv.Itoa(position+1) + overlayCardMiddle + item.Name
}

func overlayLogo() ui.Element {
	if bitmap := mechanicBitmap(changesLogoAsset); bitmap != nil {
		return changeArtImage(bitmap, overlayLogoSize)
	}
	return ui.Box().Style(s.Of(
		s.Width(overlayLogoSize),
		s.Height(overlayLogoSize),
		s.NoShrink(true),
		s.Radius(8),
		s.Background(s.Palette.SurfaceHover),
	))
}

func overlayToggleButton(ov *app.OverlayState) ui.Element {
	return ui.Box().Style(s.Of(s.NoShrink(true))).Children(func() {
		ui.DynamicOn(ov.On().Get, func(on bool) {
			label := overlayStart
			action := func() { ov.Start() }
			if on {
				label = overlayStop
				action = func() { ov.Stop() }
			}
			button.Solid(label, action).Label(overlaySwitch)
		})
	})
}

func overlayMainRow(ov *app.OverlayState) ui.Element {
	return ui.Row().Style(s.Of(
		s.Width(s.Fill),
		s.Align(s.Center),
		s.Justify(s.SpaceBetween),
		s.Gap(16),
		s.Padding(16),
	)).Children(func() {
		ui.Row().Style(s.Of(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Gap(8))).Children(func() {
			overlayLogo()
			ui.Text(overlayHeadline).Style(s.Of(
				s.FontSize(14),
				s.FontWeight(s.Semibold),
				s.TextColor(s.Palette.Text),
				s.SingleLine(true),
			))
		})
		overlayToggleButton(ov)
	})
}

func overlayControlGroup(label string, children func()) ui.Element {
	return ui.Column().Style(s.Of(s.NoShrink(true), s.Align(s.Start), s.Gap(4))).Children(func() {
		ui.Text(label).Style(s.Of(
			s.NoShrink(true),
			s.FontSize(12),
			s.TextColor(s.Palette.TextMuted),
			s.SingleLine(true),
		))
		ui.Row().Style(s.Of(s.Align(s.Center), s.Gap(8))).Children(children)
	})
}

func overlaySwitchButtons(ov *app.OverlayState) ui.Element {
	return ui.Row().Style(s.Of(s.Align(s.Center), s.Gap(8))).Children(func() {
		button.Outline(overlayPrev, ov.PrevComp).
			Label(overlayPrevLabel).
			Disabled(func() bool { return ov.Count().Get() < 2 })
		button.Outline(overlayNext, ov.NextComp).
			Label(overlayNextLabel).
			Disabled(func() bool { return ov.Count().Get() < 2 })
		ui.Show(func() bool { return ov.Count().Get() > 0 }, func() {
			ui.Text(func() string { return overlayCountText(ov) }).Style(s.Of(
				s.NoShrink(true),
				s.FontSize(12),
				s.TextColor(s.Palette.TextMuted),
				s.SingleLine(true),
			))
		})
	})
}

func overlayOptionsRow(ov *app.OverlayState, styleLabel *ui.Signal[string], sourceLabel *ui.Signal[string]) ui.Element {
	return ui.Row().Style(s.Of(
		s.Width(s.Fill),
		s.Wrap(true),
		s.Align(s.End),
		s.Gap(24),
		s.Padding(12, 16),
		s.BorderWidth(s.Pad(1, 0, 0, 0)),
		s.BorderColor(s.Palette.Border),
	)).Children(func() {
		overlayControlGroup(overlayGroupStyle, func() {
			choice.Segments(overlayStyleField, overlayStyleLabels, styleLabel)
		})
		overlayControlGroup(overlayGroupSource, func() {
			choice.Segments(overlaySourceField, overlaySourceLabels, sourceLabel)
		})
		overlayControlGroup(overlayGroupSwitch, func() {
			overlaySwitchButtons(ov)
		})
	})
}

func overlayHotkeyHint(label string, caps []string) ui.Element {
	return ui.Row().Style(s.Of(s.NoShrink(true), s.Align(s.Center), s.Gap(8))).Children(func() {
		ui.Text(label).Style(s.Of(
			s.NoShrink(true),
			s.FontSize(12),
			s.TextColor(s.Palette.TextMuted),
			s.SingleLine(true),
		))
		for index, cap := range caps {
			if index > 0 {
				ui.Text(overlayKeySeparator).Style(s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted)))
			}
			typography.Kbd(cap, false)
		}
	})
}

func overlayHotkeysRow(ov *app.OverlayState) ui.Element {
	return ui.Row().Style(s.Of(
		s.Width(s.Fill),
		s.Wrap(true),
		s.Align(s.Center),
		s.Justify(s.SpaceBetween),
		s.Gap(24),
		s.Padding(12, 16),
		s.BorderWidth(s.Pad(1, 0, 0, 0)),
		s.BorderColor(s.Palette.Border),
	)).Children(func() {
		ui.Row().Style(s.Of(s.Wrap(true), s.Align(s.Center), s.Gap(16))).Children(func() {
			overlayHotkeyHint(overlayHotkeyToggle, overlayToggleCaps())
			overlayHotkeyHint(overlayHotkeyNext, overlayNextCaps())
		})
		ui.DynamicOn(func() string { return overlayStatusText(ov) }, func(status string) {
			if status == "" {
				return
			}
			ui.Text(status).Style(s.Of(
				s.NoShrink(true),
				s.FontSize(12),
				s.TextColor(s.Palette.TextMuted),
				s.SingleLine(true),
			))
		})
	})
}

func overlayControls(ov *app.OverlayState, styleLabel *ui.Signal[string], sourceLabel *ui.Signal[string]) ui.Element {
	return ui.Column().Style(s.Of(s.Width(s.Fill), s.NoShrink(true), s.Padding(0, 24, 16, 24))).Children(func() {
		components.Panel(components.PanelProps{
			Extra: []s.Attr{s.Width(s.Fill)},
			Children: func() {
				overlayMainRow(ov)
				overlayOptionsRow(ov, styleLabel, sourceLabel)
				overlayHotkeysRow(ov)
			},
		})
	})
}

func overlayCardHeroes(units []components.BoardUnit) ui.Element {
	if len(units) > overlayCardHeroLimit {
		units = units[:overlayCardHeroLimit]
	}
	return ui.Column().Style(s.Of(
		s.Width(s.Fill),
		s.Height(overlayCardHeroHeight),
		s.Gap(overlayCardHeroGap),
	)).Children(func() {
		for start := 0; start < len(units); start += overlayCardColumns {
			end := min(start+overlayCardColumns, len(units))
			row := units[start:end]
			ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(overlayCardHeroGap), s.Align(s.Start))).Children(func() {
				for _, unit := range row {
					components.HeroPortrait(components.HeroPortraitProps{
						Name:    unit.Name,
						Picture: unit.Picture,
						Price:   unit.Price,
						Star:    unit.Star,
						Items:   unit.Items,
						Size:    overlayCardHeroSize,
					})
				}
			})
		}
	})
}

func overlayCardStats(stats []overlay.Stat) ui.Element {
	return ui.Row().Style(s.Of(s.Width(s.Fill), s.Align(s.Start), s.Justify(s.SpaceBetween))).Children(func() {
		for _, stat := range stats {
			ui.Column().Style(s.Of(s.NoShrink(true), s.Align(s.Start), s.Gap(2))).Children(func() {
				ui.Text(stat.Label).Style(s.Of(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.SingleLine(true)))
				ui.Text(stat.Value).Style(s.Of(
					s.FontSize(12),
					s.FontWeight(s.Semibold),
					s.TextColor(app.Tokens.Gold),
					s.SingleLine(true),
				))
			})
		}
	})
}

func overlayCard(ov *app.OverlayState, item app.OverlayComp, position int, detail *data.CompDetail, season *data.OfficialSeason) ui.Element {
	var units []components.BoardUnit
	var stats []overlay.Stat
	if detail != nil {
		units = components.BoardUnitsFromComp(*detail, season)
		stats = overlay.Stats(detail)
	}
	box := func() bool { return ov.Index().Get() == position }
	return ui.Column().Style(s.Of(
		s.Grow(1),
		s.MinWidth(overlayCardMinWidth),
		s.Align(s.Start),
		s.Gap(8),
		s.Padding(12),
		s.Radius(16),
		s.BorderWidth(1),
		s.BorderColor(func() s.Color {
			if box() {
				return app.Tokens.Gold
			}
			return s.Palette.Border
		}),
		s.Background(func() s.Color {
			if box() {
				return app.Tokens.Gold.Alpha(0.1)
			}
			return s.Palette.Surface
		}),
	)).Label(overlayCardLabel(item, position)).OnClick(func() {
		ov.SetIndex(position)
	}).Children(func() {
		ui.Text(item.Name).Style(s.Of(
			s.Width(s.Fill),
			s.FontSize(14),
			s.FontWeight(s.Semibold),
			s.TextColor(s.Palette.Text),
			s.SingleLine(true),
		))
		overlayCardHeroes(units)
		if len(stats) > 0 {
			overlayCardStats(stats)
		}
	})
}

type overlayListKey struct {
	Source  string
	Loading bool
	Season  *data.OfficialSeason
	Comps   []app.OverlayComp
}

func sameOverlayList(left, right overlayListKey) bool {
	if left.Source != right.Source || left.Loading != right.Loading || left.Season != right.Season {
		return false
	}
	if len(left.Comps) != len(right.Comps) {
		return false
	}
	for index := range left.Comps {
		if left.Comps[index].CompID != right.Comps[index].CompID {
			return false
		}
		if left.Comps[index].GameVersion != right.Comps[index].GameVersion {
			return false
		}
	}
	return true
}

func overlayGrid(ov *app.OverlayState, key overlayListKey) {
	if len(key.Comps) == 0 {
		if key.Loading {
			ui.Row().Style(s.Of(
				s.Width(s.Fill),
				s.NoShrink(true),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.Padding(40),
			)).Children(func() {
				feedback.Spin(overlaySpinner, feedback.SpinOptions{Size: feedback.SpinLarge})
			})
			return
		}
		ui.Box().Style(s.Of(s.Width(s.Fill), s.NoShrink(true), s.Padding(0, 24, 24, 24))).Children(func() {
			components.EmptyHint(components.EmptyHintProps{Text: overlayEmptyText(key.Source)})
		})
		return
	}
	snapshot := key.Comps
	details := newResource(func(ctx context.Context) (map[string]data.CompDetail, error) {
		out := make(map[string]data.CompDetail, len(snapshot))
		for _, item := range snapshot {
			loaded, err := compDetailFetch(ctx, item.CompID, item.GameVersion)
			if err != nil || loaded.Detail == nil {
				continue
			}
			out[overlayDetailKey(item)] = *loaded.Detail
		}
		return out, nil
	})
	ui.DynamicOn(details.loaded, func(loaded *map[string]data.CompDetail) {
		cards := map[string]data.CompDetail{}
		if loaded != nil {
			cards = *loaded
		}
		ui.Row().Style(s.Of(
			s.Width(s.Fill),
			s.Wrap(true),
			s.Gap(12),
			s.Padding(0, 24, 24, 24),
		)).Children(func() {
			for index, item := range snapshot {
				detail, ok := cards[overlayDetailKey(item)]
				var pointer *data.CompDetail
				if ok {
					pointer = &detail
				}
				overlayCard(ov, item, index, pointer, key.Season)
			}
		})
	})
}

func overlayList(ov *app.OverlayState, comps func() []app.OverlayComp, season *resource[*data.OfficialSeason], loading func() bool) ui.Element {
	return ui.ScrollView().Style(s.Of(s.Grow(1), s.MinHeight(0))).Children(func() {
		ui.DynamicOnFunc(func() overlayListKey {
			return overlayListKey{
				Source:  string(ov.Source().Get()),
				Loading: loading(),
				Season:  deref(season.loaded()),
				Comps:   comps(),
			}
		}, func(key overlayListKey) {
			overlayGrid(ov, key)
		}, sameOverlayList)
	})
}

func Overlay(a *app.App) ui.Element {
	ov := app.Overlay()
	styleLabel := ui.NewSignal(overlayStyleLabel(ov.Style().Peek()))
	sourceLabel := ui.NewSignal(overlaySourceLabel(ov.Source().Peek()))
	ui.Effect(func() {
		want := overlayStyleValue(styleLabel.Get())
		if ov.Style().Peek() != want {
			ov.SetStyle(want)
		}
	})
	ui.Effect(func() {
		want := overlaySourceValue(sourceLabel.Get())
		if ov.Source().Peek() != want {
			ov.SetSource(want)
		}
	})
	rank := newResource(func(ctx context.Context) (data.CompRankResult, error) {
		result, err := data.PlatformCompRank(ctx, data.PlatformQuery{})
		if err != nil {
			return data.CompRankResult{}, err
		}
		legacy := platformRank(result)
		if legacy.GameVersion == "" {
			legacy.GameVersion = result.Version
		}
		return legacy, nil
	})
	season := newResource(func(ctx context.Context) (*data.OfficialSeason, error) {
		return data.PlatformSeason(ctx, data.PlatformQuery{})
	})
	comps := func() []app.OverlayComp {
		var rankList []app.OverlayComp
		if loaded := rank.loaded(); loaded != nil {
			rankList = overlay.RankList(loaded.Comps, loaded.GameVersion)
		}
		var favoriteList []app.OverlayComp
		if list := app.Favorites().Signal().Get(); list != nil {
			favoriteList = overlay.FavoriteList(list.Comps)
		}
		return overlay.Comps(ov.Source().Get(), rankList, favoriteList)
	}
	loading := func() bool {
		return ov.Source().Get() == app.OverlaySourceRank && rank.refreshing()
	}
	ui.Effect(func() {
		ov.SetCount(len(comps()))
	})
	return components.PageEnter(func() {
		components.PageHeader(components.Head{Title: overlayTitle, Eyebrow: overlayEyebrow})
		overlayControls(ov, styleLabel, sourceLabel)
		overlayList(ov, comps, season, loading)
	})
}
