package components

import (
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
)

const (
	EquipAllTab    = "全部"
	EquipOtherType = "其他"
	EquipBasicType = "基础装备"

	EquipMatrixGap    = 4
	EquipMatrixPad    = 8
	EquipPanelBorder  = 2
	EquipResultHeight = 88
	EquipBlockGap     = 8
	EquipColumnGap    = 16
	EquipMinListWidth = 320
	EquipCellMin      = 32
	EquipCellMax      = 56

	equipArtInset          = 8
	equipCardDelay         = 140 * time.Millisecond
	equipCardCloseDelay    = 80 * time.Millisecond
	equipCardGap           = 10
	equipCardMinWidth      = 132
	equipCardMinCols       = 2
	equipCardMaxCols       = 4
	equipCardIconSize      = 48
	equipCardRadius        = 12
	equipResultPartSize    = 40
	equipResultOutcomeSize = 56
	equipResultNameWidth   = 120
	equipCellRadius        = 10
	equipPanelRadius       = 16
	equipSlotSize          = 2
	equipTabRadius         = 12
	equipTabGap            = 4
	equipViewPadX          = 24
	equipViewPadBottom     = 24

	EquipMatrixLabel     = "合成矩阵"
	EquipResultLabel     = "合成结果"
	EquipCardListLabel   = "装备卡片"
	EquipColumnsLabel    = "装备速查内容"
	EquipListLabel       = "装备列表"
	EquipTabLabel        = "装备分类"
	EquipSearchHint      = "搜索装备"
	EquipSearchLabel     = "搜索装备"
	EquipEmptyCards      = "没有匹配的装备"
	EquipResultOpenLabel = "查看"
)

var equipTypeOrder = []string{
	"成型装备",
	"转职纹章",
	"神器装备",
	"光明武器",
	"辅助装备",
	"特殊装备",
	EquipOtherType,
	EquipBasicType,
}

type EquipTab struct {
	Value string
	Label string
	Count int
}

type EquipMatrix struct {
	Basics []data.OfficialSeasonEntry
	Cells  [][]data.OfficialSeasonEntry
}

type EquipPick struct {
	First  data.OfficialSeasonEntry
	Second data.OfficialSeasonEntry
	Result data.OfficialSeasonEntry
}

type EquipCell struct {
	Row int
	Col int
}

func EquipType(entry data.OfficialSeasonEntry) string {
	raw := strings.TrimSpace(entry.Str("type"))
	if raw == "" || raw == "-1" {
		return EquipOtherType
	}
	return raw
}

func equipTypeRank(kind string) float64 {
	for index, name := range equipTypeOrder {
		if name == kind {
			return float64(index)
		}
	}
	for index, name := range equipTypeOrder {
		if name == EquipOtherType {
			return float64(index) + 0.5
		}
	}
	return 0
}

func equipSeasonKeys(entries map[string]data.OfficialSeasonEntry) []string {
	keys := make([]string, 0, len(entries))
	for key := range entries {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func equipIDNumber(id string) (float64, bool) {
	text := strings.TrimSpace(id)
	if text == "" {
		return 0, false
	}
	value, err := strconv.ParseFloat(text, 64)
	if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
		return 0, false
	}
	return value, true
}

func equipByID(left data.OfficialSeasonEntry, right data.OfficialSeasonEntry) bool {
	leftID, leftOK := equipIDNumber(left.ID())
	rightID, rightOK := equipIDNumber(right.ID())
	if leftOK && rightOK && leftID != rightID {
		return leftID < rightID
	}
	return left.Name() < right.Name()
}

func BasicEquips(season *data.OfficialSeason) []data.OfficialSeasonEntry {
	if season == nil {
		return nil
	}
	out := make([]data.OfficialSeasonEntry, 0, len(season.Equips))
	for _, key := range equipSeasonKeys(season.Equips) {
		entry := season.Equips[key]
		if entry.Str("type") == EquipBasicType {
			out = append(out, entry)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return equipByID(out[i], out[j]) })
	return out
}

func equipSynthesisPair(entry data.OfficialSeasonEntry) (string, string, bool) {
	first := strings.TrimSpace(entry.Str("synthesis1"))
	second := strings.TrimSpace(entry.Str("synthesis2"))
	if first == "" || first == "0" || second == "" || second == "0" {
		return "", "", false
	}
	return first, second, true
}

func equipPairKey(first string, second string) string {
	if first <= second {
		return first + "-" + second
	}
	return second + "-" + first
}

func EquipMatrixOf(season *data.OfficialSeason) EquipMatrix {
	basics := BasicEquips(season)
	out := EquipMatrix{Basics: basics, Cells: [][]data.OfficialSeasonEntry{}}
	if season == nil || len(basics) == 0 {
		return out
	}
	byPair := map[string]data.OfficialSeasonEntry{}
	for _, key := range equipSeasonKeys(season.Equips) {
		entry := season.Equips[key]
		first, second, ok := equipSynthesisPair(entry)
		if !ok {
			continue
		}
		byPair[equipPairKey(first, second)] = entry
	}
	out.Cells = make([][]data.OfficialSeasonEntry, len(basics))
	for row, first := range basics {
		out.Cells[row] = make([]data.OfficialSeasonEntry, len(basics))
		for col, second := range basics {
			if hit, ok := byPair[equipPairKey(first.ID(), second.ID())]; ok {
				out.Cells[row][col] = hit
			}
		}
	}
	return out
}

func EquipEntries(season *data.OfficialSeason) []data.OfficialSeasonEntry {
	if season == nil {
		return nil
	}
	seen := map[string]bool{}
	entries := make([]data.OfficialSeasonEntry, 0, len(season.Equips))
	for _, key := range equipSeasonKeys(season.Equips) {
		entry := season.Equips[key]
		if entry.Name() == "" || seen[entry.ID()] {
			continue
		}
		seen[entry.ID()] = true
		entries = append(entries, entry)
	}
	sort.SliceStable(entries, func(i, j int) bool {
		left := equipTypeRank(EquipType(entries[i]))
		right := equipTypeRank(EquipType(entries[j]))
		if left != right {
			return left < right
		}
		return equipByID(entries[i], entries[j])
	})
	return entries
}

func EquipTabs(season *data.OfficialSeason) []EquipTab {
	entries := EquipEntries(season)
	counts := map[string]int{}
	for _, entry := range entries {
		counts[EquipType(entry)]++
	}
	kinds := make([]string, 0, len(counts))
	for kind := range counts {
		kinds = append(kinds, kind)
	}
	sort.SliceStable(kinds, func(i, j int) bool { return equipTypeRank(kinds[i]) < equipTypeRank(kinds[j]) })
	tabs := make([]EquipTab, 0, len(kinds)+1)
	tabs = append(tabs, EquipTab{Value: EquipAllTab, Label: EquipAllTab, Count: len(entries)})
	for _, kind := range kinds {
		tabs = append(tabs, EquipTab{Value: kind, Label: kind, Count: counts[kind]})
	}
	return tabs
}

func FilterEquips(season *data.OfficialSeason, tab string, query string) []data.OfficialSeasonEntry {
	keyword := strings.ToLower(strings.TrimSpace(query))
	entries := EquipEntries(season)
	scoped := make([]data.OfficialSeasonEntry, 0, len(entries))
	for _, entry := range entries {
		if tab == EquipAllTab || EquipType(entry) == tab {
			scoped = append(scoped, entry)
		}
	}
	if keyword == "" {
		return scoped
	}
	out := make([]data.OfficialSeasonEntry, 0, len(scoped))
	for _, entry := range scoped {
		if strings.Contains(strings.ToLower(entry.Name()), keyword) {
			out = append(out, entry)
		}
	}
	return out
}

func MatrixCellSize(areaWidth float32, areaHeight float32, slots int) float32 {
	count := slots + 1
	if count <= 1 {
		return EquipCellMin
	}
	fixed := float32(EquipPanelBorder + EquipMatrixPad*2 + EquipMatrixGap*slots)
	byHeight := (areaHeight - fixed - EquipBlockGap - EquipResultHeight) / float32(count)
	byWidth := (areaWidth - fixed - EquipColumnGap - EquipMinListWidth) / float32(count)
	raw := math.Floor(float64(min(byHeight, byWidth)))
	if math.IsNaN(raw) || raw <= 0 {
		return EquipCellMin
	}
	size := float32(raw)
	if size < EquipCellMin {
		return EquipCellMin
	}
	if size > EquipCellMax {
		return EquipCellMax
	}
	return size
}

func MatrixWidth(cell float32, slots int) float32 {
	return float32(EquipPanelBorder+EquipMatrixPad*2) + float32(slots+1)*cell + float32(EquipMatrixGap*slots)
}

func CardColumns(width float32) int {
	if width <= 0 {
		return equipCardMinCols
	}
	cols := int(math.Floor(float64((width + equipCardGap) / (equipCardMinWidth + equipCardGap))))
	if cols < equipCardMinCols {
		return equipCardMinCols
	}
	if cols > equipCardMaxCols {
		return equipCardMaxCols
	}
	return cols
}

func CardWidth(width float32, cols int) float32 {
	if width <= 0 || cols <= 0 {
		return equipCardMinWidth
	}
	return float32(math.Floor(float64((width - float32(equipCardGap*(cols-1))) / float32(cols))))
}

func equipPictureOf(entry data.OfficialSeasonEntry) string {
	return firstNonEmpty(entry.Picture(), entry.Icon())
}

func EquipArt(entry data.OfficialSeasonEntry, size float32) ui.Element {
	return ui.Box().Style(s.Of(s.NoShrink(true))).Children(func() {
		GameIcon(IconProps{Name: entry.Name(), Picture: equipPictureOf(entry), Size: size})
	})
}

func equipCellLit(lit bool) (s.Color, s.Color) {
	if lit {
		return app.Tokens.Gold, app.Tokens.Gold.Alpha(0.1)
	}
	return s.Transparent, s.Transparent
}

func equipBasicCell(entry data.OfficialSeasonEntry, size float32, lit func() bool) ui.Element {
	return ui.Box().Style(s.Of(
		s.Width(size),
		s.Height(size),
		s.NoShrink(true),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Radius(equipCellRadius),
		s.BorderWidth(equipSlotSize),
		s.BorderColor(func() s.Color {
			border, _ := equipCellLit(lit())
			return border
		}),
		s.Background(func() s.Color {
			_, fill := equipCellLit(lit())
			return fill
		}),
	)).Label(entry.Name()).Children(func() {
		EquipArt(entry, size-equipArtInset)
	})
}

func equipMatrixCell(first data.OfficialSeasonEntry, second data.OfficialSeasonEntry, result data.OfficialSeasonEntry, size float32, lit func() bool, onSelect func()) ui.Element {
	if result == nil {
		return ui.Box().Style(s.Of(s.Width(size), s.Height(size), s.NoShrink(true)))
	}
	label := first.Name() + "加" + second.Name() + "合成" + result.Name()
	anchor := ui.Box().Style(s.Of(
		s.Width(size),
		s.Height(size),
		s.NoShrink(true),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Radius(equipCellRadius),
		s.BorderWidth(equipSlotSize),
		s.BorderColor(func() s.Color {
			border, _ := equipCellLit(lit())
			return border
		}),
		s.Background(func() s.Color {
			_, fill := equipCellLit(lit())
			return fill
		}),
		s.Hover(s.BorderColor(app.Tokens.Gold.Alpha(0.4)), s.Background(s.Palette.SurfaceHover)),
	)).Label(label).OnClick(onSelect).Children(func() {
		EquipArt(result, size-equipArtInset)
	})
	return HoverCard(HoverCardProps{
		Label:      result.Name(),
		Anchor:     anchor,
		Width:      HoverCardWidthAuto,
		Delay:      equipCardDelay,
		CloseDelay: equipCardCloseDelay,
		Content: func() {
			ui.Row().Style(s.Of(s.Align(s.Center), s.Gap(8))).Children(func() {
				EquipArt(result, 36)
				ui.Text(result.Name()).Style(s.Of(
					s.FontSize(13),
					s.FontWeight(s.Medium),
					s.TextColor(s.Palette.Text),
					s.SingleLine(true),
				))
			})
		},
	})
}

type EquipMatrixProps struct {
	Matrix   EquipMatrix
	Cell     float32
	Picked   *ui.Signal[*EquipCell]
	OnSelect func(row, col int)
}

func EquipMatrixPanel(props EquipMatrixProps) ui.Element {
	basics := props.Matrix.Basics
	cell := props.Cell
	picked := props.Picked
	isPicked := func(row int, col int) func() bool {
		return func() bool {
			current := picked.Get()
			if current == nil {
				return false
			}
			return current.Row == row && current.Col == col
		}
	}
	return ui.Column().Style(s.Of(
		s.NoShrink(true),
		s.Align(s.Center),
		s.Padding(EquipMatrixPad),
		s.Radius(equipPanelRadius),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Background(s.Palette.Surface),
	)).Children(func() {
		ui.Column().Style(s.Of(s.Align(s.Start), s.Gap(EquipMatrixGap))).Label(EquipMatrixLabel).Children(func() {
			ui.Row().Style(s.Of(s.Align(s.Center), s.Gap(EquipMatrixGap))).Children(func() {
				ui.Box().Style(s.Of(s.Width(cell), s.Height(cell), s.NoShrink(true)))
				for col := range basics {
					equipBasicCell(basics[col], cell, isPicked(-1, col))
				}
			})
			for row := range basics {
				ui.Row().Style(s.Of(s.Align(s.Center), s.Gap(EquipMatrixGap))).Children(func() {
					equipBasicCell(basics[row], cell, isPicked(row, -1))
					for col := range basics {
						equipMatrixCell(basics[row], basics[col], props.Matrix.Cells[row][col], cell, isPicked(row, col), func() {
							props.OnSelect(row, col)
						})
					}
				})
			}
		})
	})
}

func equipResultSlot(size float32) ui.Element {
	return ui.Box().Style(s.Of(
		s.Width(size),
		s.Height(size),
		s.NoShrink(true),
		s.Radius(equipCellRadius),
		s.BorderWidth(equipSlotSize),
		s.BorderColor(s.Palette.Border),
		s.BorderStyle(s.Dashed),
	))
}

func equipResultSign(text string) ui.Element {
	return ui.Text(text).Style(s.Of(
		s.FontSize(18),
		s.LineHeight(1),
		s.TextColor(s.Palette.TextMuted),
		s.SingleLine(true),
	))
}

type EquipResultProps struct {
	Pick *EquipPick
}

func EquipResultBar(props EquipResultProps) ui.Element {
	return ui.Column().Style(s.Of(
		s.Width(s.Fill),
		s.NoShrink(true),
		s.Height(EquipResultHeight),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Radius(equipPanelRadius),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Background(s.Palette.Surface),
	)).Label(EquipResultLabel).Children(func() {
		if props.Pick == nil {
			ui.Row().Style(s.Of(s.Align(s.Center), s.Gap(8), s.Opacity(0.6))).Children(func() {
				equipResultSlot(equipResultPartSize)
				equipResultSign("+")
				equipResultSlot(equipResultPartSize)
				equipResultSign("=")
				equipResultSlot(equipResultOutcomeSize)
			})
			return
		}
		result := props.Pick.Result
		ui.Row().Style(s.Of(s.Align(s.Center), s.Gap(8))).Children(func() {
			EquipArt(props.Pick.First, equipResultPartSize)
			equipResultSign("+")
			EquipArt(props.Pick.Second, equipResultPartSize)
			equipResultSign("=")
			ui.Column().Style(s.Of(
				s.Align(s.Center),
				s.Gap(4),
				s.Padding(4, 8),
				s.Radius(equipCellRadius),
				s.Hover(s.Background(s.Palette.SurfaceHover)),
			)).Label(EquipResultOpenLabel + result.Name()).OnClick(func() {
				OpenEntity(EntityRef{
					Kind:    EntityEquip,
					ID:      result.ID(),
					Name:    result.Name(),
					Picture: equipPictureOf(result),
				})
			}).Children(func() {
				EquipArt(result, equipResultOutcomeSize)
				ui.Text(result.Name()).Style(s.Of(
					s.Width(equipResultNameWidth),
					s.FontSize(11),
					s.FontWeight(s.Semibold),
					s.TextAlign(s.Center),
					s.TextColor(s.Palette.Text),
					s.SingleLine(true),
				))
			})
		})
	})
}

func equipCard(entry data.OfficialSeasonEntry, width float32) ui.Element {
	name := entry.Name()
	picture := equipPictureOf(entry)
	return ui.Column().Style(s.Of(
		s.Width(width),
		s.NoShrink(true),
		s.Align(s.Center),
		s.Gap(6),
		s.Padding(8),
		s.Radius(equipCardRadius),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Background(s.Palette.Surface),
		s.Hover(s.BorderColor(app.Tokens.Gold.Alpha(0.5)), s.Background(s.Palette.SurfaceHover)),
	)).Label(name).OnClick(func() {
		OpenEntity(EntityRef{Kind: EntityEquip, ID: entry.ID(), Name: name, Picture: picture})
	}).Children(func() {
		GameIcon(IconProps{Name: name, Picture: picture, Size: equipCardIconSize})
		ui.Text(name).Style(s.Of(
			s.Width(s.Fill),
			s.FontSize(11),
			s.TextAlign(s.Center),
			s.TextColor(s.Palette.TextMuted),
			s.SingleLine(true),
		))
	})
}

type EquipCardGridProps struct {
	Entries []data.OfficialSeasonEntry
	Width   float32
	Columns int
}

func EquipCardGrid(props EquipCardGridProps) ui.Element {
	if len(props.Entries) == 0 {
		return ui.Box().Style(s.Of(s.Width(s.Fill))).Children(func() {
			EmptyHint(EmptyHintProps{Text: EquipEmptyCards})
		})
	}
	width := CardWidth(props.Width, props.Columns)
	return ui.Row().Style(s.Of(
		s.Width(s.Fill),
		s.Wrap(true),
		s.Align(s.Start),
		s.Gap(equipCardGap),
	)).Label(EquipCardListLabel).Children(func() {
		for _, entry := range props.Entries {
			equipCard(entry, width)
		}
	})
}

type EquipFiltersProps struct {
	Tabs  []EquipTab
	Tab   *ui.Signal[string]
	Query *ui.Signal[string]
}

func equipTabIndex(tabs []EquipTab, value string) int {
	for index, tab := range tabs {
		if tab.Value == value {
			return index
		}
	}
	return 0
}

func equipTabBar(props EquipFiltersProps) ui.Element {
	at := ui.NewSignal(equipTabIndex(props.Tabs, props.Tab.Peek()))
	parts := ui.TabsBase(at)
	ui.Watch(props.Tab.Get, func(next, _ string) {
		index := equipTabIndex(props.Tabs, next)
		if index != at.Peek() {
			at.Set(index)
		}
	})
	parts.List.Label(EquipTabLabel).Style(s.Of(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.NoShrink(true),
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Gap(equipTabGap),
		s.Padding(4),
		s.Radius(equipTabRadius),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Overflow(s.ScrollX),
	)).Children(func() {
		for _, tab := range props.Tabs {
			parts.Tab().Label(tab.Label).Style(s.Of(
				s.NoShrink(true),
				s.Direction(s.Horizontal),
				s.Align(s.Center),
				s.Gap(6),
				s.Padding(6, 14),
				s.Radius(8),
				s.Checked(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
				s.TextColor(s.Palette.TextMuted),
			)).Children(func() {
				ui.Text(tab.Label).Style(s.Of(s.FontSize(13), s.SingleLine(true)))
				ui.Text(strconv.Itoa(tab.Count)).Style(s.Of(
					s.FontSize(11),
					s.TextColor(s.Palette.TextMuted),
					s.SingleLine(true),
				))
			})
		}
	})
	parts.List.OnChange(func() {
		index := at.Peek()
		if index < 0 || index >= len(props.Tabs) {
			return
		}
		props.Tab.Set(props.Tabs[index].Value)
	})
	return parts.List
}

func EquipFilters(props EquipFiltersProps) ui.Element {
	return ui.Column().Style(s.Of(s.Width(s.Fill), s.NoShrink(true), s.Gap(8))).Children(func() {
		equipTabBar(props)
		ui.Box().Style(s.Of(s.Width(s.Fill), s.NoShrink(true))).Children(func() {
			ui.SearchField(props.Query).Placeholder(EquipSearchHint).Label(EquipSearchLabel)
		})
	})
}

type EquipQuickProps struct {
	Season *data.OfficialSeason
	Tab    *ui.Signal[string]
	Query  *ui.Signal[string]
	Picked *ui.Signal[*EquipCell]
}

func equipQuickPick(matrix EquipMatrix, picked *ui.Signal[*EquipCell]) *EquipPick {
	current := picked.Get()
	if current == nil {
		return nil
	}
	if current.Row < 0 || current.Row >= len(matrix.Basics) || current.Col < 0 || current.Col >= len(matrix.Basics) {
		return nil
	}
	if current.Row >= len(matrix.Cells) || current.Col >= len(matrix.Cells[current.Row]) {
		return nil
	}
	first := matrix.Basics[current.Row]
	second := matrix.Basics[current.Col]
	result := matrix.Cells[current.Row][current.Col]
	if first == nil || second == nil || result == nil {
		return nil
	}
	return &EquipPick{First: first, Second: second, Result: result}
}

func equipPickKey(picked *ui.Signal[*EquipCell]) string {
	current := picked.Get()
	if current == nil {
		return ""
	}
	return strconv.Itoa(current.Row) + ":" + strconv.Itoa(current.Col)
}

func equipRowsKey(season *data.OfficialSeason, tab *ui.Signal[string], query *ui.Signal[string]) string {
	rows := FilterEquips(season, tab.Get(), query.Get())
	builder := strings.Builder{}
	for _, row := range rows {
		builder.WriteString(row.ID())
		builder.WriteByte('\n')
	}
	return builder.String()
}

func EquipQuickView(props EquipQuickProps) ui.Element {
	matrix := EquipMatrixOf(props.Season)
	slots := len(matrix.Basics)
	tabs := EquipTabs(props.Season)
	columns := ui.Row().Style(s.Of(
		s.Width(s.Fill),
		s.Grow(1),
		s.MinHeight(0),
		s.MinWidth(0),
		s.Gap(EquipColumnGap),
		s.Padding(0, equipViewPadX, equipViewPadBottom, equipViewPadX),
	)).Label(EquipColumnsLabel)
	box := columns.Size()
	cell := func() float32 {
		size := box.Get()
		return MatrixCellSize(size.Width-equipViewPadX*2, size.Height-equipViewPadBottom, slots)
	}
	return columns.Children(func() {
		ui.Column().Style(s.Of(
			s.NoShrink(true),
			s.Height(s.Fill),
			s.Justify(s.SpaceBetween),
			s.Gap(EquipBlockGap),
			s.Width(func() float32 { return MatrixWidth(cell(), slots) }),
		)).Children(func() {
			ui.DynamicOn(func() int { return int(math.Round(float64(cell()))) }, func(size int) {
				EquipMatrixPanel(EquipMatrixProps{
					Matrix: matrix,
					Cell:   float32(size),
					Picked: props.Picked,
					OnSelect: func(row int, col int) {
						props.Picked.Set(&EquipCell{Row: row, Col: col})
					},
				})
			})
			ui.DynamicOn(func() string { return equipPickKey(props.Picked) }, func(string) {
				EquipResultBar(EquipResultProps{Pick: equipQuickPick(matrix, props.Picked)})
			})
		})
		ui.Column().Style(s.Of(
			s.Grow(1),
			s.MinWidth(0),
			s.MinHeight(0),
			s.Height(s.Fill),
			s.Gap(12),
		)).Label(EquipListLabel).Children(func() {
			EquipFilters(EquipFiltersProps{Tabs: tabs, Tab: props.Tab, Query: props.Query})
			list := ui.ScrollView().Style(s.Of(s.Grow(1), s.MinHeight(0), s.MinWidth(0)))
			scroll := list.Size()
			list.Children(func() {
				ui.Box().Style(s.Of(s.Width(s.Fill), s.Padding(0, 0, 4, 0))).Children(func() {
					ui.DynamicOn(func() equipGridKey {
						width := scroll.Get().Width
						return equipGridKey{Width: width, Columns: CardColumns(width)}
					}, func(key equipGridKey) {
						ui.DynamicOn(func() string {
							return equipRowsKey(props.Season, props.Tab, props.Query)
						}, func(string) {
							EquipCardGrid(EquipCardGridProps{
								Entries: FilterEquips(props.Season, props.Tab.Get(), props.Query.Get()),
								Width:   key.Width,
								Columns: key.Columns,
							})
						})
					})
				})
			})
		})
	})
}

type equipGridKey struct {
	Width   float32
	Columns int
}
