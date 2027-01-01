# PLAN-TOOLS — 新增两个工具：装备速查 + 对局悬浮窗（2027-01-01）

用户需求（02:31 原话要点）：
- 左侧栏给「无悬浮窗」和「装备速查」分别做一个按钮，各自对应自己的内容，不要互相嵌套。
- 官方有的图、官方美术素材直接拿来用；页面一定要有图；文字尽量少，只做最基本辅助。
- 装备速查直接「什么加什么=什么」。
- 主控写计划，子代理实现，主控审查。

两条 lane 并行，各自一个 git worktree，互不改同一个文件：

| lane | 分支 | 负责文件 |
|---|---|---|
| A 装备速查 | `lane/equip-quick` | `src/pages/EquipQuickPage.tsx`、`src/components/equipQuick/*`（新）、`EquipQuick.test.tsx`（新） |
| B 悬浮窗 | `lane/overlay` | `src/pages/OverlayPage.tsx`、`src/components/overlay/*`（新）、`src/overlay.ts`（新）、`Overlay.test.tsx`（新） |

## 共用底座（主控已在 main 做好，lane 不要改）

- `src/store.ts`：Route 新增 `{ name: "equip-quick" }`、`{ name: "overlay" }`；`goEquipQuick()`、`goOverlay()`；`activeNav()` 已映射。
- `src/components/Sidebar.tsx`：新分组「工具」= 装备速查（icon `tag`）+ 悬浮窗（icon `eye`），位于「资料库」与「AI」之间。
- `App.tsx`：`page() === "equip-quick"` → `<EquipQuickPage />`；`page() === "overlay"` → `<OverlayPage />`。
- 占位页 `src/pages/EquipQuickPage.tsx`、`src/pages/OverlayPage.tsx`：由对应 lane 原地替换为真实现（必须保留同名导出 `EquipQuickPage` / `OverlayPage`，不接受 props）。

## 全局硬规则（违反直接打回）

- 代码零注释（含 JSDoc、行内注释、TODO）。注释一个都不要写。
- 只用 `nsh-ui` 官方组件 + 现有 `src/ui/*` 组合层 + `theme-nsh.json` 的 theme token；不自造控件、不写死颜色字面量（现有页面里 theme token 怎么写就怎么写）。
- 官方美术：装备/英雄/羁绊/海克斯图标一律用官方数据里的 `picture`（gtimg 图床），不新增网络域名、不打包新图（`assets/jcc-logo.png` 可复用）。
- 文字最少：标题 + 必要名称/数值，不写说明段落。
- 中文文案。
- 不改已有页面与公共基础组件（`Board.tsx` 例外：若确需加可选 prop，只加不删不改默认行为，并在回报里说明）。
- 不新增 npm 依赖。
- 测试（时间也是成本，硬禁令）：
  - 只准 `nsh test <你的文件>.test.tsx --target windows --headless`（和必要时 `nsh test --changed --target windows --headless`）。
  - 禁止 `nsh test` 全量；禁止跑 `screenshots.test.tsx` / `App.test.tsx`；禁止逐界面截图。需要看图就只在你自己的 test 里加一条截图用例，落 `tmp/`，自己 Read 看。
  - 命令用 `export PATH="$LOCALAPPDATA/nsh/bin:$PATH"`、`export RUSTUP_TOOLCHAIN=1.97.1-x86_64-pc-windows-msvc`。
  - 不抢前台：无头跑，测完进程退出。
- 类型检查 `nsh check` 必须 0 错、`nsh build` 必须过。
- 完成后在你自己的 worktree 分支上 `git add` + `git commit`（commit 信息中文一句话），回报：改动文件清单、关键实现说明、测试输出原文摘要。

---

## 任务 A — 装备速查（EquipQuickPage）

### 数据（已核实，直接用）

- `loadOfficialSeason()`（`src/data/official.ts`）取官方赛季数据；`season.equips` 是 `Record<id, OfficialSeasonEntry>`，条目字段：`id / name / type / basicDesc / desc / picture / icon / synthesis1 / synthesis2`（`SLIM_FIELDS.equips` 已包含 `synthesis1/synthesis2/basicDesc/desc/type`）。
- 实测数据（2026-12-31 赛季，共 173 件）：
  - 基础装备 = `type === "基础装备"`，共 10 件：暴风之剑、反曲之弓、无用大棒、女神之泪、锁子甲、负极斗篷、巨人腰带、金铲铲、拳套、金锅锅。
  - 有合成的条目 = `synthesis1` 与 `synthesis2` 都非空且不是 `"0"`，共 55 条（= 10×10 无序对 C(10,2)+10 对合）。
- 合成对索引：遍历 equip 条目，取 `synthesis1`、`synthesis2` 两个基础装备 id 排序成 key → 成品 entry。同件合成（如 反曲之弓 + 反曲之弓）对角也必须有。
- 已有 `equipRecipe(season, entry)`（`src/data/statInfo.ts`）可参考；不需要改它。
- 读取数据写法参考 `src/pages/StatsPage.tsx` 里 `loadOfficialSeason` + `resource(...)` 模式（含加载骨架 / 错误重试 / 失败不清空）。

### 页面（信息架构，细节自行发挥）

1. 页头沿用现有页面套路：`PageEnter` + `PageHeader`，标题「装备速查」，眉题「工具」。副标题最多一行或不写。
2. **主体：10×10 合成矩阵**（核心视觉）：
   - 顶部一行 = 10 件基础装备官方图标（约 44–52px，`picture`），左侧一列同样 10 件图标；顺序固定（可按官方条目的自然顺序）。
   - 交叉格 = 能合成的成品官方图标（约 36–44px）；没有成品的格留空。
   - 对角线也是成品（同件合成）；矩阵对称。
   - 悬浮（现有 HoverCard 或自带的 hover 预览方式）显示成品名；点击某个格选中。
3. **结果区（等式）**：选中后显示「[散件 A 大图] + [散件 B 大图] = [成品大图 + 名称]」，名称尽量小、画大图；成品可点开装备详情（先看 `EntityDialog.tsx` / `StatsPage` 的详情入口怎么用的，能复用就复用、不能就保持只展示不跳转——不要为此改别人的页面）。
   - 未选中时结果区不堆空文案；可以让矩阵直接当主视觉。
4. 视觉：图标是绝对主体；选中态用 theme 的 gold 描边/高亮；深/浅色都要清晰（用 `bg-card` / `border-border` 之类 token）。

### 测试（EquipQuick.test.tsx）

- 桩一份 official season 夹具（可参考 `test-fixtures.ts` 里已有 official 结构；至少 10 件基础装备 + 几组合成对，包含一组同件合成）。
- 断言：进入页面后能看到基础装备图标（按 accessibilityLabel 或名单断言数）；选择「暴风之剑」+「反曲之弓」后结果区出现对应成品名称（以官方真实数据为准，实现前先确认这对合成出什么）；同件合成对（如 反曲之弓 ×2）也能出结果；无成品组合不崩。
- 跑 `nsh test EquipQuick.test.tsx --target windows --headless`，全过。可加 1 条截图用例落 `tmp/equip-quick-*.png` 自己 Read 检查（深+浅）。

---

## 任务 B — 对局悬浮窗（OverlayPage + 独立置顶小窗 + 全局热键）

### 目标

游戏里按全局热键呼出一个置顶小窗（不抢焦点、无系统边框），一眼看当前强势阵容的 4×7 站位棋盘（官方英雄头像 + 装备角标）；可切换下一套；再按热键隐藏。

### 已核实的 NSH API（在 `desktop/.nsh/types/nsh/desktop.d.ts`，实现前自己再确认）

- `Window.open(component, options: WindowOptions): WindowRef`，`Window.get(id): WindowRef | null`；`WindowOptions` 含 `id / defaultSize / defaultPosition / restoreBounds` 及 `Partial<WindowAttributes>`（`level: "floating"`、`frame: "none"`、`titleBar` hidden、`resizable`、`focusable`、`activate: false`、`taskbar: false`、`transparent: true`、`closable` 等）。
- `WindowRef`：`show() / hide() / close() / set(attrs) / setBounds({origin,size}) / on("close"|"closePress", cb) / bounds / display`。
- `GlobalShortcut.register(shortcut, onPress): Promise<boolean>`、`unregister(shortcut)`、`unregisterAll()`（从 `nsh/desktop` 导出）。语法如 `"mod+shift+O"`（`mod` = Windows 上的 Ctrl）。
- `displays` 访问器可取主屏 `visibleBounds` 摆位置。
- 注意：测试宿主（headless）里这些可能不可用/会抛错 → 全部 try/catch 保护，页面渲染不能依赖它们成功。

### 文件

- `src/overlay.ts`（新）：悬浮窗状态与副作用（signal：是否开启、当前来源「强势 / 收藏」、当前索引；`startOverlay()/stopOverlay()/toggleOverlay()`、`nextComp()/prevComp()`、`registerHotkeys()`；写 `Storage` 可选）。
- `src/components/overlay/OverlayWindow.tsx`（新）：悬浮窗里渲染的内容（`OverlayContent`），另 `src/pages/OverlayPage.tsx` 用同一套组件做页面预览。
- 数据：`fetchCompRank` / `fetchCompDetail`（`src/data/dataj.ts`，可先看 `CompDetail.tsx` 怎么取用 + 缓存）、`loadOfficialSeason`（给英雄头像/装备图）、`boardUnitsFromComp(comp, season)`（`src/components/compView.ts`）→ 喂 `<Board units={...} season={season} />`。
  - ⚠ 先确认 `Board` 里的 `EntityHover` 在悬浮窗里会不会弹跨窗口卡片：若会干扰，给 `Board` 加可选 prop（如 `interactive?: boolean`，默认 true）在小窗里关掉；只加不破坏默认。

### 悬浮窗内容（视觉优先，文字最少）

- 顶部一条：`assets/jcc-logo.png`（24px）+ 阵容名（一行、截断）+ 左右切换胶囊按钮（chevron-left / chevron-right 图标按钮）+ 关闭按钮。
- 主体：`<Board />`（4×7 六边形，官方英雄头像 + 装备角标）占满窗口。
- 数据来源两档（ToggleGroup 或小图标切换）：
  - 「强势」= 当前版本梯队榜前 N（`fetchCompRank`，按现有排序取 5–8 套）；切换即 `fetchCompDetail` 取站位。
  - 「收藏」= `favorites().comps`（`FavoriteComp` 有 `compId / gameVersion / name`），同样取详情站位；收藏为空时该档不显示或极简空态（不写长句）。
- 窗口：`id: "overlay"`，约 400–440 宽 × 560–620 高，`level: "floating"`、`frame: "none"`、`titleBar: { style: "hidden" }`、`activate: false`、`taskbar: false`、`transparent: true`、`resizable: false`；初始位置：主屏 `visibleBounds` 右侧留 24px、顶部留 80px。窗口根节点自己画圆角卡片（`rounded-2xl border border-border bg-card` 等 token），不依赖系统阴影。
- 热键（自己选两个合理的，避免和游戏/系统冲突，注册结果 false 时在页面给出「热键被占用」的简短状态）：
  - 主热键 = 显示/隐藏悬浮窗（默认先用 `mod+shift+O`，可换）。
  - 次热键 = 下一套阵容（默认 `mod+shift+I`）。
- 关闭时清理：`stopOverlay()` 里 `unregister` 热键或 `unregisterAll()`、关窗、复位状态。

### 「悬浮窗」页面（OverlayPage）

- `PageEnter` + `PageHeader`（标题「悬浮窗」，眉题「工具」）。
- 开关卡片：一个主按钮/开关「开启悬浮窗 / 关闭悬浮窗」；显示当前两个热键的键帽样式提示（用现有 `Kbd` 之类官方组件，没有就用简短文字）；来源切换（强势阵容 / 我的收藏）。
- 主体：把 `OverlayContent` 放大预览渲染在页面里（有图有棋盘，用户能看到打开后长什么样）。
- 整页在无头测试环境不能因为 `Window.open`/`GlobalShortcut` 失败而报错。

### 测试（Overlay.test.tsx）

- 桩：`fetchCompRank`/`fetchCompDetail` 数据桩（看现有测试怎么桩 fetch，如 `test-fixtures.ts` 或 App.test.tsx 的模式）；渲染 `OverlayPage`：断言开关可点、来源切换可切、预览能看到阵容名/英雄；断言在无头环境点开启不抛错（不要求真开窗）。
- 只跑 `nsh test Overlay.test.tsx --target windows --headless`。

---

## 合并后主控验证（我负责）

- 合 main，`nsh check`、`nsh build`、单文件相关测试、真机跑 `nsh run` 验证热键/悬浮窗（若可行）、截图自查。
- 先派子代理审查（按以往规矩）再交付。
