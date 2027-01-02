package app

import (
	"sync"

	"github.com/egoist/mygo/plugins/preferences"
	"github.com/egoist/mygo/ui"
)

type OverlaySource string

const (
	OverlaySourceRank      OverlaySource = "rank"
	OverlaySourceFavorites OverlaySource = "favorites"
)

type OverlayStyle string

const (
	OverlayStyleStrip OverlayStyle = "strip"
	OverlayStylePanel OverlayStyle = "panel"
)

type OverlayTab string

const (
	OverlayTabQuick      OverlayTab = "quick"
	OverlayTabItems      OverlayTab = "items"
	OverlayTabUnits      OverlayTab = "units"
	OverlayTabComps      OverlayTab = "comps"
	OverlayTabConditions OverlayTab = "conditions"
)

const (
	OverlayStyleKey    = "golden-cc.overlay-style"
	OverlayOriginKey   = "golden-cc.overlay-origin"
	OverlayRankLimit   = 6
	OverlayStripWidth  = 520
	OverlayPanelWidth  = 780
	OverlayBaseHeight  = 244
	OverlayToggleKey   = "CmdOrCtrl+Shift+O"
	OverlayNextKey     = "CmdOrCtrl+Shift+I"
	overlayMarginRight = 24
	overlayMarginTop   = 80
)

type OverlayComp struct {
	CompID      string
	GameVersion string
	Name        string
}

type OverlayOrigin struct {
	X int `json:"x"`
	Y int `json:"y"`
}

type OverlayArea struct {
	X      int
	Y      int
	Width  int
	Height int
}

type OverlayHotkeyState int

const (
	OverlayHotkeyUnknown OverlayHotkeyState = iota
	OverlayHotkeyReady
	OverlayHotkeyBusy
)

type OverlayHotkeys struct {
	Toggle OverlayHotkeyState
	Next   OverlayHotkeyState
}

type OverlayWindow interface {
	Show()
	ShowInactive()
	Hide()
	IsVisible() bool
	SetSize(width, height int)
	Position() (int, int)
	SetPosition(x, y int)
}

type OverlayKV interface {
	Get(key string, value any) bool
	Set(key string, value any) error
}

type preferencesOverlayKV struct{}

func (preferencesOverlayKV) Get(key string, value any) bool { return preferences.Get(key, value) }

func (preferencesOverlayKV) Set(key string, value any) error { return preferences.Set(key, value) }

type OverlayState struct {
	mu       sync.Mutex
	kv       OverlayKV
	window   OverlayWindow
	area     func() OverlayArea
	saved    OverlayOrigin
	hasSaved bool
	appliedW int
	appliedH int
	comps    []OverlayComp
	selected string

	on            *ui.Signal[bool]
	visible       *ui.Signal[bool]
	source        *ui.Signal[OverlaySource]
	style         *ui.Signal[OverlayStyle]
	tab           *ui.Signal[OverlayTab]
	index         *ui.Signal[int]
	count         *ui.Signal[int]
	contentHeight *ui.Signal[int]
	windowOK      *ui.Signal[bool]
	hotkeys       *ui.Signal[OverlayHotkeys]
}

func NewOverlayState(kv OverlayKV) *OverlayState {
	if kv == nil {
		kv = preferencesOverlayKV{}
	}
	o := &OverlayState{kv: kv}
	o.on = ui.NewSignal(false)
	o.visible = ui.NewSignal(false)
	o.source = ui.NewSignal(OverlaySourceRank)
	o.style = ui.NewSignal(OverlayStyleStrip)
	o.tab = ui.NewSignal(OverlayTabQuick)
	o.index = ui.NewSignal(0)
	o.count = ui.NewSignal(0)
	o.contentHeight = ui.NewSignal(0)
	o.windowOK = ui.NewSignal(true)
	o.hotkeys = ui.NewSignal(OverlayHotkeys{})
	o.load(kv)
	return o
}

func (o *OverlayState) load(kv OverlayKV) {
	style := OverlayStyleStrip
	var stored string
	if kv.Get(OverlayStyleKey, &stored) && stored == string(OverlayStylePanel) {
		style = OverlayStylePanel
	}
	var saved OverlayOrigin
	hasSaved := kv.Get(OverlayOriginKey, &saved)
	o.mu.Lock()
	o.kv = kv
	o.window = nil
	o.appliedW, o.appliedH = 0, 0
	o.saved, o.hasSaved = saved, hasSaved
	o.comps = nil
	o.selected = ""
	o.mu.Unlock()
	o.on.Set(false)
	o.visible.Set(false)
	o.source.Set(OverlaySourceRank)
	o.style.Set(style)
	o.tab.Set(OverlayTabQuick)
	o.index.Set(0)
	o.count.Set(0)
	o.contentHeight.Set(0)
	o.windowOK.Set(true)
	o.hotkeys.Set(OverlayHotkeys{})
}

var (
	overlayOnce  sync.Once
	overlayState *OverlayState
)

func Overlay() *OverlayState {
	overlayOnce.Do(func() {
		overlayState = NewOverlayState(preferencesOverlayKV{})
	})
	return overlayState
}

func UseOverlay(kv OverlayKV) *OverlayState {
	if kv == nil {
		kv = preferencesOverlayKV{}
	}
	state := Overlay()
	state.load(kv)
	return state
}

func (o *OverlayState) On() *ui.Signal[bool] { return o.on }

func (o *OverlayState) Visible() *ui.Signal[bool] { return o.visible }

func (o *OverlayState) Source() *ui.Signal[OverlaySource] { return o.source }

func (o *OverlayState) Style() *ui.Signal[OverlayStyle] { return o.style }

func (o *OverlayState) Tab() *ui.Signal[OverlayTab] { return o.tab }

func (o *OverlayState) Index() *ui.Signal[int] { return o.index }

func (o *OverlayState) Count() *ui.Signal[int] { return o.count }

func (o *OverlayState) ContentHeight() *ui.Signal[int] { return o.contentHeight }

func (o *OverlayState) WindowOK() *ui.Signal[bool] { return o.windowOK }

func (o *OverlayState) Hotkeys() *ui.Signal[OverlayHotkeys] { return o.hotkeys }

func (o *OverlayState) SetTab(tab OverlayTab) {
	o.tab.Set(tab)
}

func (o *OverlayState) SetStyle(style OverlayStyle) {
	if style != OverlayStylePanel {
		style = OverlayStyleStrip
	}
	o.style.Set(style)
	o.mu.Lock()
	kv := o.kv
	o.mu.Unlock()
	if kv != nil {
		_ = kv.Set(OverlayStyleKey, string(style))
	}
	o.applyChrome()
}

func (o *OverlayState) SetSource(source OverlaySource) {
	if source != OverlaySourceFavorites {
		source = OverlaySourceRank
	}
	o.source.Set(source)
	o.selectID("")
	o.index.Set(0)
}

func (o *OverlayState) SyncComps(comps []OverlayComp) {
	list := make([]OverlayComp, len(comps))
	copy(list, comps)
	o.mu.Lock()
	o.comps = list
	selected := o.selected
	o.mu.Unlock()
	o.count.Set(len(list))
	if len(list) == 0 {
		return
	}
	next := -1
	if selected != "" {
		for index, item := range list {
			if item.CompID == selected {
				next = index
				break
			}
		}
	}
	if next < 0 {
		next = o.clampIndex(o.index.Peek(), len(list)-1)
	}
	o.index.Set(next)
	o.selectID(list[next].CompID)
}

func (o *OverlayState) SetCount(total int) {
	if total < 0 {
		total = 0
	}
	o.count.Set(total)
	if current := o.index.Peek(); current > total-1 {
		o.SetIndex(max(total-1, 0))
	}
}

func (o *OverlayState) SetIndex(index int) {
	total := o.compTotal()
	if total < 1 {
		o.index.Set(0)
		o.selectID("")
		return
	}
	next := o.clampIndex(index, total-1)
	o.index.Set(next)
	o.selectID(o.compIDAt(next))
}

func (o *OverlayState) SelectedID() string {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.selected
}

func (o *OverlayState) selectID(id string) {
	o.mu.Lock()
	o.selected = id
	o.mu.Unlock()
}

func (o *OverlayState) compTotal() int {
	o.mu.Lock()
	total := len(o.comps)
	o.mu.Unlock()
	if total > 0 {
		return total
	}
	return o.count.Peek()
}

func (o *OverlayState) compIDAt(index int) string {
	o.mu.Lock()
	defer o.mu.Unlock()
	if index < 0 || index >= len(o.comps) {
		return ""
	}
	return o.comps[index].CompID
}

func (o *OverlayState) clampIndex(index int, last int) int {
	if index < 0 {
		return 0
	}
	if index > last {
		return max(last, 0)
	}
	return index
}

func SameOverlayComps(left, right []OverlayComp) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index].CompID != right[index].CompID || left[index].GameVersion != right[index].GameVersion {
			return false
		}
	}
	return true
}

func (o *OverlayState) Current() int {
	total := o.count.Peek()
	if total == 0 {
		return 0
	}
	index := o.index.Peek()
	if index > total-1 {
		return total - 1
	}
	if index < 0 {
		return 0
	}
	return index
}

func (o *OverlayState) NextComp() {
	total := o.compTotal()
	if total < 2 {
		return
	}
	o.SetIndex((o.index.Peek() + 1) % total)
}

func (o *OverlayState) PrevComp() {
	total := o.compTotal()
	if total < 2 {
		return
	}
	o.SetIndex(((o.index.Peek()-1)%total + total) % total)
}

func (o *OverlayState) Width() int {
	if o.style.Peek() == OverlayStylePanel {
		return OverlayPanelWidth
	}
	return OverlayStripWidth
}

func (o *OverlayState) Size() (int, int) {
	height := o.contentHeight.Peek()
	if height <= 0 {
		height = OverlayBaseHeight
	}
	return o.Width(), height
}

func (o *OverlayState) SetArea(area func() OverlayArea) {
	o.mu.Lock()
	o.area = area
	o.mu.Unlock()
}

func (o *OverlayState) Area() OverlayArea {
	o.mu.Lock()
	area := o.area
	o.mu.Unlock()
	if area == nil {
		return OverlayArea{}
	}
	return area()
}

func (o *OverlayState) SetHotkeys(hotkeys OverlayHotkeys) {
	o.hotkeys.Set(hotkeys)
}

func (o *OverlayState) SetWindowOK(ok bool) {
	o.windowOK.Set(ok)
}

func (o *OverlayState) AttachWindow(w OverlayWindow) {
	o.mu.Lock()
	o.window = w
	o.appliedW, o.appliedH = 0, 0
	o.mu.Unlock()
	if w == nil {
		return
	}
	width, height := o.Size()
	w.SetSize(width, height)
	x, y := o.origin(width, height)
	w.SetPosition(x, y)
	o.mu.Lock()
	o.appliedW, o.appliedH = width, height
	o.mu.Unlock()
	o.windowOK.Set(true)
}

func (o *OverlayState) ApplyHeight(height int) {
	if height <= 0 {
		return
	}
	o.contentHeight.Set(height)
	o.fit()
}

func (o *OverlayState) Show() bool {
	o.mu.Lock()
	w := o.window
	o.mu.Unlock()
	if w == nil {
		o.windowOK.Set(false)
		o.visible.Set(false)
		return false
	}
	if o.style.Peek() == OverlayStylePanel {
		w.Show()
	} else {
		w.ShowInactive()
	}
	o.windowOK.Set(true)
	o.visible.Set(true)
	o.applyChrome()
	return true
}

func (o *OverlayState) Hide() {
	o.visible.Set(false)
	o.mu.Lock()
	w := o.window
	o.mu.Unlock()
	if w == nil {
		return
	}
	o.persistOrigin(w)
	w.Hide()
}

func (o *OverlayState) Start() bool {
	if !o.Show() {
		return false
	}
	o.on.Set(true)
	return true
}

func (o *OverlayState) Stop() {
	o.on.Set(false)
	o.visible.Set(false)
	o.mu.Lock()
	w := o.window
	o.mu.Unlock()
	if w == nil {
		return
	}
	o.persistOrigin(w)
	w.Hide()
}

func (o *OverlayState) Toggle() {
	if !o.on.Peek() {
		o.Start()
		return
	}
	if o.visible.Peek() {
		o.Hide()
		return
	}
	o.Show()
}

func (o *OverlayState) applyChrome() {
	o.mu.Lock()
	o.appliedW, o.appliedH = 0, 0
	o.mu.Unlock()
	o.fit()
}

func (o *OverlayState) fit() {
	o.mu.Lock()
	w := o.window
	appliedW, appliedH := o.appliedW, o.appliedH
	o.mu.Unlock()
	if w == nil {
		return
	}
	width, height := o.Size()
	if appliedW == width && appliedH == height {
		return
	}
	x, y := w.Position()
	w.SetSize(width, height)
	o.mu.Lock()
	o.appliedW, o.appliedH = width, height
	o.mu.Unlock()
	next := clampOverlayOrigin(OverlayOrigin{X: x, Y: y}, width, height, o.Area())
	if next.X == x && next.Y == y {
		return
	}
	w.SetPosition(next.X, next.Y)
	o.remember(next)
}

func (o *OverlayState) origin(width, height int) (int, int) {
	area := o.Area()
	o.mu.Lock()
	saved, hasSaved := o.saved, o.hasSaved
	o.mu.Unlock()
	if hasSaved {
		next := clampOverlayOrigin(saved, width, height, area)
		return next.X, next.Y
	}
	if area.Width <= 0 || area.Height <= 0 {
		return 0, overlayMarginTop
	}
	return area.X + area.Width - width - overlayMarginRight, area.Y + overlayMarginTop
}

func (o *OverlayState) persistOrigin(w OverlayWindow) {
	x, y := w.Position()
	width, height := o.Size()
	next := clampOverlayOrigin(OverlayOrigin{X: x, Y: y}, width, height, o.Area())
	if next.X != x || next.Y != y {
		w.SetPosition(next.X, next.Y)
	}
	o.remember(next)
}

func (o *OverlayState) remember(origin OverlayOrigin) {
	o.mu.Lock()
	if o.hasSaved && o.saved == origin {
		o.mu.Unlock()
		return
	}
	o.saved = origin
	o.hasSaved = true
	kv := o.kv
	o.mu.Unlock()
	if kv != nil {
		_ = kv.Set(OverlayOriginKey, origin)
	}
}

func clampOverlayOrigin(origin OverlayOrigin, width, height int, area OverlayArea) OverlayOrigin {
	if area.Width <= 0 || area.Height <= 0 {
		return origin
	}
	maxX := area.X + max(0, area.Width-width)
	maxY := area.Y + max(0, area.Height-height)
	return OverlayOrigin{
		X: min(max(origin.X, area.X), maxX),
		Y: min(max(origin.Y, area.Y), maxY),
	}
}
