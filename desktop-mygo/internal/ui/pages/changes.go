package pages

import (
	"context"
	"strconv"
	"strings"
	"sync"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/feedback"
	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/overlay"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/ui/components"
)

const (
	changesTitle        = "版本变动"
	changesEyebrow      = "两个版本的差异"
	changesSearchHint   = "搜索名称或调整内容…"
	changesSearchLabel  = "搜索版本变动"
	changesCategoryAll  = "全部类别"
	changesCategoryTail = "类别"
	changesCategoryName = "筛选类别"
	changesCategoryFind = "搜索类别"
	changesCategoryNone = "没有匹配的类别"
	changesOnlyName     = "筛选增强或削弱"
	changesOnlyFind     = "搜索变化"
	changesOnlyNone     = "没有匹配的变化"
	changesRefresh      = "刷新"
	changesWaiting      = "正在读取两个版本的官方数据…"
	changesFailTitle    = "版本变动加载失败"
	changesEmptyTitle   = "没有匹配的变更"
	changesEmptyHint    = "换一个关键词，或清空筛选条件。"
	changesEmptyAction  = "清除筛选"
	changesNoteTitle    = "解析提示"
	changesClose        = "关闭"
	changesPending      = "待确认"
	changesLabelAdded   = "新增"
	changesLabelRemoved = "移除"
	changesLabelBuff    = "增强"
	changesLabelNerf    = "削弱"
	changesLabelMixed   = "混合变化"
	changesLabelTuned   = "调整"
	changesAddedHint    = "本版本新增"
	changesRemovedHint  = "本版本移除"
	changesNoValues     = "公告未给出具体数值"
	changesAddedDetail  = "本版本新增条目。"
	changesRemovedDet   = "本版本移除条目。"
	changesNoDetail     = "公告未给出具体调整数值。"
	changesOtherMiddle  = " · 另有 "
	changesOtherTail    = " 项"
	changesUpdatedPre   = "更新于 "
	changesArrow        = " → "
	changesCountTail    = " 条"
	changesMetaGap      = " · "
	changesCardLabel    = "查看"
	changesCardTail     = "的变动"
	changesCategoryStat = "全部"
	changesSummaryNew   = "新增"
	changesSummaryGone  = "移除"
	changesSummaryUp    = "增强"
	changesSummaryDown  = "削弱"
	changesCardSize     = 48
	changesDetailSize   = 64
	changesCardMinWidth = 360
	changesRadius       = 999
	changesLogoAsset    = "assets/jcc-logo.png"
)

var changesOnlyLabels = []string{"全部变化", "仅增强", "仅削弱"}

var changesCategoryLabels = func() []string {
	out := make([]string, 0, len(data.ChangeCategories)+1)
	out = append(out, changesCategoryAll)
	for _, item := range data.ChangeCategories {
		out = append(out, item.Label+changesCategoryTail)
	}
	return out
}()

var (
	mechanicArtMu    sync.RWMutex
	mechanicArtBytes = map[string][]byte{}
	mechanicBitmaps  = map[string]*ui.Bitmap{}
)

func SetMechanicArtAssets(assets map[string][]byte) {
	mechanicArtMu.Lock()
	mechanicArtBytes = map[string][]byte{}
	for name, raw := range assets {
		mechanicArtBytes[name] = raw
	}
	mechanicBitmaps = map[string]*ui.Bitmap{}
	mechanicArtMu.Unlock()
}

func mechanicBitmap(path string) *ui.Bitmap {
	mechanicArtMu.RLock()
	cached := mechanicBitmaps[path]
	raw := mechanicArtBytes[path]
	mechanicArtMu.RUnlock()
	if cached != nil {
		return cached
	}
	if len(raw) == 0 {
		return nil
	}
	bitmap, err := ui.DecodeBitmap(raw)
	if err != nil {
		return nil
	}
	mechanicArtMu.Lock()
	mechanicBitmaps[path] = bitmap
	mechanicArtMu.Unlock()
	return bitmap
}

func changeCategoryKey(label string) data.ChangeCategory {
	for _, item := range data.ChangeCategories {
		if item.Label+changesCategoryTail == label {
			return item.Key
		}
	}
	return data.ChangeCategoryAll
}

func changeOnlyKey(label string) data.ChangeOnly {
	switch label {
	case changesOnlyLabels[1]:
		return data.ChangeOnlyBuff
	case changesOnlyLabels[2]:
		return data.ChangeOnlyNerf
	}
	return data.ChangeOnlyAll
}

func changeLabel(item data.VersionChangeItem) string {
	if item.Change == data.ChangeKindAdded {
		return changesLabelAdded
	}
	if item.Change == data.ChangeKindRemoved {
		return changesLabelRemoved
	}
	switch item.Direction {
	case data.ChangeDirectionBuff:
		return changesLabelBuff
	case data.ChangeDirectionNerf:
		return changesLabelNerf
	case data.ChangeDirectionMixed:
		return changesLabelMixed
	}
	return changesLabelTuned
}

func changeTone(item data.VersionChangeItem) s.Color {
	if item.Change == data.ChangeKindAdded {
		return app.Tokens.Sidebar.Primary
	}
	if item.Change == data.ChangeKindRemoved {
		return s.Palette.TextMuted
	}
	switch item.Direction {
	case data.ChangeDirectionBuff:
		return app.Tokens.Up
	case data.ChangeDirectionNerf:
		return app.Tokens.Down
	case data.ChangeDirectionMixed:
		return app.Tokens.Gold
	}
	return s.Palette.TextMuted
}

func changeCardBorder(item data.VersionChangeItem) s.Color {
	if item.Change == data.ChangeKindAdded {
		return app.Tokens.Sidebar.Primary.Alpha(0.3)
	}
	if item.Change == data.ChangeKindRemoved {
		return s.Palette.Border
	}
	switch item.Direction {
	case data.ChangeDirectionBuff:
		return app.Tokens.Up.Alpha(0.3)
	case data.ChangeDirectionNerf:
		return app.Tokens.Down.Alpha(0.3)
	case data.ChangeDirectionMixed:
		return app.Tokens.Gold.Alpha(0.4)
	}
	return s.Palette.Border
}

func changeEntityKind(category data.ChangeCategory) (components.EntityKind, bool) {
	switch category {
	case data.ChangeCategoryHero:
		return components.EntityHero, true
	case data.ChangeCategoryEquip:
		return components.EntityEquip, true
	case data.ChangeCategoryTrait:
		return components.EntityTrait, true
	case data.ChangeCategoryAugment:
		return components.EntityHex, true
	}
	return "", false
}

func changeEntityRef(item data.VersionChangeItem) (components.EntityRef, bool) {
	kind, ok := changeEntityKind(item.Category)
	if !ok {
		return components.EntityRef{}, false
	}
	return components.EntityRef{
		Kind:    kind,
		Name:    item.Name,
		Picture: item.Picture,
		Price:   int(item.Price.Float()),
	}, true
}

func changesSummaryText(item data.VersionChangeItem) string {
	if len(item.Changes) > 0 {
		first := item.Changes[0].Text
		if len(item.Changes) > 1 {
			return first + changesOtherMiddle + strconv.Itoa(len(item.Changes)-1) + changesOtherTail
		}
		return first
	}
	if item.Detail != "" {
		return item.Detail
	}
	if item.Change == data.ChangeKindAdded {
		return changesAddedHint
	}
	if item.Change == data.ChangeKindRemoved {
		return changesRemovedHint
	}
	return changesNoValues
}

func changesDetailText(item data.VersionChangeItem) string {
	if item.Detail != "" {
		return item.Detail
	}
	if item.Change == data.ChangeKindAdded {
		return changesAddedDetail
	}
	if item.Change == data.ChangeKindRemoved {
		return changesRemovedDet
	}
	return changesNoDetail
}

func changeArtImage(bitmap *ui.Bitmap, size float32) ui.Element {
	return ui.Box().Style(s.Of(
		s.Width(size),
		s.Height(size),
		s.NoShrink(true),
		s.Radius(8),
		s.Overflow(s.Clip),
		s.Background(s.Palette.SurfaceHover),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
	)).Children(func() {
		ui.Image(bitmap).Fit(ui.Cover).Style(s.Of(s.Width(s.Fill), s.Height(s.Fill)))
	})
}

func changeArt(item data.VersionChangeItem, size float32) ui.Element {
	switch item.Category {
	case data.ChangeCategoryHero:
		return components.HeroPortrait(components.HeroPortraitProps{
			Name:    item.Name,
			Picture: item.Picture,
			Price:   int(item.Price.Float()),
			Size:    size,
		})
	case data.ChangeCategoryTrait:
		return components.TraitIcon(components.IconProps{Name: item.Name, Picture: item.Picture, Size: size})
	case data.ChangeCategoryMechanic:
		if strings.HasPrefix(item.Picture, "http") {
			return components.GameIcon(components.IconProps{Name: item.Name, Picture: item.Picture, Size: size})
		}
		if bitmap := mechanicBitmap(item.Picture); bitmap != nil {
			return changeArtImage(bitmap, size)
		}
		if bitmap := mechanicBitmap(changesLogoAsset); bitmap != nil {
			return changeArtImage(bitmap, size)
		}
		return components.GameIcon(components.IconProps{Name: item.Name, Size: size})
	}
	return components.GameIcon(components.IconProps{Name: item.Name, Picture: item.Picture, Size: size})
}

func changePill(item data.VersionChangeItem) ui.Element {
	tone := changeTone(item)
	return ui.Text(changeLabel(item)).Style(s.Of(
		s.NoShrink(true),
		s.FontSize(11),
		s.FontWeight(s.Medium),
		s.SingleLine(true),
		s.Padding(2, 8),
		s.Radius(changesRadius),
		s.TextColor(tone),
		s.Background(tone.Alpha(0.1)),
		s.BorderWidth(1),
		s.BorderColor(tone.Alpha(0.3)),
	))
}

func changesPendingPill() ui.Element {
	return ui.Text(changesPending).Style(s.Of(
		s.NoShrink(true),
		s.FontSize(11),
		s.FontWeight(s.Medium),
		s.SingleLine(true),
		s.Padding(2, 8),
		s.Radius(changesRadius),
		s.TextColor(app.Tokens.Gold),
		s.Background(app.Tokens.Gold.Alpha(0.1)),
		s.BorderWidth(1),
		s.BorderColor(app.Tokens.Gold.Alpha(0.5)),
	))
}

func changeCard(item data.VersionChangeItem, season *data.OfficialSeason, onOpen func()) ui.Element {
	entity, linked := changeEntityRef(item)
	return ui.Row().Style(s.Of(
		s.Grow(1),
		s.MinWidth(changesCardMinWidth),
		s.Align(s.Center),
		s.Gap(12),
		s.Padding(14, 14),
		s.Radius(16),
		s.BorderWidth(1),
		s.BorderColor(changeCardBorder(item)),
		s.Background(s.Palette.Surface),
		s.Hover(s.BorderColor(app.Tokens.Gold.Alpha(0.5)), s.Background(s.Palette.SurfaceHover)),
	)).Label(changesCardLabel + item.Name + changesCardTail).OnClick(onOpen).Children(func() {
		if linked {
			components.EntityHover(components.EntityHoverProps{
				Season:  season,
				Entity:  entity,
				Trigger: func() { changeArt(item, changesCardSize) },
			})
		} else {
			changeArt(item, changesCardSize)
		}
		ui.Column().Style(s.Of(s.Grow(1), s.MinWidth(0), s.Gap(4))).Children(func() {
			ui.Row().Style(s.Of(s.Wrap(true), s.Align(s.Center), s.Gap(6))).Children(func() {
				ui.Text(item.Name).Style(s.Of(
					s.FontSize(14),
					s.FontWeight(s.Semibold),
					s.TextColor(s.Palette.Text),
					s.SingleLine(true),
				))
				changePill(item)
				if item.Confidence == "pending" {
					changesPendingPill()
				}
			})
			ui.Text(changesSummaryText(item)).Style(s.Of(
				s.FontSize(12),
				s.TextColor(s.Palette.TextMuted),
				s.SingleLine(true),
			))
		})
		ui.Icon(icon.Must("chevron-right")).Style(s.Of(
			s.Width(14),
			s.Height(14),
			s.NoShrink(true),
			s.TextColor(s.Palette.TextMuted),
		))
	})
}

func changeGroupItems(group data.ChangeGroup) []data.VersionChangeItem {
	items := make([]data.VersionChangeItem, 0, group.Total)
	items = append(items, group.Added...)
	items = append(items, group.Removed...)
	items = append(items, group.Adjusted...)
	return items
}

func changesGroup(group data.ChangeGroup, season *data.OfficialSeason, pick func(data.VersionChangeItem)) ui.Element {
	return ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(8))).Children(func() {
		components.SectionHeader(components.SectionHeaderProps{Title: group.Label})
		ui.Row().Style(s.Of(s.Width(s.Fill), s.Wrap(true), s.Gap(12))).Children(func() {
			for _, entry := range changeGroupItems(group) {
				item := entry
				changeCard(item, season, func() { pick(item) })
			}
		})
	})
}

func changesWarningBox(warnings []string) ui.Element {
	return ui.Column().Style(s.Of(
		s.Width(s.Fill),
		s.Gap(4),
		s.Padding(16),
		s.Radius(16),
		s.BorderWidth(1),
		s.BorderColor(app.Tokens.Gold.Alpha(0.4)),
		s.Background(app.Tokens.Gold.Alpha(0.05)),
	)).Children(func() {
		ui.Text(changesNoteTitle).Style(s.Of(
			s.FontSize(14),
			s.FontWeight(s.Medium),
			s.TextColor(app.Tokens.Gold),
		))
		for _, warning := range warnings {
			ui.Text(warning).Style(s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted)))
		}
	})
}

type changesSummary struct {
	All     int
	Added   int
	Removed int
	Buff    int
	Nerf    int
}

func changesCountOf(items []data.VersionChangeItem) changesSummary {
	out := changesSummary{All: len(items)}
	for _, item := range items {
		switch item.Change {
		case data.ChangeKindAdded:
			out.Added++
		case data.ChangeKindRemoved:
			out.Removed++
		default:
			switch item.Direction {
			case data.ChangeDirectionBuff:
				out.Buff++
			case data.ChangeDirectionNerf:
				out.Nerf++
			}
		}
	}
	return out
}

func changesSummaryItems(summary changesSummary) []components.StatStripItem {
	return []components.StatStripItem{
		{Label: changesCategoryStat, Value: strconv.Itoa(summary.All)},
		{Label: changesSummaryNew, Value: strconv.Itoa(summary.Added)},
		{Label: changesSummaryGone, Value: strconv.Itoa(summary.Removed)},
		{Label: changesSummaryUp, Value: strconv.Itoa(summary.Buff), Tone: components.ToneUp},
		{Label: changesSummaryDown, Value: strconv.Itoa(summary.Nerf), Tone: components.ToneDown},
	}
}

type changesKey struct {
	Result   *data.VersionChangesResult
	Err      error
	Query    string
	Category data.ChangeCategory
	Only     data.ChangeOnly
}

func changesItems(current changesKey) []data.VersionChangeItem {
	if current.Result == nil {
		return nil
	}
	return data.FilterChangeItems(current.Result.Items, data.ChangeFilter{
		Category: current.Category,
		Keyword:  current.Query,
		Only:     current.Only,
	})
}

func changesVersions(result *data.VersionChangesResult) string {
	if result == nil {
		return ""
	}
	return result.From.Version + changesArrow + result.To.Version
}

func changesSubtitle(current changesKey) string {
	if current.Err != nil || current.Result == nil {
		return changesWaiting
	}
	return changesVersions(current.Result) + changesMetaGap + strconv.Itoa(len(changesItems(current))) + changesCountTail
}

func changesMeta(current changesKey) string {
	if current.Err != nil || current.Result == nil {
		return ""
	}
	return changesUpdatedPre + clockShort()
}

func changesBody(current changesKey, season func() *data.OfficialSeason, reload func(), clear func(), pick func(data.VersionChangeItem)) {
	ui.Show(func() bool { return current.Err != nil }, func() {
		ui.Row().Style(s.Of(s.Width(s.Fill), s.Padding(0, 24, 16, 24))).Children(func() {
			pageAlert(changesFailTitle, current.Err, reload)
		})
	}, func() {
		if current.Result == nil {
			components.LoadingRows(0)
			return
		}
		items := changesItems(current)
		groups := data.GroupChangeItems(items)
		ui.ScrollView().Style(s.Of(s.Grow(1), s.MinHeight(0))).Children(func() {
			ui.Column().Style(s.Of(
				s.Width(s.Fill),
				s.Gap(20),
				s.Padding(0, 24, 24, 24),
			)).Children(func() {
				if len(current.Result.Warnings) > 0 {
					changesWarningBox(current.Result.Warnings)
				}
				components.StatStrip(components.StatStripProps{Items: changesSummaryItems(changesCountOf(items))})
				if len(groups) == 0 {
					ui.Column().Style(s.Of(
						s.Width(s.Fill),
						s.Grow(1),
						s.Align(s.Center),
						s.Justify(s.Center),
					)).Children(func() {
						feedback.EmptyState("search", changesEmptyTitle, changesEmptyHint, changesEmptyAction, clear)
					})
					return
				}
				for _, group := range groups {
					changesGroup(group, season(), pick)
				}
			})
		})
	})
}

func changeDetailBody(item data.VersionChangeItem, versions string, close func()) {
	ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(16))).Children(func() {
		ui.Row().Style(s.Of(s.Align(s.Center), s.Gap(16))).Children(func() {
			changeArt(item, changesDetailSize)
			ui.Column().Style(s.Of(s.Grow(1), s.MinWidth(0), s.Gap(6))).Children(func() {
				ui.Row().Style(s.Of(s.Wrap(true), s.Align(s.Center), s.Gap(6))).Children(func() {
					changePill(item)
					if item.Confidence == "pending" {
						changesPendingPill()
					}
				})
				meta := data.CategoryLabels[item.Category]
				if versions != "" {
					meta = meta + changesMetaGap + versions
				}
				ui.Text(meta).Style(s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted)))
			})
		})
		if len(item.Changes) > 0 {
			ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(8))).Children(func() {
				for _, change := range item.Changes {
					ui.Box().Style(s.Of(
						s.Width(s.Fill),
						s.Padding(8, 12),
						s.Radius(12),
						s.BorderWidth(1),
						s.BorderColor(s.Palette.Border),
						s.Background(s.Palette.Background),
					)).Children(func() {
						ui.Text(change.Text).Style(s.Of(s.FontSize(14), s.TextColor(s.Palette.Text)))
					})
				}
			})
		} else {
			ui.Text(changesDetailText(item)).Style(s.Of(
				s.Width(s.Fill),
				s.FontSize(14),
				s.TextColor(s.Palette.TextMuted),
			))
		}
		ui.Row().Style(s.Of(s.Width(s.Fill), s.Justify(s.End))).Children(func() {
			button.Outline(changesClose, close)
		})
	})
}

func changeDetailDialog(item *data.VersionChangeItem, open *ui.Signal[bool], result func() *data.VersionChangesResult, close func()) {
	title := changesTitle
	if item != nil {
		title = item.Name
	}
	versions := changesVersions(result())
	overlay.Modal(title, open, overlay.ModalOptions{Close: changesClose, OnClose: close}, func() {
		if item == nil {
			return
		}
		changeDetailBody(*item, versions, close)
	})
}

func ChangesPage(a *app.App) ui.Element {
	keyword := ui.NewSignal("")
	category := ui.NewSignal(changesCategoryAll)
	only := ui.NewSignal(changesOnlyLabels[0])
	categoryOpen := ui.NewSignal(false)
	onlyOpen := ui.NewSignal(false)
	selected := ui.NewSignal[*data.VersionChangeItem](nil)
	detailOpen := ui.NewSignal(false)
	changes := newResource(func(ctx context.Context) (data.VersionChangesResult, error) {
		return data.LoadVersionChanges(ctx)
	})
	season := newResource(func(ctx context.Context) (*data.OfficialSeason, error) {
		return data.LoadOfficialSeason(ctx, false)
	})
	state := func() changesKey {
		return changesKey{
			Result:   changes.loaded(),
			Err:      changes.failed(),
			Query:    keyword.Get(),
			Category: changeCategoryKey(category.Get()),
			Only:     changeOnlyKey(only.Get()),
		}
	}
	seasonNow := func() *data.OfficialSeason {
		return deref(season.loaded())
	}
	clear := func() {
		keyword.Set("")
		category.Set(changesCategoryAll)
		only.Set(changesOnlyLabels[0])
	}
	pick := func(item data.VersionChangeItem) {
		value := item
		selected.Set(&value)
		detailOpen.Set(true)
	}
	return components.PageEnter(func() {
		ui.DynamicOn(state, func(current changesKey) {
			components.PageHeader(components.Head{
				Title:    changesTitle,
				Eyebrow:  changesEyebrow,
				Subtitle: changesSubtitle(current),
				Meta:     changesMeta(current),
			})
		})
		ui.Row().Style(s.Of(
			s.Width(s.Fill),
			s.NoShrink(true),
			s.Justify(s.End),
			s.Padding(0, 24, 0, 24),
		)).Children(func() {
			button.Ghost(changesRefresh, changes.reload)
		})
		ui.Row().Style(s.Of(
			s.Width(s.Fill),
			s.NoShrink(true),
			s.Wrap(true),
			s.Align(s.Center),
			s.Gap(8),
			s.Padding(12, 24, 0, 24),
		)).Children(func() {
			ui.Box().Style(s.Of(s.Grow(1), s.MinWidth(224))).Children(func() {
				ui.SearchField(keyword).Placeholder(changesSearchHint).Label(changesSearchLabel)
			})
			overlay.SelectMenu(changesCategoryName, changesCategoryLabels, category, categoryOpen, overlay.SelectMenuOptions{
				Placeholder: changesCategoryAll,
				Search:      changesCategoryFind,
				Empty:       changesCategoryNone,
			})
			overlay.SelectMenu(changesOnlyName, changesOnlyLabels, only, onlyOpen, overlay.SelectMenuOptions{
				Placeholder: changesOnlyLabels[0],
				Search:      changesOnlyFind,
				Empty:       changesOnlyNone,
			})
		})
		ui.DynamicOn(state, func(current changesKey) {
			changesBody(current, seasonNow, changes.reload, clear, pick)
		})
		ui.DynamicOn(func() *data.VersionChangeItem { return selected.Get() }, func(item *data.VersionChangeItem) {
			changeDetailDialog(item, detailOpen, func() *data.VersionChangesResult { return changes.loaded() }, func() {
				detailOpen.Set(false)
			})
		})
	})
}
