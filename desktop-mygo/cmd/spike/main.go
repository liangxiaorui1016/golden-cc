package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"github.com/ELY-Open-Source/CrychicUI/typography"
	"github.com/egoist/mygo"
	_ "github.com/egoist/mygo/plugins/automation"
	"github.com/egoist/mygo/plugins/preferences"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/netimage"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
)

//go:embed icon.png
var iconPNG []byte

const (
	overlayWidth  = 780
	overlayHeight = 232
	mainWidth     = 960
	mainHeight    = 620
	apiURL        = "https://www.dataj.cc/api/web/comp/rank?setId=19&gameVersion=19.2d"
	imageURL      = "https://game.gtimg.cn/images/lol/act/jkzlk/mode19s20/hero/s19_head_elise.png"
	userAgent     = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"
)

const (
	wsCaption      = 0x00C00000
	wsExTopmost    = 0x00000008
	wsExToolWindow = 0x00000080
	wsExAppWindow  = 0x00040000
	wsExLayered    = 0x00080000
	wsExNoActivate = 0x08000000
	wsThickFrame   = 0x00040000
	wsPopup        = 0x80000000
)

var (
	gwlStyle   = ^uintptr(15)
	gwlExStyle = ^uintptr(19)

	user32                      = syscall.NewLazyDLL("user32.dll")
	procGetForegroundWindow     = user32.NewProc("GetForegroundWindow")
	procGetWindowTextW          = user32.NewProc("GetWindowTextW")
	procGetWindowThreadProcessI = user32.NewProc("GetWindowThreadProcessId")
	procGetWindowLongW          = user32.NewProc("GetWindowLongW")
	procGetWindowRect           = user32.NewProc("GetWindowRect")
	procGetGUIThreadInfo        = user32.NewProc("GetGUIThreadInfo")

	logMu   sync.Mutex
	logPath string
	outDir  string
)

func initLog() {
	cwd, err := os.Getwd()
	if err != nil {
		cwd = "."
	}
	outDir = filepath.Join(cwd, ".mygo")
	logPath = filepath.Join(outDir, "spike-run.log")
	if p := os.Getenv("SPIKE_LOG"); p != "" {
		logPath = p
		outDir = filepath.Dir(p)
	}
	os.MkdirAll(outDir, 0o755)
}

func lg(format string, args ...any) {
	msg := fmt.Sprintf("[%s] %s", time.Now().Format("15:04:05.000"), fmt.Sprintf(format, args...))
	logMu.Lock()
	defer logMu.Unlock()
	fmt.Println(msg)
	if f, err := os.OpenFile(logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644); err == nil {
		f.WriteString(msg + "\n")
		f.Close()
	}
}

func fgWindow() uintptr {
	h, _, _ := procGetForegroundWindow.Call()
	return h
}

func windowTitle(h uintptr) string {
	buf := make([]uint16, 512)
	procGetWindowTextW.Call(h, uintptr(unsafe.Pointer(&buf[0])), 512)
	return syscall.UTF16ToString(buf)
}

func windowPID(h uintptr) uint32 {
	var pid uint32
	procGetWindowThreadProcessI.Call(h, uintptr(unsafe.Pointer(&pid)))
	return pid
}

func windowRect(h uintptr) (int32, int32, int32, int32) {
	var r struct{ L, T, R, B int32 }
	procGetWindowRect.Call(h, uintptr(unsafe.Pointer(&r)))
	return r.L, r.T, r.R, r.B
}

func windowStyle(h uintptr) (uintptr, uintptr) {
	st, _, _ := procGetWindowLongW.Call(h, gwlStyle)
	ex, _, _ := procGetWindowLongW.Call(h, gwlExStyle)
	return st, ex
}

type guiThreadInfo struct {
	cbSize        uint32
	flags         uint32
	hwndActive    uintptr
	hwndFocus     uintptr
	hwndCapture   uintptr
	hwndMenuOwner uintptr
	hwndMoveSize  uintptr
	hwndCaret     uintptr
	rcCaret       [4]int32
}

func guiThreadState(h uintptr) (uintptr, uintptr) {
	tid, _, _ := procGetWindowThreadProcessI.Call(h, 0)
	info := &guiThreadInfo{}
	info.cbSize = uint32(unsafe.Sizeof(*info))
	procGetGUIThreadInfo.Call(tid, uintptr(unsafe.Pointer(info)))
	return uintptr(info.flags), info.hwndMoveSize
}

type spike struct {
	lines []*ui.Signal[string]

	winLine          *ui.Signal[string]
	focusLine        *ui.Signal[string]
	disableFocusLine *ui.Signal[string]
	dragLine         *ui.Signal[string]
	shortcutLine     *ui.Signal[string]
	trayLine         *ui.Signal[string]
	prefLine         *ui.Signal[string]
	clipLine         *ui.Signal[string]
	httpLine         *ui.Signal[string]
	imgLine          *ui.Signal[string]
	counterLine      *ui.Signal[string]

	hits atomic.Int32
	hitO atomic.Int32

	mainWin    *mygo.Window
	overlayWin *mygo.Window
	noFocusWin *mygo.Window
	tray       *mygo.Tray
}

func newSpike() *spike {
	v := &spike{
		winLine:          ui.NewSignal("窗口:待采集"),
		focusLine:        ui.NewSignal("不抢焦点:待验证"),
		disableFocusLine: ui.NewSignal("DisableFocus:待验证"),
		dragLine:         ui.NewSignal("拖动:待验证"),
		shortcutLine:     ui.NewSignal("热键:待注册"),
		trayLine:         ui.NewSignal("托盘:待创建"),
		prefLine:         ui.NewSignal("KV:待读写"),
		clipLine:         ui.NewSignal("剪贴板:待读写"),
		httpLine:         ui.NewSignal("HTTP:待请求"),
		imgLine:          ui.NewSignal("网络图:待加载"),
		counterLine:      ui.NewSignal("下一套计数：0"),
	}
	v.lines = []*ui.Signal[string]{
		v.winLine, v.focusLine, v.disableFocusLine, v.dragLine,
		v.shortcutLine, v.trayLine, v.prefLine, v.clipLine, v.httpLine, v.imgLine,
	}
	return v
}

func (v *spike) mainView() {
	c := ui.Current()
	c.SetTheme(app.DarkTheme())
	ui.Column().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background))).Children(func() {
		ui.Row().DragWindow().Style(s.Of(s.Width(s.Fill), s.Height(38), s.Background(s.Palette.Surface), s.Align(s.Center), s.Padding(0, 14, 0, 14), s.Gap(10))).Children(func() {
			typography.Caption("金铲铲助手 · Phase 1 spike · 此条为 DragWindow 拖动区")
		})
		ui.Column().Style(s.Of(s.Width(s.Fill), s.Grow(1), s.Padding(18), s.Gap(9), s.Background(s.Palette.Background))).Children(func() {
			typography.Title("MyGo beta.19 平台能力 spike")
			for _, sig := range v.lines {
				ui.Text(sig).Style(s.TextColor(s.Palette.Text), s.FontSize(12))
			}
		})
	})
}

func (v *spike) overlayView() {
	c := ui.Current()
	c.SetTheme(app.DarkTheme())
	c.Root().Style(s.Background(s.Transparent))
	ui.Box().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Transparent), s.Padding(18))).Children(func() {
		ui.Column().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Surface), s.Radius(16), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Gap(0))).Children(func() {
			ui.Row().DragWindow().Style(s.Of(s.Width(s.Fill), s.Height(34), s.Background(s.Palette.Inverse), s.Align(s.Center), s.Padding(0, 14, 0, 14), s.Gap(10))).Children(func() {
				ui.Text("悬浮窗 780×232 · Frameless/Transparent/AlwaysOnTop/DisableResize/SkipTaskbar").Style(s.TextColor(s.Palette.InverseText), s.FontSize(11))
			})
			ui.Row().Style(s.Of(s.Width(s.Fill), s.Grow(1), s.Padding(14), s.Gap(14), s.Align(s.Center))).Children(func() {
				netimage.Image(imageURL).Style(s.Width(150), s.Height(150), s.Radius(12))
				ui.Column().Style(s.Of(s.Grow(1), s.Gap(8))).Children(func() {
					ui.Text(v.counterLine).Style(s.TextColor(s.Palette.Accent), s.FontSize(15), s.FontWeight(s.Bold))
					ui.Text(v.focusLine).Style(s.TextColor(s.Palette.Text), s.FontSize(12))
					ui.Text(v.httpLine).Style(s.TextColor(s.Palette.TextMuted), s.FontSize(12))
					ui.Text(v.imgLine).Style(s.TextColor(s.Palette.TextMuted), s.FontSize(12))
				})
			})
		})
	})
}

func (v *spike) noFocusView() {
	c := ui.Current()
	c.SetTheme(app.DarkTheme())
	ui.Column().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Surface), s.Padding(10))).Children(func() {
		ui.Text("DisableFocus 探针").Style(s.TextColor(s.Palette.Text), s.FontSize(12))
	})
}

func main() {
	initLog()
	v := newSpike()
	mygo.App.WhenReady(v.start)
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

func (v *spike) start() {
	lg("就绪:应用已就绪 pid=%d", os.Getpid())
	v.mainWin = mygo.NewWindow(mygo.WindowOptions{
		Title:     "Phase1 主窗口",
		Width:     mainWidth,
		Height:    mainHeight,
		Frameless: true,
		Hidden:    true,
		Position:  &mygo.Point{X: 60, Y: 60},
		Content:   ui.View(v.mainView),
	})
	v.overlayWin = mygo.NewWindow(mygo.WindowOptions{
		Title:         "Phase1 悬浮窗",
		Width:         overlayWidth,
		Height:        overlayHeight,
		Frameless:     true,
		Transparent:   true,
		AlwaysOnTop:   true,
		DisableResize: true,
		SkipTaskbar:   true,
		Hidden:        true,
		Position:      &mygo.Point{X: 200, Y: 330},
		Content:       ui.View(v.overlayView),
	})
	v.noFocusWin = mygo.NewWindow(mygo.WindowOptions{
		Title:         "Phase1 DisableFocus",
		Width:         240,
		Height:        90,
		Frameless:     true,
		DisableResize: true,
		DisableFocus:  true,
		Hidden:        true,
		Position:      &mygo.Point{X: 1400, Y: 120},
		Content:       ui.View(v.noFocusView),
	})
	v.probe("建窗后")
	v.makeTray()
	v.registerShortcuts()
	v.checkPreferences()
	v.checkClipboard()
	go v.fetchHTTP()
	go v.timeline()
}

func (v *spike) probe(stage string) {
	for _, it := range []struct {
		name string
		win  *mygo.Window
	}{
		{"主窗", v.mainWin}, {"悬浮窗", v.overlayWin}, {"DisableFocus探针", v.noFocusWin},
	} {
		if it.win == nil {
			continue
		}
		h := it.win.NativeHandle()
		if h == 0 {
			lg("%s:%s HWND=0", stage, it.name)
			continue
		}
		l, t, r, b := windowRect(h)
		st, ex := windowStyle(h)
		lg("%s:%s HWND=0x%X rect=(%d,%d)-(%d,%d) 尺寸=%dx%d style=0x%X ex=0x%X CAPTION=%v THICKFRAME=%v POPUP=%v TOPMOST=%v LAYERED=%v TOOLWINDOW=%v APPWINDOW=%v NOACTIVATE=%v 可见=%v 失焦=%v",
			stage, it.name, h, l, t, r, b, r-l, b-t, st, ex,
			st&wsCaption != 0, st&wsThickFrame != 0, st&wsPopup != 0, ex&wsExTopmost != 0, ex&wsExLayered != 0,
			ex&wsExToolWindow != 0, ex&wsExAppWindow != 0, ex&wsExNoActivate != 0,
			it.win.IsVisible(), it.win.IsFocused())
	}
}

func (v *spike) makeTray() {
	menu := mygo.NewMenu([]*mygo.MenuItem{
		{Label: "显示主窗口", Click: func(item *mygo.MenuItem, win *mygo.Window) {
			v.mainWin.Show()
			v.mainWin.Focus()
			lg("托盘:菜单「显示主窗口」被调用")
			v.trayLine.Set("托盘:菜单「显示主窗口」已生效")
		}},
		mygo.Separator(),
		{Label: "退出", Click: func(item *mygo.MenuItem, win *mygo.Window) {
			lg("托盘:菜单「退出」被调用")
			mygo.App.Quit()
		}},
	})
	t, err := mygo.NewTray(mygo.TrayOptions{ID: "spike", Icon: iconPNG, ToolTip: "金铲铲助手 spike", Menu: menu})
	if err != nil {
		lg("托盘:创建失败 err=%v", err)
		v.trayLine.Set("托盘:创建失败 " + err.Error())
		return
	}
	v.tray = t
	lg("托盘:创建成功 id=spike 图标字节=%d 菜单项=2", len(iconPNG))
	v.trayLine.Set("托盘:创建成功（图标 + 2 项菜单）")
}

func (v *spike) registerShortcuts() {
	errO := mygo.GlobalShortcut.RegisterWith("CmdOrCtrl+Shift+O", mygo.GlobalShortcutOptions{
		ID: "spike-toggle-overlay", Description: "显示或隐藏悬浮窗",
	}, v.toggleOverlay)
	errI := mygo.GlobalShortcut.RegisterWith("CmdOrCtrl+Shift+I", mygo.GlobalShortcutOptions{
		ID: "spike-next-comp", Description: "下一套计数加一",
	}, v.nextComp)
	oOK := mygo.GlobalShortcut.IsRegistered("CmdOrCtrl+Shift+O")
	iOK := mygo.GlobalShortcut.IsRegistered("CmdOrCtrl+Shift+I")
	lg("热键:注册 O(CmdOrCtrl+Shift+O) err=%v 已注册=%v ; I(CmdOrCtrl+Shift+I) err=%v 已注册=%v", errO, oOK, errI, iOK)
	v.shortcutLine.Set(fmt.Sprintf("热键:注册 O err=%v/%v · I err=%v/%v", errO, oOK, errI, iOK))
}

func (v *spike) toggleOverlay() {
	n := v.hitO.Add(1)
	if v.overlayWin.IsVisible() {
		v.overlayWin.Hide()
		lg("热键:Ctrl+Shift+O 第 %d 次命中 → 悬浮窗隐藏，可见=%v", n, v.overlayWin.IsVisible())
		return
	}
	v.overlayWin.ShowInactive()
	lg("热键:Ctrl+Shift+O 第 %d 次命中 → 悬浮窗显示，可见=%v", n, v.overlayWin.IsVisible())
}

func (v *spike) nextComp() {
	n := v.hits.Add(1)
	lg("热键:Ctrl+Shift+I 第 %d 次命中 → 下一套计数=%d", n, n)
	v.counterLine.Set(fmt.Sprintf("下一套计数：%d（Ctrl+Shift+I 生效）", n))
}

func (v *spike) checkPreferences() {
	var launches int
	hadL := preferences.Get("spike.launches", &launches)
	var prevRun string
	hadR := preferences.Get("spike.lastRun", &prevRun)
	prev := 0
	if hadL {
		prev = launches
	}
	cur := prev + 1
	now := time.Now().Format("2006-01-02 15:04:05.000")
	errL := preferences.Set("spike.launches", cur)
	errR := preferences.Set("spike.lastRun", now)
	dir, derr := mygo.App.Path(mygo.PathUserData)
	file := filepath.Join(dir, "preferences.json")
	raw, rerr := os.ReadFile(file)
	preview := "(读不到)"
	if rerr == nil {
		preview = strings.Join(strings.Fields(string(raw)), " ")
		if len(preview) > 260 {
			preview = preview[:260]
		}
	}
	lg("KV:读上前 launches had=%v 值=%d / lastRun had=%v 值=%q", hadL, prev, hadR, prevRun)
	lg("KV:写入 launches=%d err=%v / lastRun=%q err=%v", cur, errL, now, errR)
	lg("KV:文件=%s PathUserDataErr=%v 读Err=%v 内容=%s", file, derr, rerr, preview)
	v.prefLine.Set(fmt.Sprintf("KV:第 %d 次启动（读回 had=%v 上次启动=%q）", cur, hadL, prevRun))
}

func (v *spike) checkClipboard() {
	text := "金铲铲助手 spike 剪贴板 " + time.Now().Format("15:04:05.000")
	mygo.Clipboard.WriteText(text)
	back := mygo.Clipboard.ReadText()
	lg("剪贴板:写入=%q 读回=%q 一致=%v", text, back, back == text)
	v.clipLine.Set(fmt.Sprintf("剪贴板:WriteText→ReadText 一致=%v", back == text))
}

func (v *spike) fetchHTTP() {
	cl := &http.Client{Timeout: 15 * time.Second}
	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		lg("HTTP:构造请求失败 %v", err)
		return
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "application/json")
	t0 := time.Now()
	resp, err := cl.Do(req)
	if err != nil {
		lg("HTTP:请求失败 %v", err)
		v.httpLine.Set("HTTP:请求失败 " + err.Error())
		return
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	var top struct {
		Code    int    `json:"code"`
		Success bool   `json:"success"`
		Message string `json:"message"`
		Data    []any  `json:"data"`
	}
	_ = json.Unmarshal(body, &top)
	lg("HTTP:GET dataj status=%d 耗时=%s 字节=%d code=%d success=%v 条目=%d",
		resp.StatusCode, time.Since(t0).Round(time.Millisecond), len(body), top.Code, top.Success, len(top.Data))
	v.httpLine.Set(fmt.Sprintf("HTTP:dataj status=%d code=%d 阵容条目=%d", resp.StatusCode, top.Code, len(top.Data)))

	ireq, _ := http.NewRequest("GET", imageURL, nil)
	ireq.Header.Set("User-Agent", userAgent)
	i0 := time.Now()
	iresp, ierr := cl.Do(ireq)
	if ierr != nil {
		lg("网络图:下载失败 %v", ierr)
		v.imgLine.Set("网络图:下载失败")
		return
	}
	defer iresp.Body.Close()
	ib, _ := io.ReadAll(io.LimitReader(iresp.Body, 4<<20))
	lg("网络图:GET gtimg status=%d 耗时=%s 字节=%d 类型=%s 内容=%q",
		iresp.StatusCode, time.Since(i0).Round(time.Millisecond), len(ib), iresp.Header.Get("Content-Type"), urlBase(imageURL))
	v.imgLine.Set(fmt.Sprintf("网络图:gtimg status=%d 字节=%d", iresp.StatusCode, len(ib)))
}

func urlBase(u string) string {
	if i := strings.LastIndex(u, "/"); i >= 0 {
		return u[i+1:]
	}
	return u
}

func (v *spike) timeline() {
	time.Sleep(1200 * time.Millisecond)
	preH := fgWindow()
	preTitle := windowTitle(preH)
	prePID := windowPID(preH)
	v.overlayWin.ShowInactive()
	time.Sleep(700 * time.Millisecond)
	postH := fgWindow()
	same := postH == preH
	verdict := "PASS"
	if !same {
		verdict = "FAIL"
	}
	lg("不抢焦点:ShowInactive %s 显示前 前台=0x%X pid=%d 标题=%q ; 显示后 前台=0x%X pid=%d 标题=%q ; 悬浮窗 IsFocused=%v IsVisible=%v",
		verdict, preH, prePID, preTitle, postH, windowPID(postH), windowTitle(postH), v.overlayWin.IsFocused(), v.overlayWin.IsVisible())
	v.focusLine.Set(fmt.Sprintf("不抢焦点:ShowInactive 前台保持不变=%v（悬浮窗 IsFocused=%v）", same, v.overlayWin.IsFocused()))

	time.Sleep(400 * time.Millisecond)
	v.noFocusWin.Show()
	time.Sleep(350 * time.Millisecond)
	afterShow := fgWindow()
	v.noFocusWin.Focus()
	time.Sleep(450 * time.Millisecond)
	afterFocus := fgWindow()
	lg("DisableFocus:Show() 后 前台=0x%X 与最初一致=%v ; 调 Focus() 后 IsFocused=%v 前台=0x%X",
		afterShow, afterShow == preH, v.noFocusWin.IsFocused(), afterFocus)
	v.disableFocusLine.Set(fmt.Sprintf("DisableFocus:Focus() 后 IsFocused=%v（文档:建窗后不可改）", v.noFocusWin.IsFocused()))
	v.noFocusWin.Hide()

	time.Sleep(250 * time.Millisecond)
	v.mainWin.ShowInactive()
	time.Sleep(700 * time.Millisecond)
	lg("阶段A:t=%s 主窗+悬浮窗均已显示（均 ShowInactive），前台=0x%X", time.Now().Format("15:04:05.000"), fgWindow())
	v.probe("阶段A")

	time.Sleep(4200 * time.Millisecond)
	v.mainWin.Hide()
	lg("阶段B:t=%s 主窗口隐藏，只留悬浮窗（用于透明区与拖动取证）前台=0x%X", time.Now().Format("15:04:05.000"), fgWindow())
	v.overlayWin.Focus()
	time.Sleep(500 * time.Millisecond)
	h := v.overlayWin.NativeHandle()
	l, t, r, b := windowRect(h)
	pt := fmt.Sprintf("%d %d", int(l)+300, int(t)+45)
	os.WriteFile(filepath.Join(outDir, "spike-drag-point.txt"), []byte(pt), 0o644)
	rp := fmt.Sprintf("%d %d", int(r)-6, int(b)-6)
	os.WriteFile(filepath.Join(outDir, "spike-resize-point.txt"), []byte(rp), 0o644)
	lg("阶段B:t=%s 悬浮窗已 Focus IsFocused=%v 前台=0x%X rect=(%d,%d)-(%d,%d) 拖动区屏幕点=%s 右下角尺寸试探点=%s",
		time.Now().Format("15:04:05.000"), v.overlayWin.IsFocused(), fgWindow(), l, t, r, b, pt, rp)

	stopPoll := time.Now().Add(6500 * time.Millisecond)
	entered := false
	enteredAt := "-"
	polls := 0
	for time.Now().Before(stopPoll) {
		flags, moveHwnd := guiThreadState(h)
		if flags&0x0002 != 0 || moveHwnd == h {
			entered = true
			if enteredAt == "-" {
				enteredAt = time.Now().Format("15:04:05.000")
			}
		}
		polls++
		time.Sleep(40 * time.Millisecond)
	}
	l2, t2, r2, b2 := windowRect(h)
	moved := l2 != l || t2 != t
	resized := (r2-l2) != (r-l) || (b2-t2) != (b-t)
	lg("拖动:轮询=%d 进入系统移动循环(GUI_INMOVESIZE)=%v 首次=%s", polls, entered, enteredAt)
	lg("拖动:前 rect=(%d,%d)-(%d,%d) 尺寸=%dx%d 后 rect=(%d,%d)-(%d,%d) 尺寸=%dx%d 位移=(%d,%d) 生效=%v 尺寸变化=%v",
		l, t, r, b, r-l, b-t, l2, t2, r2, b2, r2-l2, b2-t2, l2-l, t2-t, moved, resized)
	v.dragLine.Set(fmt.Sprintf("拖动:DragWindow 位移=(%d,%d) 生效=%v 系统移动循环=%v 尺寸变化=%v", l2-l, t2-t, moved, entered, resized))

	time.Sleep(3000 * time.Millisecond)
	lg("阶段C:t=%s 热键命中统计 Ctrl+Shift+O=%d Ctrl+Shift+I=%d（计数信号=%q）",
		time.Now().Format("15:04:05.000"), v.hitO.Load(), v.hits.Load(), v.counterLine.Get())
	v.probe("阶段C")
	time.Sleep(4500 * time.Millisecond)
	lg("收尾:主动退出 App.Quit()")
	mygo.App.Quit()
}
