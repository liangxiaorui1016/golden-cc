# 金铲铲助手 NSH(TXS) → MyGo(Go) 迁移方案

状态：**已完成**（2027-01-02，Phase 0–6 全部收尾：`desktop-mygo/` 313 个测试通过、`go tool mygo build -platform windows/amd64` 出 exe + NSIS 安装包、旧 `desktop/` 已删并归档到 `changeLog/legacy-nsh/`；总结见 [MYGO-MIGRATION-REPORT.md](MYGO-MIGRATION-REPORT.md)）。
方案：v1（主控出，逐阶段派子代理执行，主控只审）

## 0. 目标与边界

- 把 `desktop/`（NSH TSX 桌面端）重写成 MyGo 原生 Go 应用，放在新目录 `desktop-mygo/`；旧 `desktop/` 留作对照，直到最后一步（Phase 6）才删。
- 不动：`src/jcc_cli`（Python CLI 5,392 行 + 测试 1,217 行）、`changeLog/`、根 `README.md` / `DESIGN.md` / `TEST.md` / `CLI-REFERENCE.md`、`desktop/assets/` 的 11 张 PNG 本体。
- 技术栈：Go + MyGo `v1.0.0-beta.19` + CrychicUI（MyGo 官方外观的社区组件库，19/19 组件有等价物；MujicaUI 宫廷风 / 8bitMyGoUI 像素风不用）。
- 硬规则（每个子代理都要遵守）：
  1. 零注释（代码里不写任何注释）；
  2. 只用 CrychicUI / MyGo 官方组件（`ui.*`），不自造控件；
  3. 颜色只走主题 token，不写颜色字面量；
  4. 界面文案中文，术语与旧版一致（海克斯 / 前四率 / 场 / 主C…）；不新增中英混排、不自造词；
  5. 磁盘找文件优先 everything-search MCP；长输出落盘只回读摘要；python 一律 `python -X utf8`；
  6. 一个 lane 只动自己的文件，不并行改同一文件；有歧义回主控，不自行发明口径。

## 1. 目标目录结构（desktop-mygo/）

```
desktop-mygo/
  go.mod / go.sum
  main.go                       入口：创建 App、主窗口、托盘、热键
  mygo.json                     name 金铲铲助手, identifier com.liangxiaorui.jccdesktop, version 0.1.0
  resources/icon.png            来自 desktop/assets/jcc-logo.png
  assets/                       11 张 PNG（go:embed），来自 desktop/assets/
  internal/
    data/                       HTTP + 数据源（对应 desktop/src/data/*.ts，11 文件 4,768 行）
      http.go dataj.go official.go zm.go changes.go media.go artwork.go statinfo.go types.go ai.go
    app/                        App 状态：路由、主题(深/浅)、设置、收藏、overlay 状态（对应 store.ts/overlay.ts/favorites.ts/profile.ts）
    ui/
      shell/                    Sidebar、AppTitleBar、AppearanceToggle、PageEnter、路由
      pages/                    19 个页面（对应 desktop/src/pages/）
      components/               Board、HeroPortrait、CompCard、EntityHover、EntityDialog、DetailHero…（对应 desktop/src/components/）
      overlay/                  悬浮窗内容（对应 OverlayContent.tsx 1,510 行）
  internal/data/*_test.go 等    Go 测试
```

## 2. 阶段划分（每阶段一个可验收里程碑）

### Phase 0 — 脚手架 + 主题（1 个子代理）

1. `mygo init -template native desktop-mygo`（Go module: `github.com/liangxiaorui1016/golden-cc/desktop-mygo`，若不便就用本地 module 名 `jcc-desktop`）；`go get github.com/egoist/mygo@v1.0.0-beta.19` + `go get github.com/ELY-Open-Source/CrychicUI@v1.1.2-0.20261225040805-91cbeeed8955`（以 go mod 缓存版本为准）。
2. `mygo.json`：name `金铲铲助手`、identifier `com.liangxiaorui.jccdesktop`、version `0.1.0`；`resources/icon.png` 用 `desktop/assets/jcc-logo.png` 缩放方形版本。
3. `assets/` 复制 `desktop/assets/*.png`（11 张），用 `//go:embed` 打包（这是编译器指令，允许的注释例外）。
4. 主窗口：1280×820，min 1024×680；自绘标题栏 40px（CrychicUI 是否有 titlebar 组件——查，没有就用布局自搭）。
5. 主题映射：读 `desktop/theme-nsh.json` 的 token（gold / muted-foreground / border / card / primary / prismatic 等）→ 查 CrychicUI 的 `theme` 包（或 MyGo `ui.Theme`）能覆盖哪些、不能覆盖的如何配置；产出一张「旧 token → 新主题」对照表（写进 `changeLog/MYGO-THEME-MAP.md`）。深浅两套都要。
6. 验收：`go build ./...` 过、`mygo vet` 0 错、`mygo dev` 能起窗口出截图。

### Phase 1 — 平台能力验证（spike，1 个子代理，**最高风险，先行**）

目标：用最小 demo 证明这 8 项在 MyGo beta.19 上真能用（已查到 API 存在，这一步是实跑验证）。

| # | 能力 | 用在哪 | API 线索 |
|---|---|---|---|
| 1 | 第二窗口（overlay）：独立 `NewWindow`，Frameless/Transparent/AlwaysOnTop/DisableResize/SkipTaskbar | 对局悬浮窗 | `window.go:627 NewWindow(WindowOptions)` |
| 2 | 显示不抢焦点 | 悬浮窗（strip 模式） | `ShowInactive()` / `DisableFocus`（注意：建窗后不可改） |
| 3 | 窗口拖动（无系统标题栏） | 悬浮窗顶栏、主窗标题栏 | CSS `--app-region: drag` 或 `ui.Element.DragWindow()` |
| 4 | 全局热键 | Ctrl+Shift+O 显隐悬浮窗、Ctrl+Shift+I 下一套 | `GlobalShortcut.RegisterWith` |
| 5 | 托盘（图标+菜单） | 显示主窗口 / 退出 | `NewTray` `SetMenu` `OnClick` |
| 6 | 跨启动持久化 KV | 悬浮窗位置/样式、外观深/浅、收藏 | `plugins/preferences` |
| 7 | 剪贴板写文本 | 复制阵容码、复制 AI 提示词 | `Clipboard.WriteText` |
| 8 | HTTP + 网络图 | 拉 dataj 接口、加载 gtimg 官方英雄图 | `net/http`、`ui/netimage` |

产物：`desktop-mygo` 内可运行 demo + `changeLog/MYGO-SPIKE-REPORT.md`（逐项：判定 / 代码位置 / 实跑结果）。
Gate：8 项里有任何一项不成立（尤其是 2/4），先停下来汇报，不上主业务。

### Phase 2 — 数据层 Go 化（2 个子代理，按文件分两路并行）

移植 `desktop/src/data/*.ts` → `desktop-mygo/internal/data/*.go`，**逻辑与口径逐条对齐**（不是重设计）：

- lane X：`http.ts`(70) `dataj.ts`(628) `official.ts`(646) `artwork.ts`(279)
- lane Y：`zm.ts`(529) `changes.ts`(1055) `media.ts`(358) `statInfo.ts`(346) `types.ts`(501) `ai.ts`(178)

必须保住的口径（旧版踩过的坑，逐条照搬）：
- `normalizeStatsRows`：trait 按 traitId 合并、样本求和、三率按样本加权（2 位小数）、playRate 相加；
- 阵容数据源的字段与版本（gameVersion 19.2d、setId 19），以及缓存 TTL；
- 官方美术 URL 白名单（gtimg.cn / jcc.qq.com / q.qlogo.cn 规则一致）；
- AI 页 MCP 配置字符串照旧（`python -X utf8 -m jcc_cli.mcp`，PYTHONPATH 可配置化，别写死路径）；
- 网络层：UA、超时、重试口径与 `http.ts` 一致。

验收：`go test ./internal/data/...` 过（把 `StatsData.test.tsx` 的纯逻辑断言转成 Go 表驱动测试）+ 用真实接口跑一次、抽样对比 TS 版输出。

### Phase 3 — 应用骨架 + 导航（1 个子代理）

- 对应 `store.ts`（路由枚举、activeNav、侧边栏分组）、`components/Sidebar.tsx`、`components/AppTitleBar.tsx`、`shell/AppearanceToggle.tsx`、`ui/PageHeader`、`ui/Panel`、`ui/SectionHeader`、`ui/PageEnter`。
- 19 个页面全部建空壳并接通路由；外观深/浅切换与持久化（Phase 1 的 preferences）。
- 验收：`mygo dev` 逐页点通，截图（深色 + 浅色）。

### Phase 4 — 页面移植（按 lane 分批，每批 1 个子代理）

顺序按「首页 → 主力 → 工具 → 悬浮窗」；每个 lane 自带测试与截图，我审图后合入。

| lane | 页面（旧行数） | 附带组件 | 组件映射提醒 |
|---|---|---|---|
| A | Home(529) CompList(281) CompDetail(252) | CompCard(144) CompTableRow(125) CompCardHarness | Button→Solid/IconButton/Outline；Select→SelectMenu；Table→DataTable；Badge→Badge |
| B | StatsPage(467) StatsDetail(347) HexDetailPage(92) | DetailHero(103) DetailSections(223) DetailExtra(187) StatStrip VideoSection(249) DistributionBars(80) TrendBars(85) | Tabs→PillTabs/UnderlineTabs；ToggleGroup→ToggleSet；Alert→Alert；Empty→EmptyState；Spinner→Spin |
| C | Explorer(293) OfficialLineups(205) OfficialLineupDetail(380) | HeroGrid 等 | Combobox 多选 → MultiCombo / MultiSelect（CrychicUI） |
| D | ChangesPage(461) NewsList(165) NewsDetail(86) | EntityHover(80) EntityDialog(108) | HoverCard→HoverCard；Dialog→Modal；Toast→Toaster |
| E | Favorites(123) ProfilePage(488) SettingsPage(47) AboutPage(37) | — | HoverCard；Kbd→Kbd |
| F | EquipQuickPage(77) AiSkillsPage(91) AiMcpPage(103) | equipQuick/*（矩阵/等式/卡片栅格） | Dialog→Modal；Clipboard |
| G | OverlayPage(348) + 悬浮窗内容 OverlayContent(1,510) + overlay 状态 | overlay.ts(465) tray.ts(30) | 用 Phase 1 验证过的窗口/热键/托盘/ShowInactive 方案 |

- `TrendBars` 用了 `nsh/base/plot`，MyGo 没有等价 API → 用 CrychicUI 的 chart 包或手绘；这一条单独在 lane B 里先出方案再实现。
- 每 lane 验收：`go vet` + `go test` + 该页无头/窗口截图；页面文案逐条对照旧版（不得新增自造词）。

### Phase 5 — 测试移植（跟每个 lane 自带，不单独一轮）

- 旧版 14 个测试文件 / 4,554 行 / 109 个 case 依赖 `nsh/test`，全部重写为 Go 测试；
- 优先复刻这些回归：Overlay（速览 / 主C 兜底 / 变阵放大 / 不含禁用词）、App 导航、StatsDetail、EquipQuick、entity hover/dialog、settings。

### Phase 6 — 打包 + 收尾

- `mygo build -platform windows` 出安装包，真机安装验证：启动、托盘、热键、悬浮窗、深浅色；
- 删 `desktop/`（NSH 旧版）与 `nsh.json` / `nsh.lock`；
- 更新根 `README.md` / `DESIGN.md`、把本方案与各阶段报告留 `changeLog/`。

## 3. 最终验收清单

- `go vet` 0 错；`go test ./...` 全过；
- 19 个页面全部可点通，功能与旧版对齐（逐页核对清单）；
- 悬浮窗：strip / panel 样式、热键显隐、Ctrl+Shift+I 切套、拖动、点击 tab；
- 托盘、复制阵容码、AI 提示词复制、深/浅色；
- 安装包可装可跑。

## 4. 子代理派发模板（主控每次派活时带上的规则段）

- 仓库 `E:\workspace\golden-cc`，新代码全在 `desktop-mygo\`；
- 零注释；只用 CrychicUI / MyGo 官方组件；颜色只走主题 token；中文文案、术语与旧版一致；
- 磁盘找文件优先 everything-search MCP；长输出落盘只回读摘要；python 一律 `python -X utf8`；
- 只动本 lane 文件；不改其它 lane 文件；不 git push（主控审后统一提交）；
- 验收要贴真实命令输出（go vet / go test / mygo build）。
