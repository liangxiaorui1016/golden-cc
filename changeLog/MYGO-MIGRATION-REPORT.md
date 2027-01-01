# 金铲铲助手 NSH(TXS) → MyGo(Go) 迁移报告

日期：2027-01-02（系统时间）　分支：`main`　范围：`desktop/`（NSH TSX）→ `desktop-mygo/`（Go + MyGo + CrychicUI）

结论：迁移完成。新桌面端 131 个 Go 文件 / 37,141 行（业务 71 文件 25,439 行 + 测试 60 文件 11,702 行），`go vet ./...` 0 错、`go test ./...` **313 个测试全过**（另 6 个 `TestLive*` 需 `JCC_LIVE=1` 才访问真实接口，默认 skip），`go tool mygo build -platform windows/amd64` 20.4s 出 exe + NSIS 安装包。旧 NSH 桌面端已从仓库删除，设计与说明留档 `changeLog/legacy-nsh/`。

## 1. 阶段结果

| 阶段 | 内容 | 提交 | 结果 |
|---|---|---|---|
| 0 | 脚手架、`mygo.json`（name 金铲铲助手 / id `com.liangxiaorui.jccdesktop` / 0.1.0）、图标、主题 token 映射（`changeLog/MYGO-THEME-MAP.md`） | `053986f` | 深浅两套主题接通 |
| 1 | 平台能力 spike 8 项（第二窗口 / ShowInactive / 拖动 / 全局热键 / 托盘 / preferences KV / 剪贴板 / HTTP+网络图） | `ed39731` | 8/8 通过，见 `changeLog/MYGO-SPIKE-REPORT.md` |
| 2 | 数据层 Go 化（`internal/data` 10 个文件：http/dataj/official/zm/changes/media/artwork/statinfo/types/ai） | `0de71f6` | 口径照搬旧版（trait 合并、样本加权、URL 白名单、AI MCP 字符串） |
| 3 | 应用骨架：路由枚举、侧栏（5 组 17 项 + 登录）、自绘标题栏、深浅切换持久化、19 页桩 | `0531303` | 逐页可点通 |
| 4.0 | 共享基础组件（头像 / 图标 / 棋盘 / 趋势图 / 实体悬停弹窗 / Panel / TierBadge 等 25 个文件） | `c02bd44` | `internal/ui/components` |
| 4A–4G | 19 个页面 + 悬浮窗（strip + panel 五 tab）+ 装备速查 / AI Skills / AI MCP / 版本变动 / 公告 / 收藏 / 我的数据 / 设置 / 关于 | `c12bb7b` `fb9f306` `f72e7ac` `cf0306c` `c83c215` `b59db79` `8b89a1f` `17afbf3` | 逐页对照旧版文案 |
| 5 | 测试移植（旧版 16 个 `*.test.tsx` / 109 case 重写为 Go 测试） | 随各 lane | 60 个 `_test.go`，313 个测试通过 |
| 6 | 打包 + 冒烟 + 归档旧版 + 文档收尾 | 本次（未提交，主控审后统一提交） | 见下 |

## 2. 关键数字

| 指标 | 旧 NSH 桌面端 | 新 MyGo 桌面端 |
|---|---|---|
| 文件 | 138 个 tracked（119 个 `.ts/.tsx`，16 个测试文件） | 131 个 `.go`（71 业务 / 60 测试） |
| 代码行 | 26,170 行 `.ts/.tsx` | 37,141 行 Go（业务 25,439 + 测试 11,702） |
| 测试 | 16 个文件 109 case（nsh/test） | 313 个测试通过（`go test ./...`，7 个包） |
| 产物 | NSH 运行时打包 | `build/windows-amd64/`：`金铲铲助手.exe` **21.3 MB** + `jin-chan-chan-zhu-shou-setup-0.1.0-amd64.exe` **6.6 MB** |

打包耗时（`go tool mygo build -platform windows/amd64`）：编译 windows/amd64 **10.4s**，生成 NSIS 安装包 **7.7s**，总计 **20.4s**（wall 20.66s）。NSIS 本机未预装，由 `mygo build` 自动下载完成，无需额外工具。

## 3. 可复现命令

```sh
cd E:/workspace/golden-cc/desktop-mygo
go vet ./...                                  # 0 错
go test ./...                                 # ok ×7 包，313 测试通过
go tool mygo build -platform windows/amd64    # 产物在 build/windows-amd64/（mygo.json 的 out: build）
JCC_LIVE=1 go test ./internal/data/...         # 可选：6 个 TestLive* 访问真实接口
```

`-platform` 只接受 `GOOS/GOARCH`、`web`、`ios`、`android`：`-platform windows` 会被拒（`invalid platform "windows", want GOOS/GOARCH`），正确写法 `windows/amd64`（也是缺省值）。

## 4. 打包 + 冒烟（Phase 6）

- 产物：`desktop-mygo/build/windows-amd64/` → `金铲铲助手.exe`（21.3 MB，免安装可直接跑）+ `jin-chan-chan-zhu-shou-setup-0.1.0-amd64.exe`（6.6 MB，NSIS 安装包）+ `icon.png`。
- 冒烟（免安装 exe，实测）：启动后主窗口句柄非 0、可见，标题码点 `37329,38130,38130,21161,25163` = **金铲铲助手**；首屏自动拉数据渲染出「阵容排行 35 套阵容」；点侧栏「设置」→ 内容区切到设置页（前后截图差 1,277,457 像素，仅内容区变化，侧栏高亮同步）；关闭窗口后进程退出，`tasklist` 无残留。
- 截图：`desktop-mygo/.mygo/phase6-smoke.png`（阵容排行）、`.mygo/phase6-smoke-settings.png`（点侧栏切到设置后）。驱动脚本 `.mygo/phase6-smoke.ps1`（DPI aware + 真实鼠标事件）。
- 注：`mygo build` 的 release 产物会自动剔除 `plugins/automation`，所以 `mygo-automation` 连不上打包版（`no running automation instances`），冒烟改用 PowerShell 窗口校验 + 真实鼠标点击；Phase 4 的逐页交互仍在 dev 版用 automation 验过。

## 5. 踩过的坑

1. **`s.LineHeight` 是倍率不是像素**：它按 `FontSize` 的倍数解释（`style.LineHeight` 文档原文）。照抄旧版 CSS 写 `s.LineHeight(24)` 会让 15px 文字行高 360px，`stats_detail` 三段改成 `1.6` 后正常（`cf0306c`）。
2. **`choice.Segments` 的滑块是动画的**：选中值立刻可读，但 thumb 位置要等动画帧。测试里选完必须推进时钟（`settleSegments`：`Advance(50ms)` ×10），否则断言到的是中间态。
3. **官方快照缓存默认不落盘**：`internal/data` 把旧版 `Storage` 抽象成 `SetStorage(KV)`（key、TTL 8h、`storageGet/storageSet`），但**只有测试调用了 `SetStorage`**，生产入口 `main.go` 没接 → 官方基础配置/赛季快照跨启动不持久（重启要重新拉一次，断网时也用不到上次快照）。列为遗留项（见第 8 节）。
4. **`ShowInactive` / `DisableFocus` 的边界**：`DisableFocus` 只能在建窗时给（没有 `SetDisableFocus`），且该窗口永远收不到文本输入；纯「显示不抢焦点」用 `ShowInactive()`。拖动要求窗口先激活，`ShowInactive` 出来的悬浮窗第一次按下可能只激活不移动。
5. **透明悬浮窗**：走 `WS_EX_NOREDIRECTIONBITMAP` + DWM 合成，根样式必须 `c.Root().Style(s.Background(s.Transparent))`，否则根按主题背景铺满；`FitContent` 对原生 UI 无效，高度自己给。
6. **`-platform windows` 不合法**（见第 3 节），要用 `windows/amd64`。
7. **PowerShell 取证必须 `SetProcessDPIAware()`**：主屏 150% 缩放时，不设会把 `SetCursorPos/ClientToScreen` 坐标按 1.5 倍算错——本轮第一次点侧栏「落在两条导航之间的缝里」就是脚本坐标没换算，不是应用问题。
8. **`preferences` 数据目录跟 exe 名/标识走**：dev 版落到 `AppData\Roaming\<exe名>`，打包后才落到 `com.liangxiaorui.jccdesktop`，换 exe 名会「读不到上次的值」。

## 6. 归档与删除

- `git mv desktop/DESIGN.md changeLog/legacy-nsh/DESIGN.md`、`git mv desktop/README.md changeLog/legacy-nsh/README.md`（旧 NSH 版设计/说明留档）。
- `git rm -r desktop`（138 个 tracked 文件，含 `nsh.json` / `nsh.lock`、16 个 `*.test.tsx`、11 张 assets），随后本地 `rm -rf desktop`（清掉未跟踪的 `.nsh/`），确认目录已不存在。
- 删除前确认 `desktop-mygo` 无任何对 `desktop/` 的引用（assets 已在 Phase 0 复制到 `desktop-mygo/assets/` 并 `//go:embed`）。
- 根 `.gitignore` 清掉 4 条已失效的 `desktop/*` 规则。

## 7. 文档改动

- 根 `README.md` 第 13 行：旧的「`desktop/`：NSH 原生桌面应用 v0.3.0，详见 desktop/README.md」改为 new MyGo 桌面端说明（`desktop-mygo/`，Go + MyGo + CrychicUI，v0.1.0，构建/测试命令，旧版归档指向）。
- `changeLog/PLAN-MYGO-MIGRATION.md` 顶部加状态：已完成（2027-01-02）。
- `changeLog/legacy-nsh/{README,DESIGN}.md` 顶部加归档横幅，指向新桌面端与本报告。
- 本文件 `changeLog/MYGO-MIGRATION-REPORT.md`。

## 8. 遗留清单

1. **官方快照 KV 未接生产**（第 5 节第 3 条）：建议在 `main.go` 里 `data.SetStorage(preferencesAdapter)`（`preferences.Get/Set` 包一层），恢复旧版 8h 落盘快照与断网兜底。属于 `internal/data` 之外的一行接线，本次 Phase 6 不动业务代码，留给主控定。
2. **NSIS 安装包只生成未实装**：`-setup-0.1.0-amd64.exe` 是 `mygo build` 打的，本轮没在本机执行安装流程（启动/托盘/热键/悬浮窗只在免安装 exe + Phase 4 的 dev 版验过）。
3. **打包版未复测托盘、全局热键、悬浮窗**：这三项在 Phase 1 spike 与 Phase 4 lane G 已用 `mygo-automation` + 真实键鼠验过，但打包版自动剔除了 automation 插件，若要按最终验收清单逐项过一遍，需要脚本化键鼠（`.mygo/spike-*.ps1` 可直接复用）。
4. **6 个 `TestLive*` 默认 skip**（`JCC_LIVE=1` 才访问真实接口），CI/默认 `go test ./...` 不会联网。
5. `desktop-mygo/cmd/spike/` 保留了 Phase 1 的 stub 验证程序（不参与主程序构建，占一个包）。
6. `desktop-mygo/.mygo/` 全部取证产物（截图/日志/脚本）按 `.gitignore` 未入库，需要时从本机取。
