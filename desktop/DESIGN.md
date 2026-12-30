# 金铲铲助手 · 设计说明

> 目标平台：Windows 桌面（NSH 原生窗口，TSX + nsh-ui）。默认窗口 1280×820，最小窗口 1024×680。  
> 视觉原则：游戏美术资源优先，卡片 / 表格 / 棋盘 / 图表承担信息；文字只做标签、指标和必要攻略说明。

## 1. 信息架构

左侧分组导航，当前页以 `selected` 背景高亮，内容区独立滚动；最上方是应用自绘的窗口标题栏（品牌 + 窗口按钮）：

| 分组 | 页面 | 说明 |
| --- | --- | --- |
| 主页 | 总览 | 当前赛季指标、快捷入口、当前版本强势阵容（按梯队与均排）、资料榜单 Top 5（英雄/装备/海克斯/羁绊）、最新官方公告 |
| 阵容 | 阵容排行（默认页） | dataj 梯队阵容；卡片/表格双视图，梯队筛选、搜索、排序、刷新 |
| 阵容 | 数据检索 | 英雄/装备/羁绊/海克斯四个可搜索多选 Combobox，按 AND 条件调用 dataj 检索器，展示命中指标与阵容卡片 |
| 阵容 | 官方阵容库 / 详情 | 腾讯官方阵容，卡片展示英雄 + 装备、作者/时间/赞/阵容码；详情为 4~9 级阶段站位、海克斯、阵容码与运营攻略 |
| 资料库 | 英雄 / 装备 / 海克斯 / 羁绊 | 真实图片 + 指标表；行内图片、搜索、五种排序 |
| 资讯与收藏 | 官方公告 / 公告详情 | 腾讯官方公告列表（标题/作者搜索），正文按段落阅读 |
| 资讯与收藏 | 我的收藏 | 本地保存的阵容与官方阵容，可回看详情或取消收藏 |

页面切换不保留滚动位置；筛选词、梯队、排序、视图、官方搜索词、公告搜索词放到 `src/store.ts` 的模块级 signal，从详情返回列表时不会丢。收藏状态在 `src/favorites.ts`（`Storage` 持久化）。

## 2. 视觉体系

主题来自 `E:\nsh-themes\nsh.json`（NSH 官方预设），复制到 `theme-nsh.json` 后合并项目语义 token；`nsh.json` 设置 `appearance: "system"`，浅色/深色都走同一套组件。

### 2.1 颜色 token

所有界面颜色都通过 token 类使用，组件层没有裸 hex：

| 语义 | token 示例 | 用途 |
| --- | --- | --- |
| 梯度 | `tier-s` / `tier-a` / `tier-b` / `tier-c` / `tier-d` 及对应 `-soft`、`-border` | S/A/B/C/D 徽章；`null` 使用中性 `未定级` |
| 费用 | `cost-1` … `cost-5` | 六边形头像描边；同时在文字里显示“5费”等，不只靠颜色 |
| 名次 | `rank-1` … `rank-8` | 名次分布条形图；从绿色到红色，另带排名文字与数值 |
| 涨跌 | `up` / `down` | 平均排名好于 3.5 / 差于 4.5 的语义色 |
| 星级/金属 | `gold` / `silver` / `bronze` | 主C文字、英雄星级圆点 |
| 棋盘 | `board-light` / `board-dark` / `board-edge` | 4×7 棋盘交替格与边框 |
| 羁绊图标底 | `trait-tile` / `trait-tile-foreground` | 羁绊图标为白色线稿，始终放在深色图上保证浅色/深色都清晰 |
| 图表 | `chart-1`（主题自带） | 趋势柱 |

### 2.2 字体与密度

- 字体栈：`Figtree, "Microsoft YaHei UI", "Microsoft YaHei", system-ui, sans-serif`。
- 页面标题 `text-2xl`，区块标题 `text-sm`/`text-base`，说明与表头 `text-xs`，正文 `text-sm`，指标数字 `text-xl` 或 `text-2xl` 并带 `tabular-nums`。
- 桌面紧凑密度：按钮主要 `sm`，表格表头 `text-xs`，英雄行 `h-14`，卡片内边距 `p-4`。
- 卡片圆角 16px（`rounded-xl`），控件圆角 10px（`rounded-(--radius)`），头像/图标有小圆角或六边形裁切。

### 2.3 美术资源

- 英雄头像：真实官方 `picture`，六边形 `clip-path`，费用色描边，星级圆点，装备角标；无图时回退首字。
- 羁绊：官方 `trait.js` 真实图标，白色线稿放在深色小方块。
- 装备 / 海克斯：dataj 统计行或官方资料源提供的真实 `picture` / `icon`。
- 所有图片失败时由首字占位，不出现空白块。

### 2.4 窗口标题栏（自绘）

- `nsh.json` 的 `window.titleBar` 与 `<Window titleBar>` 统一设为 `{ style: "hidden", height: 40, controls: "app" }`：系统标题栏与系统窗口按钮都不显示，首帧就是应用自己的 40px 栏，无双层标题栏。
- 标题栏用 `nsh/base` 的 `TitleBar`（拖动、双击最大化/还原、右键窗口菜单由 NSH 原生处理）；左侧 `w-52` 品牌区用 `bg-sidebar` 与侧边栏同色，右侧背景 `bg-background`，底部 `border-b border-border` 分隔内容。
- 品牌区：20×22 六边形 `bg-primary` + “铲”，应用名 `text-sm font-semibold`，版本 `v0.3.0` 弱化显示。
- 右侧窗口按钮为 `desktop={{ windowControl: "minimize" | "maximize" | "close" }}` 的 View：40×44 点击区，`hover:bg-muted active:bg-muted`，100ms 颜色过渡，`motion-reduce` 关闭；最大化图标为 10×10 方框（最大化时换回 `copy` 图标表示还原），最小化/关闭用 nsh-ui `Icon`（`minus` / `x`）。每个按钮有中文 `accessibilityLabel`。
- 不再在侧边栏顶部重复品牌块；侧边栏从导航分组开始。

## 3. 页面视觉结构

### 总览
- 页头：eyebrow `金铲铲国服 · 当前版本`、标题 `总览`、副标题（dataj 版本 + 官方版本 + 赛季名）、右侧“刷新全部”。
- 4 个快捷入口卡片（图标 + 标题 + 一行说明 + 右箭头）：数据检索 / 官方阵容库 / 官方公告 / 我的收藏（收藏数量）。
- 当前赛季：一张 Panel，4 个 `MetricTile`（官方赛季 / 官方版本 / dataj 版本 / 赛季阵容）。
- 当前版本强势阵容：`SectionHeader` + “查看全部”；4 张 `CompCard`（2×2 自适应换行）。
- 资料榜单：4 个等宽 Panel（英雄/装备/海克斯/羁绊），每行缩略图 + 名称 + 前四率 + 出场率；右上“全部”进入资料库。
- 腾讯官方公告：浅容器内 4 行（日期 + 标题 + 箭头），点击进正文。
- 底部来源说明小字。

### 数据检索
- 页头 + 说明；条件 Panel：4 个带标签的 `Combobox`（multiple、可搜索、显示 chips），按窗口宽度换行（最小 220px）；操作行：主按钮“开始检索”（icon=search，无选择时禁用并 loading）、描边“清空条件”、“已选 N 项 · 多条件为「同时满足」”。
- 首次未检索时显示 `EmptyHint` 引导；检索中显示 `LoadingCards`；失败 `Alert` + 重试；结果先 5 个 `MetricTile`（命中阵容 / 相关对局 / 平均排名 / 前四率 / 登顶率），再是阵容卡片，无结果给 `EmptyHint`。
- 资源：页面统计选项来自 4 个 SSR 统计页（5 分钟模块级缓存）；检索请求只在点击后发出。

### 阵容排行
- 顶部：eyebrow + 大标题 + 版本/套数/官方版本说明；右侧“刷新”。
- 工具条：搜索框、梯队 Select（选项标题“A 级阵容”“未定级阵容”避免与卡片徽章文本重名）、排序 Select、卡片/表格 ToggleGroup。
- 卡片：梯度徽章 + 阵容名 + 样本量 + 大号均排；第二行最多 7 个英雄六边形头像（主C、核心优先排序）并挂装备；第三行羁绊图标 + 名称 + 前四/登顶/出场率。
- 表格：梯度、阵容、英雄头像、羁绊图标、均排、前四、登顶、出场、进入详情。
- 首次加载为卡片轮廓骨架；失败为 destructive Alert + 重试；无结果是 Empty + 清除筛选。
- 卡片最小宽度 420px：1280 宽两列，1024 宽自动单列，避免横向挤压。

### 阵容详情
- 顶部：返回按钮、阵容名 + 梯度、dataj 版本/样本/官方版本；右侧“收藏 / 已收藏”按钮（icon=plus / check）。
- 5 个指标卡：均排、前四、登顶、出场、样本。
- 左：4×7 棋盘；右：羁绊条、名次分布、阵容码（可选中 + 复制）。
- 英雄与装备：每名英雄一张小卡，显示头像、费用、星级、主C/副C、装备图标及名称。
- 补充数据分区块：英雄统计表、海克斯推荐、装备排行、阶段构筑、近况趋势；每个区块独立请求、独立显示加载/错误/重试，不阻塞主内容。
- 名次分布条形图按各名次样本相对最大值定宽，标注排名/占比/样本数；趋势柱按前四率定高。

### 官方阵容
- 列表：卡片直接取同一份 lineup JSON 的 `levelMap` 英雄，展示最多 10 个头像 + 装备角标；显示名称、作者、时间、赞、shareCode。
- 详情：作者/发布时间/点赞/阵容码/可用阶段指标卡；右上“收藏 / 已收藏”；阶段 ToggleGroup（4~9 级）切换棋盘；右侧海克斯推荐/可替换、官方阵容码；下方四张运营攻略卡（前期、节奏、站位与对位、海克斯与装备）。

### 官方公告
- 列表：页头说明（总条数）、搜索框、刷新；每行是扁平的卡片按钮：日期两行（`YYYY-MM-DD` / `HH:mm`）+ 标题（truncate）+ 作者 + 右箭头；加载用 `LoadingRows`，失败 `Alert`，无结果 `Empty` + 清空搜索。
- 详情：返回、标题与作者/时间、正文卡片（最大宽度 3xl，段落 `text-sm leading-relaxed`，正文卡片底部来源说明）；加载 Spinner，失败 `Alert` + 重试，无正文给提示。
- 只渲染纯文本，不加载公告 HTML 中的图片。

### 我的收藏
- 页头说明收藏数量；两张 Panel：收藏的阵容（TierBadge + 名称 + 均排/前四/样本 + 查看/取消收藏）与收藏的官方阵容（名称 + 查看/取消收藏）。
- 空态给出如何收藏的指引，并提供去阵容排行 / 官方阵容库的入口。

### 资料库
- 顶部统一标题 + 真实条数。
- 表头固定、内容由 `List` 虚拟化滚动；行内带英雄头像 / 装备图标 / 海克斯图标 / 羁绊图标，以及“推荐装备/推荐英雄”图片列。
- 搜索 + 均排/前四/登顶/出场/样本排序；首次加载为骨架，错误给重试，空结果给清除搜索。

## 4. 组件

### 应用自己的组合层（`src/ui/`）
- `Panel` / `SectionHeader`：所有卡片统一圆角、边框、内边距和标题行。
- `PageHeader`：标题、eyebrow、副标题、右侧操作。
- `MetricTile`：指标标签 + 数值 + 趋势色。
- `EmptyHint`：区块内小型空态。
- `LoadingCards` / `LoadingRows`：列表和表格的骨架。

### 领域组件（`src/components/`）
- `AppTitleBar`：自绘窗口标题栏（`TitleBar` + 品牌区 + `windowControl` 按钮）。
- `HeroPortrait`：六边形头像 + 费用描边 + 星级点 + 装备角标 + 首字回退。
- `Board`：4×7 棋盘，row 1 显示在最上、row 4 在最下；真实 `row,col` 站位。
- `TierBadge`、`TraitIcon`、`ItemIcon`、`GameIcon`。
- `DistributionBars`、`TrendBars`。
- `CompCard`、`CompTableRow`。
- `DetailSections` / `DetailExtra`：`/heroes`、`/hexes`、`/equips`、`/battle-builds`、`/trend` 区块。
- `Sidebar`：分组、当前页高亮、数据源说明。

### 直接使用 nsh-ui
`Button`、`Input`、`Combobox`、`Select`、`ToggleGroup`、`Table`、`Alert`、`Empty`、`Skeleton`、`Spinner`、`Tooltip`、`Toaster`、`toast()`、`Icon`；通过 `setTranslator` 把库内建文案翻成中文。

## 5. 状态与无障碍

- 每个页面/区块都有：首次加载骨架/Spinner、错误 Alert + 重试、空态、正常内容。
- 卡片整卡是语义 `Button`，`accessibilityLabel` 为“查看<阵容名>”；详情返回、复制阵容码、收藏/取消收藏等按钮都有中文名称。
- 资料库表头、Select、Combobox、ToggleGroup、搜索框都有明确标签；Combobox 选项按样本量倒序、同名去重。
- 羁绊图标带 Tooltip；棋盘头像 hover 显示英雄名 / 费用 / 主C；按钮和 ToggleGroup 使用 nsh-ui 自带的焦点与键盘行为。
- 颜色不单独表意：梯度、名次、费用均有文字/数值辅助。
- 不展示原始英文 API 字段；数据源品牌名（dataj、腾讯官方）与游戏专有名词除外。
- 窗口按钮有 `accessibilityLabel`（最小化 / 最大化或还原窗口 / 关闭窗口）；标题栏可拖动、双击最大化，系统标题栏隐藏后仍保留 NSH 的缩放边框、阴影与圆角。

## 6. 动效清单（Motion inventory）

| 变化 | 使用的工具 | 时长/缓动 | 减少动态效果 |
| --- | --- | --- | --- |
| 页面切换 | 桌面按手册即时切换；不跨页面滑动 | 无动画 | 同 |
| 侧边栏当前项 | nsh-ui Button 的 selected 状态 | 按库内置过渡 | 由 nsh-ui 关闭 |
| 标题栏窗口按钮 hover / active | `transition-colors duration-100` + `hover:bg-muted active:bg-muted` | 100ms，默认缓动 | `motion-reduce:transition-none` |
| 最大化 ↔ 还原图标切换 | 条件渲染（方框 / copy 图标），无动画 | 即时 | 同 |
| 卡片 hover | `transition-colors` 背景 wash（150ms，ease-out） | 150ms，ease-out | `motion-reduce:transition-none` |
| 卡片按下 | nsh-ui 按压缩放 + `active:opacity-90` | 按库内置 | 按库内置关闭 |
| 快捷入口 / 公告行 / 列表行 hover | `hover:bg-muted/40` 或 `hover:bg-muted/30` 颜色变化 | 150ms（卡片）或库内置 | `motion-reduce:transition-none` |
| Combobox 弹层打开/关闭、选择 chip | nsh-ui Combobox 原生弹层动效 | 按库内置 | 按库内置关闭 |
| Select 弹层打开/关闭 | nsh-ui Select 原生弹层动效 | 按库内置 | 按库内置关闭 |
| ToggleGroup / Tabs 外观切换 | nsh-ui 原生状态 | 按库内置 | 按库内置关闭 |
| 复制 / 收藏成功/失败 | nsh-ui Toast 滑入/淡出 | 按库内置 | 按库内置关闭 |
| 骨架加载 | nsh-ui Skeleton 脉动；Spinner 旋转 | 按库内置 | 骨架遵循减少动态；Spinner 仍转（表示进行中） |
| 名次分布/趋势更新 | 不添加动画：数据阅读区，避免跳动 | 无 | 同 |
| 主题切换 | token 值即时切换（标题栏、侧边栏、窗口按钮一并跟随） | 无额外动画 | 同 |

## 7. Finishing / Design review（本轮核对）

**已验证（截图 + 测试）**
- 浅色/深色：阵容排行、阵容详情、英雄资料库、羁绊资料库、官方阵容库、官方阵容详情、总览、数据检索、官方公告。
- 自绘标题栏：light/dark 截图确认顶部为 40px 应用标题栏（左侧侧边栏同色品牌区、右侧三个窗口按钮），无双层标题栏；窗口按钮 hover 颜色、最大化图标切换由条件渲染实现。
- 1024 宽：阵容排行、阵容详情、英雄资料库、官方阵容库、官方阵容详情（沿用上一轮专项；新页面为自适应 wrap 布局，检索条件/榜单/快捷入口在窄宽换行）。
- 资料库 110 / 139 / 299 / 97 行滚动截图；官方 49 套；dataj 35 套；公告 620 条。
- 卡片/表格切换、搜索空态、梯队筛选、排序、错误重试、复制阵容码、阶段切换由 `App.test.tsx` 覆盖（9 条）。
- 新增功能由 `App.test.tsx` 覆盖：总览（赛季指标/强势阵容/资料榜单/公告）、数据检索（Combobox 多选 → 开始检索 → 指标与卡片 → 清空条件）、官方公告（列表 → 正文 → 返回）、收藏（详情收藏 → 我的收藏 → 取消收藏）。
- live 截图测试 2 条通过（浅色/深色各一次），覆盖真实 dataj / 腾讯官方公告请求与自绘标题栏。

**未验证 / 限制**
- 未用 `nsh run` 在真实桌面窗口逐个页面人工查看；截图来自 Win32 测试宿主（`nsh test --target windows --headless`）。
- 未做屏幕阅读器人工朗读测试；仅通过语义控件、可访问名称和测试选择器验证。
- 标题栏拖动、双击最大化、Windows 贴边分屏属于 NSH 原生行为，headless 测试不做真机手势验证。
- 移动端/TUI 不在本次目标内。
- 官方赛季与 dataj 统计数字随上游变化；当前数据快照为 2026-12-30。
