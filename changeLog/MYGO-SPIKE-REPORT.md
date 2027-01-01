# MyGo Phase 1 平台能力 spike 报告

日期：2027-01-01（系统时间）
范围：`E:\workspace\golden-cc\desktop-mygo\cmd\spike\main.go`（独立 demo，未改动主 app 与 `desktop/`、`src/`）
环境：Windows 11，主屏物理 2560×1600 @150%（逻辑 1707×1067）；Go 1.27.4 windows/amd64；MyGo `v1.0.0-beta.19`；CrychicUI `v1.1.2-0.20261225040805-91cbeeed8955`
真机实跑：`bash .mygo/spike-drive.sh`（3 轮完整跑，第 3 轮为最终数据，见 `.mygo/spike-drive.log` / `.mygo/spike-run.log`）

## 结论总表

| # | 能力 | 判定 | 用的 API（mygo 源码 file:line / spike 代码行） | 实跑证据 | 注意事项 |
|---|---|---|---|---|---|
| 1 | 第二窗口（Frameless+Transparent+AlwaysOnTop+DisableResize+SkipTaskbar，780 宽） | **能** | `window.go:627 NewWindow`；字段 `Frameless window.go:123`、`DisableResize window.go:159`、`AlwaysOnTop window.go:172`、`SkipTaskbar window.go:177`、`Transparent window.go:184`；spike `cmd/spike/main.go:256-268` | 实跑 HWND=0x34B0F00，尺寸 1170×348px = **780×232 DIP @150%**；`style=0x16CA0000`（**THICKFRAME=false**→不可改尺寸）、`ex=0x200108`（**TOPMOST=0x8=真**、`0x200000`=WS_EX_NOREDIRECTIONBITMAP）、LAYERED=false。截图 `.mygo/spike-win-overlay.png`（1170×348）、`.mygo/spike-crop-transparent.png`（透明圈可见后方窗口文字）、`.mygo/spike-screen-a.png` | ①透明实现走 **WS_EX_NOREDIRECTIONBITMAP + DWM 合成**，不是 WS_EX_LAYERED；`ui` 根需 `c.Root().Style(s.Background(s.Transparent))`，否则根按主题 Background 铺满。②`FitContent` **对原生 UI（Content）无效**（`window.go:102` 注释：Native UI (Content) does not fit），高度只能自己给或用 `SetSize`。③窗口 style 里 WS_CAPTION 位仍为 true（MyGo 用扩展客户区消掉标题栏），判断「无边框」要看视觉/THICKFRAME，不能只看 CAPTION。④SkipTaskbar 在 Windows 用 `ITaskbarList3::DeleteTab`（`internal/windows/taskbar.go:73`），不出现在 ex-style 里，样式位无法直接读数。 |
| 2 | 显示不抢焦点（ShowInactive）+ DisableFocus 行为 | **能** | `window.go:1133 ShowInactive`；`window.go:169 DisableFocus`（= `Focusable: !DisableFocus`，`window.go:846`）；spike `cmd/spike/main.go:458-490`（`ShowInactive` 于 :463）、`:269-277`（DisableFocus 探针） | 三轮实测：显示前后前台 HWND 完全一致（第 3 轮 22:50:44/45 `PASS`，`IsFocused=false IsVisible=true`）；DisableFocus 探针 ex-style **NOACTIVATE=0x08000000=true**，`Show()` 后前台不变，`Focus()` 后 `IsFocused=false` 且前台不变。快照文本：`@e4 不抢焦点:ShowInactive 前台保持不变=true（悬浮窗 IsFocused=false）` | ①`DisableFocus` 只能建窗时给：`Window` 上**没有** `SetDisableFocus`（只有 `SetAlwaysOnTop/SetResizable/SetMovable/...`，`window.go:1447-1523`），建窗后不可改。②DisableFocus 窗口永远收不到文本输入（文档明示）；纯「显示不抢焦点」用 `ShowInactive()`，本轮两个窗都靠它做到全程没抢用户前台。③自动化里 `mygo-automation windows` 的 focused 标志可用于外部核对。 |
| 3 | 无系统标题栏窗口拖动 | **能** | `ui/titlebar.go:99 func (el Element) DragWindow()`（Windows 侧 `internal/windows/window.go:2088 StartDrag` 发 `WM_NCLBUTTONDOWN(HTCAPTION)`）；spike `cmd/spike/main.go:194`（主窗）+`:212`（悬浮窗） | 真实鼠标拖动（`mouse_event` 绝对坐标，`.mygo/spike-drag.ps1`）：rect (300,495)-(1470,843) → (427,570)-(1597,918)，**位移 (127,75)** 生效=true；期间 `GetGUIThreadInfo` **GUI_INMOVESIZE 命中 137/161 次**，说明真的进了系统移动循环。截图 `.mygo/spike-crop-after.png`（窗口已移位） | ①Go 侧无 `Window.StartDrag`，只能靠 `Element.DragWindow()` 画拖拽区（原生 UI）或 CSS `--app-region: drag`（网页）。②**窗口必须先激活**才拖得动（`window.go:108-119` 的注释：自定义拖拽区要求窗口已 active）；`ShowInactive` 后第一次按下去可能只激活不移动。③踩坑：PowerShell 脚本必须 `SetProcessDPIAware()`，否则 DPI 虚拟化把 `SetCursorPos/SetWindowRect` 坐标按 150% 缩小，第一轮「拖动 0 位移」就是脚本坐标错（非 MyGo 问题）。 |
| 4 | 全局热键 `CmdOrCtrl+Shift+O` 显隐悬浮窗 / `CmdOrCtrl+Shift+I` 下一套 +1 | **能** | `modules.go:906 GlobalShortcut.RegisterWith`（`GlobalShortcutOptions modules.go:859`，`IsRegistered modules.go:971`）；spike `cmd/spike/main.go:340-351`（注册，在 `WhenReady` 里）、`:353-367`（两个回调） | 注册：`热键:注册 O(CmdOrCtrl+Shift+O) err=<nil> 已注册=true ; I(CmdOrCtrl+Shift+I) err=<nil> 已注册=true`。真实键盘注入（`keybd_event`，`.mygo/spike-keys.ps1`）后日志：`Ctrl+Shift+I 第 1 次命中 → 计数=1`、`第 2 次 → 计数=2`；`Ctrl+Shift+O 第 1 次 → 悬浮窗隐藏 可见=false`、`第 2 次 → 显示 可见=true`；阶段C `O=2 I=2`，界面显示「下一套计数：2（Ctrl+Shift+I 生效）」（截图 `.mygo/spike-crop-after.png`） | ①**必须在 `App.Run` 之后注册**（本 spike 放 `WhenReady` 回调），`App.Run` 之前调会 panic（docs-zh/app.md:21）。②加速键语法没有 `mod`，用 **`CmdOrCtrl+Shift+O`**（Win 映射 Ctrl）。③热键被别家占用时 `Register/RegisterWith` 返回错误而非 panic，要判 err。④`mygo-automation` 的 `key` 是往窗口内容注入，**触发不了系统级热键**；本轮用 PowerShell `keybd_event` 才验到真生效。 |
| 5 | 托盘（图标 + 菜单：显示主窗口 / 退出） | **能** | `modules.go:1121 NewTray`（`TrayOptions modules.go:1053`，`Icon` 传 PNG 字节）；spike `cmd/spike/main.go:328`（`NewTray`，图标用 `//go:embed icon.png` 72,291 字节） | 日志 `托盘:创建成功 id=spike 图标字节=72291 菜单项=2`；`mygo-automation trays` → `t1 [tray] "金铲铲助手 spike" id=spike menu`；`mygo-automation tray-menu` → `[normal] "显示主窗口"` / `[separator] ""` / `[normal] "退出"`；`mygo-automation tray 显示主窗口` → `ok`，回调日志 `托盘:菜单「显示主窗口」被调用`，主窗变可见（`失焦=true`） | ①`NewTray` 必须在 ready 之后（`App.Run` 前 panic，同第 4 条）。②图标只接受 PNG 字节，建议 16×16 pt / 32×32 px。③`tray-menu` 只能看到结构，真正点中回调要用 `mygo-automation tray <标签>`（本轮已验证）。 |
| 6 | 跨启动持久化 KV | **能** | `plugins/preferences/preferences.go:58 Get` / `:71 Set`；落盘 `App.Path(PathUserData)/preferences.json`；spike `cmd/spike/main.go:369-396` | 连续 3 次启动：第 1 次 `had=false → 写入 launches=1`；第 2 次 `读回 had=true 值=1 → 写 2`；第 3 次 `读回 had=true`，界面 `KV:第 3 次启动（读回 had=true 上次启动="2027-01-01 22:46:24.483"）`。文件内容实测：`C:\Users\lr\AppData\Roaming\spike\preferences.json` → `{ "spike.lastRun": "2027-01-01 22:50:41.462", "spike.launches": 3 }` | ①数据目录由**可执行文件名/app 标识**决定：`go build` 的 dev 版落到 `AppData\Roaming\spike\`（不是 `com.liangxiaorui.jccdesktop`），打包后才会落到 `mygo.json` 的 identifier 目录——切版本/换 exe 名会「读不到上次的值」，Phase 3 要真机确认最终落点。②`Set` 整文件原子替换，值走 JSON，非导出字段/复杂类型要注意可序列化。③面板/悬浮窗位置若要跨启动，另有 `WindowOptions.StateKey`（`window.go` 的 WindowOptions 内）现成能力，可跟 preferences 互补。 |
| 7 | 剪贴板写文本并读回 | **能** | `modules.go:392 Clipboard.WriteText` / `:386 ReadText`；spike `cmd/spike/main.go:398-404` | 应用内：`剪贴板:写入="金铲铲助手 spike 剪贴板 22:46:24.487" 读回=同串 一致=true`（3 轮均 true）。外部读：app 退出后 `powershell Get-Clipboard` 仍返回该串（`金铲铲助手 spike 剪贴板 22:46:24.487`），说明退出时会 flush 到系统 | ①同样只能在 ready 之后调用。②退出后内容可读＝MyGo 退出时自动 `Flush`；若需要 Markdown/HTML 富格式用 `Clipboard.Write(transfer.Data)`（`data-transfer.md`）。③本轮读到的是**最后一个**写剪贴板的值（同一轮里覆盖），多进程并发写会被别的程序冲掉。 |
| 8 | HTTP（dataj）+ `ui/netimage` 加载 gtimg 图 | **能** | `net/http`（spike `cmd/spike/main.go:406-455`，UA/超时 15s）；`ui/netimage/netimage.go:63 Image(url, Options)`（spike `cmd/spike/main.go:216`，`s.Width(150), s.Height(150), s.Radius(12)`） | `HTTP:GET dataj status=200 耗时=1.321s 字节=79208 code=200 success=true 条目=35`（URL `https://www.dataj.cc/api/web/comp/rank?setId=19&gameVersion=19.2d`）；`网络图:GET gtimg status=200 耗时=169ms 字节=43323 类型=image/png 内容="s19_head_elise.png"`；截图里英雄头像正常渲染（`.mygo/spike-win-overlay.png`、`.mygo/spike-crop-transparent.png`） | ①dataj 首轮耗时 4.5s、次轮 1.3s（**冷/热差异大**），数据层要按旧 `http.ts` 口径留重试与缓存。②图片 URL 来自官方 `chess.js`（`https://game.gtimg.cn/images/lol/act/jkzlk/js/19/19.19.4-S20/chess.js` 的 `data[*].picture`，如 `.../mode19s20/hero/s19_head_elise.png`），要带浏览器 UA 才稳。③`netimage` 默认 `Cover` + 最长边 2048 解码 + 内存缓存，占位色取 `Palette.Border`，可直接当官方美术/公告图控件用；需要原始字节（如预取队列）另走 `net/http`。 |

## 复现

```sh
cd E:/workspace/golden-cc/desktop-mygo
go build ./...            # BUILD_OK
go vet ./...              # VET_OK
go test ./...             # Go test: 2 passed in 3 packages
go build -o .mygo/spike.exe ./cmd/spike
bash .mygo/spike-drive.sh # 约 25s：拉起 app → automation 取证 → 真实鼠标/键盘 → 等退出 → 打印 spike-run.log
```

`desktop-mygo/.mygo/` 已 gitignore（`/.mygo/`），所有截图/日志/驱动脚本都在里面：

- 应用自身日志：`.mygo/spike-run.log`（每轮重写）
- 驱动日志：`.mygo/spike-drive.log` / `spike-drive-console.txt`
- 截图：`spike-win-main.png`、`spike-win-overlay.png`、`spike-win-overlay-after.png`、`spike-screen-a.png`(双窗)、`spike-screen-b.png`(仅悬浮窗)、`spike-screen-c.png`(拖动+热键后)、`spike-crop-transparent.png`(透明圈裁剪)、`spike-crop-after.png`(位移+计数=2)
- 驱动脚本：`spike-screen.ps1`（全屏截图，需 DPI aware）、`spike-drag.ps1`（真实鼠标拖动）、`spike-keys.ps1`（真实键盘热键）、`spike-drag-point.txt` / `spike-resize-point.txt`（屏幕坐标由 app 写出）

## 关键原始输出

```
[22:50:41.448] 建窗后:悬浮窗 HWND=0x34B0F00 rect=(300,495)-(1470,843) 尺寸=1170x348 style=0x6CA0000 ex=0x200108 CAPTION=true THICKFRAME=false POPUP=false TOPMOST=true LAYERED=false TOOLWINDOW=false APPWINDOW=false NOACTIVATE=false
[22:50:41.448] 建窗后:DisableFocus探针 HWND=0x1B10C54 rect=(2100,180)-(2460,315) 尺寸=360x135 style=0x16CA0000 ex=0x8000080 ... NOACTIVATE=true
[22:50:41.448] 热键:注册 O(CmdOrCtrl+Shift+O) err=<nil> 已注册=true ; I(CmdOrCtrl+Shift+I) err=<nil> 已注册=true
[22:50:41.465] KV:文件=C:\Users\lr\AppData\Roaming\spike\preferences.json 内容={ "spike.lastRun": "2027-01-01 22:50:41.462", "spike.launches": 3 }
[22:50:45.536] 不抢焦点:ShowInactive PASS 显示前 前台=0x3560D9C pid=4628 标题="进行中 · 界面文字部分不满意之处 — Alma" ; 显示后 前台=0x3560D9C ... 悬浮窗 IsFocused=false IsVisible=true
[22:50:46.7xx] DisableFocus:Show() 后 前台=0x3560D9C 与最初一致=true ; 调 Focus() 后 IsFocused=false 前台=0x3560D9C
[22:50:56.785] 拖动:轮询=161 进入系统移动循环(GUI_INMOVESIZE)=true 首次=22:50:52.503
[22:50:56.785] 拖动:前 rect=(300,495)-(1470,843) 尺寸=1170x348 后 rect=(427,570)-(1597,918) 尺寸=1170x348 位移=(127,75) 生效=true 尺寸变化=false
[22:50:53.xxx] 热键:Ctrl+Shift+I 第 1 次命中 → 下一套计数=1 / 第 2 次命中 → 下一套计数=2
[22:50:53.xxx] 热键:Ctrl+Shift+O 第 1 次命中 → 悬浮窗隐藏，可见=false / 第 2 次命中 → 悬浮窗显示，可见=true
[22:50:59.786] 阶段C:t=22:50:59.786 热键命中统计 Ctrl+Shift+O=2 Ctrl+Shift+I=2（计数信号="下一套计数：2（Ctrl+Shift+I 生效）"）
[22:51:04.288] 收尾:主动退出 App.Quit()
```

```
$ mygo-automation list
38176 "spike" cwd="E:\\workspace\\golden-cc\\desktop-mygo" executable="...\\.mygo\\spike.exe"
$ mygo-automation windows
w1 [content] "Phase1 主窗口"
w2 [content] "Phase1 悬浮窗"
w3 [content] "Phase1 DisableFocus" hidden
$ mygo-automation trays
t1 [tray] "金铲铲助手 spike" id=spike menu
$ mygo-automation tray-menu
[normal] "显示主窗口"
[separator] ""
[normal] "退出"
$ mygo-automation screenshot .mygo/spike-win-overlay.png --window 2
.mygo/spike-win-overlay.png 1170x348
$ mygo-automation tray 显示主窗口
ok
$ tasklist /FI "IMAGENAME eq spike.exe"
INFO: No tasks are running which match the specified criteria.
```

## 对后续 Phase 的影响

1. 悬浮窗方案成立：`Frameless+Transparent+AlwaysOnTop+DisableResize+SkipTaskbar` + `Root().Style(Background(Transparent))` + 内层卡片圆角；`ShowInactive()` 显隐，`DisableFocus` 只在需要「连点击都不激活」时用（选了就不能输入文本）。
2. 热键注册点放 `main.go` 的 `WhenReady` 里（跟 Phase 0 的 `NewWindow` 同处），加速键写 `CmdOrCtrl+Shift+O/I`；Phase 6 打包后要再验一次（打包走 `.app`/安装器，热键冲突与占用情况可能不同）。
3. 悬浮窗尺寸不能靠 `FitContent`，Overlay 的 strip/panel 两态要自己算高度。
4. 拖动只需在自绘标题条上挂 `DragWindow()`；注意「先激活才能拖」——`ShowInactive` 出来的悬浮窗第一次按下可能只是激活，抓不到位移，这是系统行为需在交互上兜底（例如已激活时再拖，或 `ConsumeActivationClick` 需另测）。
5. 用 `go build` 的 dev 版做 preferences 验证时数据目录是 `AppData\Roaming\<exe名>`，与 `mygo.json` 的 identifier 不一致，Phase 3 持久化测试要用 `mygo dev`/`mygo build` 出的正式标识目录复核。
6. 没有阻塞项：8 项**全部「能」**，Phase 2（数据层）可以开工。
