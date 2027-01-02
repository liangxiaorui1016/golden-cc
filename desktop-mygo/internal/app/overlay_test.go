package app

import (
	"encoding/json"
	"sync"
	"testing"
)

type overlayTestKV struct {
	mu   sync.Mutex
	data map[string]string
}

func newOverlayTestKV() *overlayTestKV {
	return &overlayTestKV{data: map[string]string{}}
}

func (k *overlayTestKV) Get(key string, value any) bool {
	k.mu.Lock()
	defer k.mu.Unlock()
	raw, ok := k.data[key]
	if !ok {
		return false
	}
	if err := json.Unmarshal([]byte(raw), value); err != nil {
		return false
	}
	return true
}

func (k *overlayTestKV) Set(key string, value any) error {
	k.mu.Lock()
	defer k.mu.Unlock()
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	k.data[key] = string(raw)
	return nil
}

type fakeOverlayWindow struct {
	visible  bool
	x        int
	y        int
	width    int
	height   int
	shows    int
	inactive int
	hides    int
}

func (w *fakeOverlayWindow) Show() {
	w.visible = true
	w.shows++
}

func (w *fakeOverlayWindow) ShowInactive() {
	w.visible = true
	w.inactive++
}

func (w *fakeOverlayWindow) Hide() {
	w.visible = false
	w.hides++
}

func (w *fakeOverlayWindow) IsVisible() bool { return w.visible }

func (w *fakeOverlayWindow) SetSize(width, height int) {
	w.width = width
	w.height = height
}

func (w *fakeOverlayWindow) Position() (int, int) { return w.x, w.y }

func (w *fakeOverlayWindow) SetPosition(x, y int) {
	w.x = x
	w.y = y
}

func newOverlayState(t *testing.T) (*OverlayState, *overlayTestKV) {
	t.Helper()
	kv := newOverlayTestKV()
	return UseOverlay(kv), kv
}

func overlayTestComps(ids ...string) []OverlayComp {
	out := make([]OverlayComp, 0, len(ids))
	for _, id := range ids {
		out = append(out, OverlayComp{CompID: id, GameVersion: "19.2d", Name: "阵容" + id})
	}
	return out
}

func TestOverlayStateDefaults(t *testing.T) {
	state, _ := newOverlayState(t)
	if state.Style().Peek() != OverlayStyleStrip {
		t.Errorf("style = %q", state.Style().Peek())
	}
	if state.Source().Peek() != OverlaySourceRank {
		t.Errorf("source = %q", state.Source().Peek())
	}
	if state.Tab().Peek() != OverlayTabQuick {
		t.Errorf("tab = %q", state.Tab().Peek())
	}
	if state.On().Peek() || state.Visible().Peek() {
		t.Errorf("overlay should start hidden")
	}
	if state.Index().Peek() != 0 || state.Count().Peek() != 0 {
		t.Errorf("index = %d count = %d", state.Index().Peek(), state.Count().Peek())
	}
	if state.Width() != OverlayStripWidth {
		t.Errorf("width = %d", state.Width())
	}
	width, height := state.Size()
	if width != OverlayStripWidth || height != OverlayBaseHeight {
		t.Errorf("size = %dx%d", width, height)
	}
	if !state.WindowOK().Peek() {
		t.Errorf("window should start usable")
	}
	hotkeys := state.Hotkeys().Peek()
	if hotkeys.Toggle != OverlayHotkeyUnknown || hotkeys.Next != OverlayHotkeyUnknown {
		t.Errorf("hotkeys = %+v", hotkeys)
	}
}

func TestOverlayStylePersistsAndWidens(t *testing.T) {
	state, kv := newOverlayState(t)
	state.SetStyle(OverlayStylePanel)
	if state.Width() != OverlayPanelWidth {
		t.Errorf("panel width = %d", state.Width())
	}
	reloaded := NewOverlayState(kv)
	if reloaded.Style().Peek() != OverlayStylePanel {
		t.Errorf("reloaded style = %q", reloaded.Style().Peek())
	}
	if reloaded.Width() != OverlayPanelWidth {
		t.Errorf("reloaded width = %d", reloaded.Width())
	}
	state.SetStyle(OverlayStyleStrip)
	if state.Style().Peek() != OverlayStyleStrip {
		t.Errorf("style back = %q", state.Style().Peek())
	}
	state.SetStyle(OverlayStyle("未知"))
	if state.Style().Peek() != OverlayStyleStrip {
		t.Errorf("unknown style = %q", state.Style().Peek())
	}
}

func TestOverlaySourceResetsIndex(t *testing.T) {
	state, _ := newOverlayState(t)
	state.SetCount(4)
	state.SetIndex(2)
	state.SetSource(OverlaySourceFavorites)
	if state.Source().Peek() != OverlaySourceFavorites {
		t.Errorf("source = %q", state.Source().Peek())
	}
	if state.Index().Peek() != 0 {
		t.Errorf("index after source change = %d", state.Index().Peek())
	}
	state.SetSource(OverlaySourceRank)
	if state.Source().Peek() != OverlaySourceRank {
		t.Errorf("source back = %q", state.Source().Peek())
	}
	state.SetSource(OverlaySource("未知"))
	if state.Source().Peek() != OverlaySourceRank {
		t.Errorf("unknown source = %q", state.Source().Peek())
	}
}

func TestOverlayNextPrevWraps(t *testing.T) {
	state, _ := newOverlayState(t)
	state.NextComp()
	if state.Index().Peek() != 0 {
		t.Errorf("next with empty list = %d", state.Index().Peek())
	}
	state.SetCount(3)
	state.SetIndex(2)
	state.NextComp()
	if state.Index().Peek() != 0 {
		t.Errorf("next wrap = %d", state.Index().Peek())
	}
	state.PrevComp()
	if state.Index().Peek() != 2 {
		t.Errorf("prev wrap = %d", state.Index().Peek())
	}
	if state.Current() != 2 {
		t.Errorf("current = %d", state.Current())
	}
	state.SetCount(1)
	state.PrevComp()
	if state.Index().Peek() != 0 {
		t.Errorf("single comp should not move: %d", state.Index().Peek())
	}
}

func TestOverlayCountClampsIndex(t *testing.T) {
	state, _ := newOverlayState(t)
	state.SetCount(3)
	state.SetIndex(2)
	state.SetCount(1)
	if state.Index().Peek() != 0 {
		t.Errorf("index after shrink = %d", state.Index().Peek())
	}
	state.SetCount(0)
	if state.Index().Peek() != 0 {
		t.Errorf("index after empty = %d", state.Index().Peek())
	}
	state.SetIndex(-4)
	if state.Index().Peek() != 0 {
		t.Errorf("negative index = %d", state.Index().Peek())
	}
	state.SetCount(2)
	state.SetIndex(9)
	if state.Index().Peek() != 1 {
		t.Errorf("clamped index = %d", state.Index().Peek())
	}
}

func TestOverlayShowRequiresWindow(t *testing.T) {
	state, _ := newOverlayState(t)
	if state.Start() {
		t.Fatalf("start without window should fail")
	}
	if state.WindowOK().Peek() {
		t.Errorf("window should be flagged unusable")
	}
	if state.On().Peek() || state.Visible().Peek() {
		t.Errorf("overlay should stay off")
	}
	window := &fakeOverlayWindow{}
	state.AttachWindow(window)
	if !state.WindowOK().Peek() {
		t.Errorf("attached window should be usable")
	}
	if window.width != OverlayStripWidth || window.height != OverlayBaseHeight {
		t.Errorf("attached size = %dx%d", window.width, window.height)
	}
}

func TestOverlayStartToggleHide(t *testing.T) {
	state, _ := newOverlayState(t)
	window := &fakeOverlayWindow{}
	state.AttachWindow(window)
	if !state.Start() {
		t.Fatalf("start failed")
	}
	if !state.On().Peek() || !state.Visible().Peek() || !window.visible {
		t.Fatalf("start left on=%v visible=%v window=%v", state.On().Peek(), state.Visible().Peek(), window.visible)
	}
	if window.inactive != 1 || window.shows != 0 {
		t.Errorf("strip style should show inactive: shows=%d inactive=%d", window.shows, window.inactive)
	}
	state.Toggle()
	if state.Visible().Peek() || window.visible {
		t.Errorf("toggle should hide the window")
	}
	state.Toggle()
	if !state.Visible().Peek() || !window.visible {
		t.Errorf("toggle should show the window again")
	}
	state.SetStyle(OverlayStylePanel)
	state.Hide()
	state.Show()
	if window.shows != 1 {
		t.Errorf("panel style should show with focus: shows=%d", window.shows)
	}
	state.SyncComps(overlayTestComps("150", "126"))
	state.SetIndex(1)
	state.Stop()
	if state.On().Peek() || state.Visible().Peek() || window.visible {
		t.Errorf("stop left on=%v visible=%v window=%v", state.On().Peek(), state.Visible().Peek(), window.visible)
	}
	if state.Index().Peek() != 1 || state.SelectedID() != "126" {
		t.Errorf("stop should keep the selected comp: index=%d id=%q", state.Index().Peek(), state.SelectedID())
	}
}

func TestOverlayKeepsSelectionAcrossRestart(t *testing.T) {
	state, _ := newOverlayState(t)
	state.SyncComps(overlayTestComps("150", "126", "777"))
	state.SetIndex(1)
	if state.SelectedID() != "126" {
		t.Fatalf("selected = %q, want 126", state.SelectedID())
	}
	state.Stop()
	if state.Index().Peek() != 1 || state.SelectedID() != "126" {
		t.Fatalf("stop reset selection: index=%d id=%q", state.Index().Peek(), state.SelectedID())
	}
	state.SyncComps(nil)
	if state.Count().Peek() != 0 {
		t.Fatalf("count = %d, want 0", state.Count().Peek())
	}
	state.SyncComps(overlayTestComps("150", "126", "777"))
	if state.Index().Peek() != 1 || state.SelectedID() != "126" {
		t.Fatalf("restart lost selection: index=%d id=%q", state.Index().Peek(), state.SelectedID())
	}
}

func TestOverlaySyncFindsCompAfterReorder(t *testing.T) {
	state, _ := newOverlayState(t)
	state.SyncComps(overlayTestComps("150", "126", "777"))
	state.SetIndex(2)
	state.SyncComps(overlayTestComps("777", "150", "126"))
	if state.Index().Peek() != 0 || state.SelectedID() != "777" {
		t.Fatalf("reorder lost selection: index=%d id=%q", state.Index().Peek(), state.SelectedID())
	}
	state.SyncComps(overlayTestComps("150", "777", "126"))
	if state.Index().Peek() != 1 || state.SelectedID() != "777" {
		t.Fatalf("second reorder lost selection: index=%d id=%q", state.Index().Peek(), state.SelectedID())
	}
	state.SyncComps(overlayTestComps("150", "777"))
	if state.Index().Peek() != 1 || state.SelectedID() != "777" {
		t.Fatalf("shorter list lost selection: index=%d id=%q", state.Index().Peek(), state.SelectedID())
	}
}

func TestOverlaySyncFallsBackWhenSelectionGone(t *testing.T) {
	state, _ := newOverlayState(t)
	state.SyncComps(overlayTestComps("150", "126", "777"))
	state.SetIndex(2)
	state.SyncComps(overlayTestComps("150", "126"))
	if state.Index().Peek() != 1 || state.SelectedID() != "126" {
		t.Fatalf("fallback = index %d id %q, want 1 / 126", state.Index().Peek(), state.SelectedID())
	}
	state.SyncComps(overlayTestComps("150"))
	if state.Index().Peek() != 0 || state.SelectedID() != "150" {
		t.Fatalf("fallback = index %d id %q, want 0 / 150", state.Index().Peek(), state.SelectedID())
	}
	state.SyncComps(nil)
	if state.Count().Peek() != 0 || state.Index().Peek() != 0 {
		t.Fatalf("empty list = count %d index %d", state.Count().Peek(), state.Index().Peek())
	}
}

func TestOverlaySourceSwitchClearsSelection(t *testing.T) {
	state, _ := newOverlayState(t)
	state.SyncComps(overlayTestComps("150", "126"))
	state.SetIndex(1)
	state.SetSource(OverlaySourceFavorites)
	if state.Index().Peek() != 0 || state.SelectedID() != "" {
		t.Fatalf("source switch kept selection: index=%d id=%q", state.Index().Peek(), state.SelectedID())
	}
	state.SyncComps(overlayTestComps("126", "150"))
	if state.Index().Peek() != 0 || state.SelectedID() != "126" {
		t.Fatalf("source switch = index %d id %q, want 0 / 126", state.Index().Peek(), state.SelectedID())
	}
	state.SetIndex(1)
	state.SetSource(OverlaySourceRank)
	state.SyncComps(overlayTestComps("150", "126"))
	if state.Index().Peek() != 0 || state.SelectedID() != "150" {
		t.Fatalf("source switch back = index %d id %q, want 0 / 150", state.Index().Peek(), state.SelectedID())
	}
}

func TestOverlayNextPrevTracksCompID(t *testing.T) {
	state, _ := newOverlayState(t)
	state.SyncComps(overlayTestComps("150", "126"))
	state.NextComp()
	if state.Index().Peek() != 1 || state.SelectedID() != "126" {
		t.Fatalf("next = index %d id %q", state.Index().Peek(), state.SelectedID())
	}
	state.NextComp()
	if state.Index().Peek() != 0 || state.SelectedID() != "150" {
		t.Fatalf("next wrap = index %d id %q", state.Index().Peek(), state.SelectedID())
	}
	state.PrevComp()
	if state.Index().Peek() != 1 || state.SelectedID() != "126" {
		t.Fatalf("prev = index %d id %q", state.Index().Peek(), state.SelectedID())
	}
}

func TestOverlayOriginClampsIntoArea(t *testing.T) {
	state, kv := newOverlayState(t)
	state.SetArea(func() OverlayArea {
		return OverlayArea{X: 0, Y: 0, Width: 1920, Height: 1080}
	})
	window := &fakeOverlayWindow{}
	state.AttachWindow(window)
	if window.x != 1920-OverlayStripWidth-24 || window.y != 80 {
		t.Errorf("default origin = %d,%d", window.x, window.y)
	}
	window.x = 5000
	window.y = 5000
	state.Hide()
	if window.x != 1920-OverlayStripWidth || window.y != 1080-OverlayBaseHeight {
		t.Errorf("hide should clamp origin, got %d,%d", window.x, window.y)
	}
	var saved OverlayOrigin
	if !kv.Get(OverlayOriginKey, &saved) {
		t.Fatalf("origin was not stored")
	}
	if saved.X != 1920-OverlayStripWidth || saved.Y != 1080-OverlayBaseHeight {
		t.Errorf("stored origin = %+v", saved)
	}
	kv.Set(OverlayOriginKey, OverlayOrigin{X: 4000, Y: 4000})
	reloaded := NewOverlayState(kv)
	reloaded.SetArea(func() OverlayArea {
		return OverlayArea{X: 0, Y: 0, Width: 1920, Height: 1080}
	})
	second := &fakeOverlayWindow{}
	reloaded.AttachWindow(second)
	if second.x != 1920-OverlayStripWidth || second.y != 1080-OverlayBaseHeight {
		t.Errorf("clamped origin = %d,%d", second.x, second.y)
	}
}

func TestOverlayApplyHeightResizes(t *testing.T) {
	state, _ := newOverlayState(t)
	area := OverlayArea{X: 0, Y: 0, Width: 1920, Height: 1080}
	state.SetArea(func() OverlayArea { return area })
	window := &fakeOverlayWindow{x: 0, y: 0}
	state.AttachWindow(window)
	state.ApplyHeight(420)
	if window.height != 420 {
		t.Errorf("height = %d", window.height)
	}
	if state.ContentHeight().Peek() != 420 {
		t.Errorf("content height = %d", state.ContentHeight().Peek())
	}
	width, height := state.Size()
	if width != OverlayStripWidth || height != 420 {
		t.Errorf("size = %dx%d", width, height)
	}
	state.ApplyHeight(0)
	if state.ContentHeight().Peek() != 420 {
		t.Errorf("zero height should be ignored")
	}
	window.x = 1900
	state.SetStyle(OverlayStylePanel)
	if window.width != OverlayPanelWidth {
		t.Errorf("panel width = %d", window.width)
	}
}

func TestOverlayHotkeysAndWindowOK(t *testing.T) {
	state, _ := newOverlayState(t)
	state.SetHotkeys(OverlayHotkeys{Toggle: OverlayHotkeyReady, Next: OverlayHotkeyBusy})
	if state.Hotkeys().Peek().Next != OverlayHotkeyBusy {
		t.Errorf("hotkeys = %+v", state.Hotkeys().Peek())
	}
	state.SetWindowOK(false)
	if state.WindowOK().Peek() {
		t.Errorf("window ok should be false")
	}
	state.SetTab(OverlayTabComps)
	if state.Tab().Peek() != OverlayTabComps {
		t.Errorf("tab = %q", state.Tab().Peek())
	}
}
