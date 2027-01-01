> **已归档（2027-01-02）**：旧的 NSH（TSX）桌面端 `desktop/` 已从仓库删除，本文件与 [README.md](README.md) 只作留档。新桌面端在 `desktop-mygo/`（Go + MyGo + CrychicUI，v0.1.0），见仓库 [README.md](../../README.md) 与 [MYGO-MIGRATION-REPORT.md](../MYGO-MIGRATION-REPORT.md)。

# 金铲铲助手 · 设计说明

> 目标平台：Windows 桌面（NSH 原生窗口，TSX + nsh-ui）。默认窗口 1280×820，最小窗口 1024×680。  
> 视觉原则：游戏美术资源优先，卡片 / 表格 / 棋盘 / 图表承担信息；文字只做标签、指标和必要攻略说明。

## 1. 信息架构

左侧分组导航，当前页以 `selected` 背景高亮，内容区独立滚动；最下方是登录入口（未登录显示「登录」，登录后显示角色名/「我的数据」）；最上方是应用自绘的窗口标题栏（品牌 + 窗口按钮）：

| 分组 | 页面 | 说明 |
| --- | --- | --- |
| 主页 | 总览 | 赛季概览（赛季名/阵容/英雄/装备数）、快捷入口、当前版本强势阵容（按梯队与均排）、资料榜单 Top 5（英雄/装备/海克斯/羁绊）、最新公告 |
| 阵容 | 阵容排行（默认页） | 梯队阵容；卡片/表格双视图，梯队筛选、搜索、排序、刷新 |
| 阵容 | 数据检索 | 英雄/装备/羁绊/海克斯四个可搜索多选 Combobox，按 AND 条件调用检索接口，展示命中指标与阵容卡片 |
| 阵容 | 推荐阵容 / 详情 | 推荐阵容，卡片展示英雄 + 装备、时间/赞/阵容码；详情为阶段站位（只列有站位的等级）、可悬浮/点击的海克斯推荐、阵容码与运营攻略 |
| 资料库 | 英雄 / 装备 / 海克斯 / 羁绊 | 真实图片 + 指标表；行内图片、搜索、五种排序；装备/海克斯/羁绊支持悬浮预览（HoverCard）与详情页 |
| 工具 | 装备速查 | 左矩阵 + 右列表两栏（整页不滚动）：左栏 10×10 合成矩阵（基础装备官方图标做表头与左列、交叉格为成品官方图标，对角线同件合成；格 32–56px）+ 紧贴下方的等式结果条；右栏分类 Tabs + 搜索 + 装备卡片栅格（内部滚动）。悬浮出成品名、点击在结果条给「A + B = 成品」等式 |
| 工具 | 悬浮窗 | 开启后弹独立置顶小窗（520 宽、高度贴合内容；紧凑条 / 完整面板两种样式一键切换，顶栏整条可拖动并记住位置）+ 两个全局热键；页面负责开关、样式与来源切换、上一套 / 下一套与阵容卡片列表 |
| AI | Skills | 6 张游戏美术卡片（英雄头像 / 装备 / 海克斯 / 羁绊图标）+ 悬浮预览提示词 + 点击复制 |
| AI | MCP | 官方图标 + 6 张游戏美术工具分组卡 +「查看配置 / 复制配置」；配置 JSON 放在 Dialog |
| 更多 | 版本变动 | 当前官方版本 vs 上一版：按英雄/装备/羁绊/海克斯/机制分组，以美术资源卡片陈列（头像/图标 + 名称 + 增强/削弱或新增/移除标签 + 一行摘要；机制条目用官方美术，缺图回退金铲铲 logo）；点击卡片弹出详情卡片看逐条改动；类别/关键词/仅增强或仅削弱筛选 |
| 更多 | 公告 / 公告详情 | 公告列表（标题搜索，每行类型徽章），正文按段落阅读 |
| 更多 | 我的收藏 | 本地保存的阵容与推荐阵容，可回看详情或取消收藏 |
| 更多 | 设置 | 只有「外观」一项：跟随系统 / 浅色 / 深色三选一的分段控件，立即生效并记在本机 |
| 更多 | 关于 | 应用品牌、版本/构建/语言与一句说明 |
| 底部登录入口 | 登录 / 我的数据 | 微信扫码登录与角色绑定；个人页展示头像/段位/成就、指标卡、名次分布、最近对局、常用英雄与胜率等图表 |

页面切换不保留滚动位置；筛选词、梯队、排序、视图、推荐阵容搜索词、公告搜索词放到 `src/store.ts` 的模块级 signal，从详情返回列表时不会丢。收藏状态在 `src/favorites.ts`（`Storage` 持久化）。界面不展示数据源/来源/上游版本标注，错误提示统一为简短提示。分组顺序：主页 / 阵容 / 资料库 / 工具 / AI / 更多；「更多」固定在分组最下方，登录入口在其下；导航区可滚动，最小窗口高度下登录入口仍固定可见。对局悬浮窗是主窗之外的第二个窗口（`level: "floating"`、无边框、不占任务栏；紧凑条 `activate: false` 不抢键盘焦点，完整面板 `activate: true` 才能点窗内分区选项条），顶栏整条是拖动把手（位置记进 `Storage` 并在下次打开按窗口所在屏 `visibleBounds` clamp）。

## 2. 视觉体系

主题是自建「墨蓝 + 金」游戏化色板，不再沿用 default blue：浅色为暖纸底（`#f5f2ea`）+ 象牙白卡片 + 墨蓝主操作（`#1f3a5c`）+ 金色强调（`#8a6212`）；深色为墨黑蓝表面（`#0b0e14`）+ 金色主操作（`#d8b16a`）。保留 nsh 的胶囊控件与 Figtree 字体，图表色取较深或较亮的值保证对比度，再补充项目语义 token；`nsh.json` 设置 `appearance: "system"`，浅色/深色都走同一套组件。组件层仍然只使用 `nsh-ui`，不复制控件、不手改单屏颜色。

### 2.1 颜色 token

所有界面颜色都通过 token 类使用，组件层没有裸 hex：

| 语义 | token 示例 | 用途 |
| --- | --- | --- |
| 主色与表面 | `primary` / `background` / `card` / `border` / `muted` | 墨蓝主操作、暖纸页面底、象牙白卡片与暖灰分隔线；深色为墨黑蓝表面、金色主操作 |
| 侧边栏 | `sidebar` / `sidebar-accent` / `sidebar-accent-foreground` | 浅色为米白侧栏 + 浅金选中底；深色为墨黑侧栏 + 深金选中底 |
| 梯度 | `tier-s` … `tier-d` 及 `-soft`、`-border`；徽章专用 `tier-{s..d}-{ring,plate,ink}` | v2 六边形徽章外环、哑光纯色内牌与单字母文字（S 金底深字，A 紫 / B 蓝 / C 绿 / D 灰底白字，字母与内牌对比度均 ≥4.5，无渐变高光与光晕）；`null` 使用中性 `border` / `muted` 与 `—` |
| 总览 Hero | `hero-from` / `hero-to` / `hero-foreground` / `hero-muted` / `hero-accent` / `hero-border` | 总览顶部赛季横幅的墨蓝渐变、暖白标题、金色「当前版本」徽标与描边 |
| 快捷入口 | `chart-1`…`chart-4` / `gold` 图标块 + token 卡片表面 | 数据检索 / 推荐阵容 / 公告 / 我的收藏四张等宽快捷卡，各配一个圆角图标块 |
| 费用 | `cost-1` … `cost-5` | 六边形头像描边；同时在文字里显示“5费”等，不只靠颜色 |
| 名次 | `rank-1` … `rank-8` | 名次分布堆叠比例条与战绩徽章；从绿色到红色，另带排名数字与百分比 |
| 涨跌 | `up` / `down` | 平均排名好于 3.5 / 差于 4.5 的语义色 |
| 星级/金属 | `gold` / `silver` / `bronze` | 主C文字、英雄星级圆点 |
| 棋盘 | `board-light` / `board-dark` / `board-edge` | 4×7 六边形棋盘交替槽位与外框，冷蓝色调 |
| 羁绊图标底 | `trait-tile` / `trait-tile-foreground` | 羁绊图标为白色线稿，始终放在深色图上保证浅色/深色都清晰 |
| 图表 | `chart-1` … `chart-5`（青绿 / 天蓝 / 紫 / 琥珀 / 粉） | 占比刻度与折线图等数据序列，浅色用较深色保证对比度 |

### 2.2 字体与密度

- 字体栈：`Figtree, "Microsoft YaHei UI", "Microsoft YaHei", system-ui, sans-serif`；`font-heading` 与 `font-sans` 同栈，由 `theme.font-heading` 定义。
- 页面标题 `text-2xl` + `font-heading` + `tracking-tight`；eyebrow 为金色 `text-gold`、`text-xs`、`tracking-wider`；区块标题 `text-sm` semibold `tracking-wide`，hint `text-xs` muted；说明与表头 `text-xs`，正文 `text-sm`，指标数字 `text-xl` 或 `text-2xl` 并带 `tabular-nums`。
- 图标统一 Lucide 线性图标，`icon-stroke-width: 1.75`；侧边栏当前项图标用 `text-gold`，非当前项 `text-muted-foreground`。
- 桌面紧凑密度：按钮主要 `sm`，表格表头 `text-xs`，英雄行 `h-14`，卡片内边距 `p-4`。
- 卡片圆角 16px（`rounded-2xl`），控件圆角 10px（`rounded-(--radius)`），头像/图标有小圆角或六边形裁切。

### 2.3 美术资源

- 英雄头像：真实官方 `picture`，六边形 `clip-path`，费用色描边，星级圆点，装备角标；无图时回退首字。
- 羁绊：官方 `trait.js` 真实图标，白色线稿放在深色小方块。
- 装备 / 海克斯：dataj 统计行或官方资料源提供的真实 `picture` / `icon`。
- 所有图片失败时由首字占位，不出现空白块。
- 图片加载加速（`src/data/artwork.ts`）：启动即恢复本地赛季快照并预载赛季资料，用原生 `Image.prefetch`（`Priority::Prefetch` 最低原生优先级，字节进入同一 loader 内存/磁盘缓存）做受控预取：当前页图片走 `high` 队列优先预热，后台全量图标走 `low` 队列；JS 调度并发 3（上限 4）、去重、失败冷却 30 秒、全部异常静默处理。配合赛季快照 `Storage` 持久化（8h TTL）与排行/详情 4 分钟内存缓存（手动刷新 `refetching` 强刷网络），切进子页面时头像 URL 与图片字节已就绪，减少首字占位等待与骨架屏闪动。

### 2.4 窗口标题栏（自绘）

- `nsh.json` 的 `window.titleBar` 与 `<Window titleBar>` 统一设为 `{ style: "hidden", height: 40, controls: "app" }`：系统标题栏与系统窗口按钮都不显示，首帧就是应用自己的 40px 栏，无双层标题栏。
- 标题栏用 `nsh/base` 的 `TitleBar`（拖动、双击最大化/还原、右键窗口菜单由 NSH 原生处理）；左侧 `w-52` 品牌区用 `bg-sidebar` 与侧边栏同色，右侧背景 `bg-background`，底部 `border-b border-border` 分隔内容。
- 品牌区：只放官方金铲铲图标（`assets/jcc-logo.png`，28×28，`object-contain`），不再显示应用名与版本号；只有 32×32 的图标按钮可点击（不是整块 208px 矩形）。悬停时图标缩小到 0.88 并切换为侧边栏开关图形（圆角矩形 + 左侧竖线，颜色用 `border-muted-foreground`，浅/深色都适配）；松开/点击后恢复为金铲铲图标；点击切换侧边栏收起/展开（`LayoutAnimation` 220ms easeInEaseOut），品牌区宽度在 208px 与 56px 间联动。
- 右侧窗口按钮为 `desktop={{ windowControl: "minimize" | "maximize" | "close" }}` 的 View：40×44 点击区，`hover:bg-muted active:bg-muted`，100ms 颜色过渡，`motion-reduce` 关闭；最大化图标为 10×10 方框（最大化时换回 `copy` 图标表示还原），最小化/关闭用 nsh-ui `Icon`（`minus` / `x`）。每个按钮有中文 `accessibilityLabel`。
- 不再在侧边栏顶部重复品牌块；侧边栏从导航分组开始，底部不再有数据源/版本页脚。

## 3. 页面视觉结构

### 总览
- 页头：eyebrow `金铲铲国服 · 当前版本`、标题 `总览`、右侧「更新于 HH:mm」与 ghost「刷新全部」；赛季名移入下方 Hero 横幅，不再在页头重复。
- 赛季 Hero 横幅：墨蓝渐变卡片（`hero-from` → `hero-to`），顶部一条金色高光线（`hero-accent/40`），左侧「赛季概览 / 当前版本」、赛季名、当前最强阵容名与三枚胶囊指标（阵容 / 英雄 / 装备）；右侧放当前最强阵容的 4 个真实英雄六边形头像与「查看强势阵容」按钮；数据未返回时显示占位文字，布局不跳动；区块间距 `gap-6`。
- 4 个快捷入口是四张等宽快捷卡（ghost Button + 卡片边框）：圆角图标块（chart-1/2/gold/chart-3）+ 标题 + 一行说明 + 右侧箭头，收藏数用 `Badge`；保留 `打开数据检索` 等 accessibilityLabel 与 `accessibilityHint`。
- 当前版本强势阵容：`SectionHeader` + “查看全部”；4 张 `CompCard`（2×2 自适应换行）。
- 资料榜单：4 个等宽 Panel（英雄/装备/海克斯/羁绊），每行缩略图 + 名称 + 前四率 + 出场率；右上“全部”进入资料库。
- 最新公告：浅容器内 4 行（日期 + 类型徽章 + 标题 + 箭头），点击进正文。
- 没有底部来源说明。

### 数据检索
- 页头 + 说明；条件 Panel：4 个带标签的 `Combobox`（multiple、可搜索、显示 chips），按窗口宽度换行（最小 220px）；操作行：主按钮“开始检索”（icon=search，无选择时禁用并 loading）、描边“清空条件”、“已选 N 项 · 多条件为「同时满足」”。
- 首次未检索时显示带图标的引导 Panel；检索中显示 `LoadingCards`；失败 `Alert` + 重试；结果先“检索结果”标题 + 一条 `StatStrip`（命中阵容 / 相关对局 / 平均排名 / 前四率 / 登顶率），再是阵容卡片，无结果给 `EmptyHint`。
- 资源：页面统计选项来自 4 个归一化后的统计行（4 个 SSR 统计页，5 分钟模块级缓存；羁绊按 `traitId` 一行，选项 `value` 用该羁绊样本最多档位的 `traitTierId`，检索接口对任意档位 id 返回同一羁绊级结果）；检索请求只在点击后发出。

### 阵容排行
- 顶部：eyebrow + 大标题 + 阵容套数 + 「更新于 HH:mm」；右侧 ghost「刷新」（loading 时显示进度）。
- 工具条：搜索框、梯队 Select（选项标题“A 级阵容”“未定级阵容”避免与卡片徽章文本重名）、排序 Select、卡片/表格 ToggleGroup。
- 卡片：v2 哑光六边形梯度徽章（尖顶六边形 `clipPath`，宽 `size`、高 `1.12×size`，默认宽 44px；外圈 ring 色 + inset 内牌 plate 纯色 + 粗体单字母，无「级」字；`role="image"` + `accessibilityLabel` 保留「S 级」等名称；非交互装饰不单独响应 hover/press，整卡仍是同一个可点击 Button）+ 阵容名 + 样本量 + 大号均排；第二行英雄头像行按固定宽度预算排布：最多 6 个六边形头像（56px，主C、核心优先排序）并挂装备 + 与头像占位同宽同高的 `+N` 虚线占位块（56×65，高度同 hex 的 `1.1547` 比例），预算 `(6 + 1) × 56 + 6 × 6 = 428 ≤ 448`（卡片最小宽 480 减去左右 `p-4` 16px 与描边），人数多于 6 只收进 `+N`，头像行因此永不溢出卡片；第三行羁绊图标（28px）+ 名称 + 前四/登顶/出场率；卡片边框随梯度着色。
- 表格：梯队、阵容、英雄头像、头像下方完整装备图标（每行 3 个，14px）、羁绊图标、均排、前四、登顶、出场、进入详情；整行可点击进入详情。
- 首次加载为卡片轮廓骨架；失败为 destructive Alert + 重试；无结果是 Empty + 清除筛选。
- 卡片最小宽度 480px：1280 宽两列，1024 宽自动单列，避免横向挤压。

### 阵容详情
- 顶部：返回按钮、阵容名 + 梯度、样本场次；右侧“复制阵容码 / 收藏 / 已收藏”按钮（icon=plus / check）。
- 棋盘下方图例为「描边表示费用 · 角标为推荐装备」；名次分布标题 hint 为「第 1–8 名 · 共 N 场」，用一条堆叠比例条 + 下方 4 列紧凑图例（色点 + 名次 + 百分比）；「英雄与装备」hint 为「N 名英雄」。
- 5 个指标卡：均排、前四、登顶、出场、样本。
- 左：4×7 尖头六边形棋盘（奇偶行错位半个格子、六边形凹槽、行号 1–4 垂直居中，随面板宽度自适应格子尺寸）；右：羁绊条、名次分布、阵容码（可选中，面板标题行带复制按钮）。复制按钮不再挂在名次分布标题上。
- 英雄与装备：每名英雄一张小卡，显示头像、费用、星级、主C/副C、装备图标及名称。
- 补充数据分区块：英雄统计表、海克斯推荐、装备排行、阶段构筑、近况趋势；每个区块独立请求、独立显示加载/错误/重试，不阻塞主内容。
- 数据展示统一用「数字 + 条形/徽章」：名次分布为堆叠比例条 + 4 列图例，最近对局为名次徽章条，常见占比为 20 格分段刻度（非进度条），阶段数据为阶段卡，趋势用 NSH Plot 官方图表组件（折线 + 渐变面积 + 坐标轴，轴标签以内缩留白避免溢出，悬停显示日期/前四率/均排）。

### 推荐阵容
- 页头：套数 + 「更新于 HH:mm」+ ghost「刷新」。
- 列表：卡片直接取同一份 lineup JSON 的 `levelMap` 英雄，展示最多 10 个头像 + 装备角标；显示名称、时间、赞、shareCode。
- 详情：页头副标题显示时间与赞，不再放顶部指标卡；右上“复制阵容码 / 收藏 / 已收藏”；阶段 ToggleGroup 只列出有站位的等级（无站位的等级不再出现），切换 4×7 棋盘；阶段 Panel 标题 hint 为「点击切换等级（无站位时为「暂无分阶段站位」）」，棋盘下方只显示「当前 N 级 · M 名英雄」；整组没有站位时显示带图标的紧凑 Empty（不再是大块空白棋盘）；右侧海克斯推荐/可替换（每项为按钮：HoverCard 悬浮说明、点击进入海克斯详情页并返回）、阵容码（面板自带复制按钮，标题不再带「可复制」hint）；下方四张默认折叠的运营攻略卡（前期、节奏、站位与对位、海克斯与装备；标题 + 一行摘要 +「展开」按钮）。
- 海克斯详情页：复用资料库的 `StatsDetail`（大图、说明、强化等级、适用阶段卡、指标条与核心占比刻度）；没有统计数据时回退到官方说明与空指标（显示“—”与“暂无阶段数据”）；返回按钮名称为「返回推荐阵容」。

### AI · Skills
- 页头 + 一句说明；顶部一条提示条（官方图标 + 一句话 +「去 MCP」）；6 张游戏美术卡片（真实英雄头像 / 装备图标 / 海克斯图标 / 羁绊图标 56px + 名称 + 一行说明 + 复制图形），两列自适应换行。
- 鼠标悬浮用 HoverCard 预览完整提示词；点击整张卡片复制提示词并 toast「已复制提示词」；文案不出现数据源、上游版本或署名。

### AI · MCP
- 页头 + 工具数量；顶部面板：官方图标 + `jcc MCP` + 一句话 +「查看配置 / 复制配置」；7 张游戏美术分组卡（阵容 / 统计与检索 / 推荐阵容 / 公告与资料 / 补充排行 / 版本变动 / 系统），每张显示真实图标、分组名、一行说明与工具数量；底部「接入方式」一句话。
- 配置 JSON 放在「查看配置」Dialog 里（等宽 12px、可选中、底部「复制配置」），不再把 15 个工具名平铺成一长串文字。

### 关于
- 页头 + 品牌面板（官方图标、应用名、平台/语言、一句话介绍）+ 版本/构建/界面语言三格指标条；不再放功能一览与使用说明长文。

### 设置
- 页头（eyebrow「更多」+ 标题「设置」）+ 一张 `Panel`，面板内只有一项：`Field` 包「外观」`FieldLabel`、三个选项的 `ToggleGroup`（outline、sm，胶囊分段：跟随系统 / 浅色 / 深色）与一行 `FieldDescription` 说明。
- 选中项即时生效：`src/store.ts` 的 `setAppearance()` 调 NSH `setColorScheme`，选浅色/深色写入 `Storage("appearance")`，选跟随系统清掉该键；启动时 `initAppearance()` 恢复已存偏好，没存过就沿用 `nsh.json` 的 `appearance: "system"`。

### 公告
- 列表：页头说明（条数）+「更新于 HH:mm」+ ghost 刷新、搜索框；整张 Panel 内是按行分隔的列表按钮（不再是每行一张卡片）：日期两行（`YYYY-MM-DD` / `HH:mm`）+ 标题（中黑）+ 右箭头；加载用 `LoadingRows`，失败 `Alert`，无结果 `Empty` + 清空搜索。
- 详情：返回、标题与时间、正文卡片（最大宽度 3xl，段落 `text-sm leading-relaxed`）；加载 Spinner，失败 `Alert` + 重试，无正文给提示。
- 只渲染纯文本，不加载公告 HTML 中的图片。

### 我的收藏
- 页头说明收藏数量；两张 Panel：收藏的阵容（TierBadge + 名称 + 均排/前四/样本 + 查看/取消收藏）与收藏的推荐阵容（名称 + 查看/取消收藏）。
- 空态给出如何收藏的指引，并提供去阵容排行 / 推荐阵容的入口。

### 资料库
- 顶部统一标题 + 真实条数 + 「更新于 HH:mm」+ ghost「刷新」。
- 表头固定、内容由 `List` 虚拟化滚动；行内带英雄头像 / 装备图标 / 海克斯图标 / 羁绊图标，以及“推荐装备/推荐英雄”图片列。
- 行身份：一行 = 一个实体（`statsRowKey`：`hero-<heroId>` / `equip-<equipId>` / `hex-<hexId>` / `trait-<traitId>`）。数据源的羁绊行是「羁绊 × 激活档位」，在 `fetchStats` 出口按 `traitId` 合并成一羁绊一行（样本求和、均排/前四/登顶按样本加权、出场率相加，`tiers` 留档位明细，`traitTierId` 留样本最多档位作检索代表 id）；英雄同名不同 id 是不同棋子不合并；装备 / 海克斯按 id 唯一。羁绊行副标题显示官方激活门槛（`激活 3 / 5 / 7 …`，来自官方 `trait.js` 的 `numList`，取不到时不显示），与英雄行的「N 费」同一行位。
- 搜索 + 均排/前四/登顶/出场/样本排序；首次加载为骨架，错误给重试，空结果给清除搜索。
- 表格收在一张 Panel 内：表头与行共用列宽，整行可点进入详情；行 hover 有底色，表头不再悬空。工具栏（搜索 + 排序）放在独立的圆角表面里。
- 装备 / 海克斯 / 羁绊行：鼠标悬浮图片时，`HoverCard` 锚定在图片右侧（`placement="right"`、`align="start"`）弹出（大图、一句说明、均排/前四/出场），不遮挡图片本身；整行点击进入详情。
- 详情页（第六轮重做）：顶部 `DetailHero` 封面带（`hero-from` → `hero-to` 渐变、`border-hero-border`、顶部金线，返回按钮在 hero 内左上：`bg-hero-foreground` 浅色圆底 + `iconClass="text-hero-from"` 深色箭头，`hover:bg-hero-foreground/85 active:bg-hero-foreground/70`，浅色与深色主题下都清晰可见）；左侧官方图标 96px + 品类色环（装备 `chart-4` / 海克斯 `chart-3` / 羁绊 `chart-2`），标题 `text-2xl font-heading text-hero-foreground`，副信息为 `bg-hero-accent/20` 小胶囊（装备=类型、海克斯=强化等级、羁绊=激活档位数量）；右侧装备/海克斯放大号半透明同图标水印（220px，opacity 0.15），羁绊放所属英雄头像行（`HeroPortrait` 48px、最多 8 个、可访问名为英雄名），不再有「所属英雄」Panel。
- 详情页正文：描述卡每句一段（`text-[15px] leading-6`，`max-w-2xl`），羁绊把官方重复串「当前客串：当前客串：K/DA…」解析成去重 picks，渲染成一行小胶囊 chip；`StatStrip` 五项（前四率 / 登顶率 / 出场率数值下带细进度条，`meter` 字段可选）；删除与指标条重复的「核心占比」Panel。
- 详情页布局：装备 = 两列（左「合成路径」仅在有配方、右「推荐英雄」仅在有英雄）；海克斯 = 「推荐英雄」铺满整行（`StatsDetail` 的 `HexHeroes`：`SectionHeader` 只有标题「推荐英雄」、无 hint，自带的精简网格 `HexHeroGrid` 只渲染头像（60px）与名称（`w-24` 列宽居中、`gap-3`），不显示样本数与阵容套数，最多 8 名；数据来自 dataj `/api/web/stats/hex/{hexId}/comps`，按阵容 `sampleCount` 加权，资源未就绪或接口失败时整块不渲染，不阻塞指标条 / 适用阶段 / 视频）→「适用阶段」铺满整行（每个阶段一张小卡：阶段名 + 大前四率 + 细条 + 样本，无阶段数据时只有标题与一行提示）；羁绊 = 「激活档位」铺满整行（每档只放官方档位六边形 35×40 + 压在图上的门槛数字，`text-sm` 字重 600，青铜/白银/黄金用 `text-hero-foreground`、棱彩用 `text-hero-from`；每档右侧一列 `w-20` 右对齐：该档均排（`text-sm` 600）+ `样本 N`（`text-xs` muted），数据源没有该档行时显示「暂无数据」，整列只在行的 `tiers` 有数据时出现；不再每行重复羁绊图、不再自绘档位色环；单档且文案与主描述相同时不重复显示说明）；任意 Panel 无数据就整块不渲染。
- 视频讲解：放在详情内容最下方（页头不再放「看视频」）；`VideoSection` 按条目名检索 B 站视频，采用缩略图卡片网格（2/3 列自适应），卡片保留 16:9 封面、播放图标、时长、标题、作者与播放量，标题区显示「视频讲解 + N 个视频 · 点击播放」；点击卡片后在 Dialog 内用 NSH `Video` 直接播放，Dialog 内不再显示标题/作者等文字，只保留视频和关闭按钮（`resolveVideoPlayback` 通过 view + playurl 解析 720p 直链；首次检索先用 `finger/spi` 取游客 cookie），播放失败提供「在浏览器打开」。检索失败可重试；加载完成且无结果时整块（含标题）不渲染。检索结果先过硬门禁：纯云顶/端游/PBE/测试服或标题同时含金铲铲与云顶的拒；当前赛季起始日前的旧视频拒；旧赛季主题名拒；标题不含条目名（短名还需类别词）或含阵容/上分/运营等类标题的拒；付费/过短过长视频拒。`nsh.json` 的 network hosts 放开 `api.bilibili.com`、`*.hdslb.com` 与视频 CDN（`*.bilivideo.com` 等）。
- 视频讲解区在加载完成、无错误、无结果时整块（含标题）不渲染，不再显示「暂无相关视频」空卡；加载骨架与失败重试保留。
- 返回按钮的可访问名称为「返回装备列表 / 返回海克斯列表 / 返回羁绊列表」。

### 我的数据
- 侧边栏底部按钮：未登录「登录」→ 个人页二维码登录卡；登录后显示角色名或「我的数据」。
- 登录卡：扫码后显示 224px 二维码图、状态提示（扫码中/已扫码/正在登录/已过期）以及「刷新二维码 / 取消」；二维码来自登录接口返回的 JPEG base64，不打开浏览器。
- 未识别角色时进入「绑定角色」：搜索框 + 结果列表（用户头像/名称/ID/描述）；选择后自动加载个人数据。
- 个人页：顶部资料卡（头像、昵称、区服、等级、段位、段位图、成就图标）；指标卡（总场次/吃鸡/前四/前四率/吃鸡率）；名次分布名次卡、最近 24 局名次徽章条、常用英雄头像网格 + 出场次数、占比刻度；最近 10 局（名次、时间、模式、英雄头像、胜点变化）。
- 个人页只读；顶部提供「刷新 / 更换角色 / 退出登录」，错误态给重试与退出登录。

### 装备速查
- 页头「装备速查」+ 眉题「工具」；主体是左右两栏（根 `flex-row gap-4`，整页不纵向滚动）：**左栏固定宽**＝圆角面板里的 10×10 合成矩阵（基础装备官方图标做第一行与第一列，交叉格是能合成的成品官方图标，没有成品的格留空，对角线是同件合成，格间距 4px）＋紧贴其下的等宽结果条；**右栏 `flex-1 min-w-0`**＝分类 Tabs、搜索框、装备卡片栅格（卡片区自己的 `Scroll`，内部纵向滚动）。
- 格子尺寸由内容区可用宽高同时算（`layout.ts`：`min(按高度算, 按宽度算)`，右栏预留 320px，格间距 4px，结果条 88px，夹在 32–56px；`onLayout` 量一次，无动画）：默认窗口 44–48px、一屏看完 11 行；窗口最小宽（内容区 768×520）降到 33px 仍两栏放得下；宽窗按上限 56px，左栏 `justify-between` 让结果条贴栏底、与右栏卡片区底边齐平。栏间距与左栏块间距由 `COLUMN_GAP` / `BLOCK_GAP` 常量驱动（`style`），类名不再另写一份。格内成品图标 `size - 8`，格子是 `role="button"`，`accessibilityLabel` 为「<散件A>加<散件B>合成<成品>」。
- 交互态只两种：悬浮 `hover:border-gold/40 hover:bg-muted/40` + HoverCard（成品图标 + 名称，锚在右侧）；选中 `border-gold bg-gold/10`。分类 Tabs 用 `TabsList overflow="scroll"`，一排放不下时横向滚动（计数始终可见，真实赛季 9 类不被收进菜单）；卡片栅格按可用宽度算 2–4 列等宽（`MIN_CARD 132`＋`GAP 10`，图标 48px），卡片悬浮 `hover:border-gold/50 hover:bg-muted/40`。
- 结果条固定 88px 高（避免选中时矩阵跳动）宽与左栏等宽：未选中不显示任何文案，选中后横排「散件 40px + 散件 40px = 成品 56px + 名称」，成品是 ghost 按钮（「查看<成品名>」），点开装备详情弹窗。
- 加载为两栏骨架（左列矩阵面板占位 + 88px 结果条占位，右列 Tabs / 搜索 / 6 张卡片占位，左列宽度按 `layout.ts` 的 `matrixWidth` 现算），骨架与真实两栏同结构、加载完不跳版；失败给 destructive Alert + 重试；未选中/失败都不出现空态文案。

### 悬浮窗
- 页头「悬浮窗」+ 眉题「工具」；下面控制条 `Panel`（`overlay-controls`，`flex-col`，高度固定不随样式变）竖分三层，行间用 `border-t` 分隔，行内左右内边距一律 16px、与面板共享一条左基线：
  1. **主操作行**（`overlay-main-row`，`p-4`，`justify-between`）= 左 官方 logo 32px +「对局悬浮窗」（`min-w-0 flex-1` 可截断），右 `开启悬浮窗 / 关闭悬浮窗` 主按钮（`flex-none`，默认 md 档）；
  2. **选项行**（`overlay-options-row`，`px-4 py-3`，`flex-wrap items-end gap-x-6`）= 三组带 `text-xs` 次要色小标题的 `flex-none flex-col` 控件组横排对齐底部：「样式」`ToggleGroup`（紧凑条 / 完整面板，`overlay-group-style`）、「阵容来源」`ToggleGroup`（强势阵容 / 我的收藏，`overlay-group-source`）、「切换阵容」（上一套 / 下一套 outline `sm` 按钮，少于 2 套禁用 + 等宽数字小字「第 N / 共 M 套」，`overlay-group-switch`）；三组控件都是 nsh-ui `sm` 档同一高度（实测等高），小标题到控件间距 8px、组间距 24px；整组 `flex-none`，窄到放不下时整组换行（不拆散标签与控件）；
  3. **快捷键行**（`overlay-hotkeys-row`，`px-4 py-3`，`justify-between`）= 左 两块键帽提示（`overlay-hotkey-toggle`「显示/隐藏」+ `KbdGroup` `Ctrl + Shift + O`、`overlay-hotkey-next`「下一套」+ `KbdGroup` `Ctrl + Shift + I`，`KbdGroup` 与提示整体 `flex-none`，键帽永不单独掉行），右侧状态文案（`悬浮窗不可用` / `热键被占用`，正常状态不渲染）。
- 页面**没有「预览」**：不渲染 `OverlayContent` 的副本（用户原话「我不需要界面的预览」）。控制条下方是 `Scroll`（`flex-1`，区域内部滚动、页面不整体滚），里面铺满整行的阵容卡片等宽栅格：`display: grid` + `repeat(auto-fill, minmax(300px, 1fr))` + `gap: 12`（1280 宽 3 列、1024 宽 2 列、1600 宽以上 4–5 列，列宽一律等分）；卡片 = 阵容名一行截断 + 官方头像 **48px**（六边形内可见图像 44px）的 5 列 × 2 行固定 `grid`（`repeat(5, 48px)` + 行内 `justify-content: space-between`，5 个头像间距一致、格子不再各自留内边距，列间距 4px，行高 55px、总高 `CARD_HERO_HEIGHT` 114），最多 10 人（10 人两行 5+5、9 人 5+4，换行不留空列）+ 底部四统计一行（均排 / 前四 / 登顶 / 登场，标签 `text-[11px]` 次要色、值 `text-xs` 金色等宽数字，取卡片自己那份 `/comp/{id}` 详情，任一字段缺失就不放这一格、四格全无则整行不渲染）；卡片等宽等高、头像恒在自己的格内、不溢出卡片也不被窗口右缘裁掉；当前套金边 `border-gold bg-gold/10` 并带 `selected`，点击切换套数。加载中 `Spinner`、空态 `EmptyHint`（「还没有收藏阵容」/「暂无阵容」）由页面自己给；`overlayCount` 与索引 clamp 也由页面写入（没有预览后这两个值不再来自窗内 `OverlayContent`）。
- 悬浮窗内容（只渲染在悬浮窗窗口与测试宿主里）：`rounded-2xl border border-border bg-card p-3` 根卡片（不撑高，`onLayout` 把自身高度回报 `overlay.ts`，`selectable={false}` 不参与文字选中）→ 顶栏（整条是拖动把手：`desktop={{ windowDrag: true }}`，只在渲染于悬浮窗自身窗口时为真；紧凑条是官方 logo 20px、完整面板换成 `TierBadge` 20px，后接阵容名一行截断；完整面板再加「N 人成型」（battle-builds 最大 `peopleNum`）与 ≤4 个 20px 羁绊小图标（四统计已移出顶栏，改放核心横带右侧，见下面完整面板那条）；末尾是当前套数小圆点，当前项 `bg-gold`、其余 `bg-muted`，套数 1 或超过 8 时不显示圆点）→ 英雄行（`w-11` 格 + 官方头像 42px + 下方 `justify-center` 的最多 3 件装备官方图标 12px，`flex-wrap` + 格间距 4px，装备恒在自己英雄的格宽内，10 人也单行不溢出；完整面板把它提到分区选项条上方作「核心行」（`overlay-heroes`，所有分区共用、`border-b` 收尾），在头像与装备之间多一行 11px 截断名字，紧凑条不写名字）→ 羁绊行（`border-t`，官方羁绊图标 26px + 激活数 + 各档阈值刻度，只有达到至少一档的羁绊才出现，单档且门槛为 1 的独有羁绊不显示）。
- 两种样式（`overlayStyle`，默认紧凑条；页面控制条选项行「样式」`ToggleGroup` 即时切换，`Storage("golden-cc.overlay-style")`）：**紧凑条**（宽 520）= 顶栏 → 英雄行 → 羁绊行；**完整面板**（宽 780，照 MetaTFT 阵容详情的信息层级）= 标题行（`TierBadge` + 阵容名 +「N 人成型」+ ≤4 个 20px 羁绊小图标 + 圆点，`overlay-drag`）→ 核心横带（`overlay-core`，与标题行分两行；不再加分隔线，唯一分隔线在选项条下方）：左 = 核心行（`overlay-heroes`，40px 六边形头像 + 11px 名字 + 12px 装备，所有分区共用，最多 10 人单行不换行不裁切），右 = 四统计（`overlay-core-stats`，`StatCell` 一行：标签 `text-xs` 次要色 + 值 `text-sm` 金色等宽数字，字段缺失就不放这一格，整格右对齐到卡片内边距）→ 分区选项条（`overlay-tabs`，`border-b`，当前项 `rounded-lg bg-muted` 底块 + `text-foreground` 加粗，未选 `text-muted-foreground`，速览 / 装备 / 英雄 / 变阵 / 条件，某分区没有数据就不显示这个 tab；当前分区在数据缺失或切套后不可用时 `overlayTab` 归位到「速览」，切回有该分区的套不会自己跳回去）→ 当前分区内容：速览 = 双栏（`flex-row`，左栏定宽 348 `overlay-quick-left`、右栏 `flex-1 min-w-0` `overlay-quick-right` 约 394，栏间距 16、块间距 8）：左栏＝变阵（`/comp/{id}/battle-builds` 每组一条无边框无底色的两行条目、条目间距 12：行 1 固定两端对齐——左「N 人成型」（`overlay-quick-build-people`）、右对齐次要色「样本 X · 胜率 Y%」（`overlay-quick-build-meta`，`winRate` 为 null 时只显示样本、`sampleCount` 为 null 时只显示胜率，都缺就整段空白、不写「—」也不写均排）；行 2 = 该组最佳 build 的最多 10 个英雄 28px 头像单行不换行（10 人 = 316 ≤ 348，超出 10 个时行尾补次要色 `+N` 小字，也不换行）；无数据整块不渲染）和制胜条件（`border-t` 分隔，小标题「制胜条件」+ 副标题「条件强化与关键羁绊」，内容是固定 3 列等宽小卡片网格、卡片 `rounded-lg border border-border bg-background` 且同高（`QUICK_WIN_CARD_HEIGHT` 40，两行同列同宽等高）：条件 hex（`conditions` 里 `type: "hex"`）用 26px `GameIcon` + 名字，激活羁绊用 26px `TraitIcon` + 激活数（金色）+ 名字小字，两者都空则整块不渲染）；右栏＝4×7 `Board`（`interactive={false}`，随右栏宽度自适应当到约 45px 格子，不再铺满整窗）+ 棋盘下 `overlay-quick-lower` 是 2 列等宽 `grid`（两块等高、标题 / 副标题 / 内容起始 y 三线对齐）：装备优先级（小标题 + 副标题「优先给主C的散件」+ 图标网格每行 5 个，32px 基础装备官方图标、`×N` 散件计数前景色小字排在图标上方独立一行（12px 行高、`tabular-nums`，标签宽度跟列宽 `truncate`，不压图标不溢列）、不带名字；数据只取阵容详情 `equips` 那 9 件，用官方赛季 `season.equips[equipId]` 的 `synthesis1 / synthesis2` 拆成两件基础装备计数，`synthesis*` 缺或为 `"0"` 的跳过，次数降序、同次数按基础装备 id 升序，全拆不出整块不渲染，最多 10 项）与主C单位（小标题 + 副标题「终局装备持有者」+ 等宽卡片网格最多 2 列：`isCarry` / `isSubCarry` 首领卡带「主C」（金色）/「副C」（次要色）小标，头像 44px + 名字 + 3 件装备 16px，两者都没有整块不渲染）；棋盘与 `overlay-quick-lower` 之间是 **Leveling** 块（居中标题「Leveling: Fast 10」+ 副标题「Try to reach Lvl 10 as soon as possible.」+ 8 列等宽（`Lvl 2 … Lvl 9`）：等级次要色 + 回合（`1-3 / 1-4 / 2-1 / 2-5 / 3-2 / 3-5 / 4-2 / 5-1`）+ 金色圆点金币标记与数字，金币 = 公开升级经验表累计到该级（1 金币 = 1 经验：2 / 8 / 18 / 32 / 52 / 88 / 136，`Lvl 2` 累计 0 不显示；节奏表是通用 Fast 10 常量、金币是经验表累计值，不是平台私有经济建议）；装备 = `/comp/{id}/equips` 按 `sampleCount` 降序前 8（跳过「基础装备 / 转职纹章」，全被跳过时回退为全列）的图标 + 出场占比整数百分比（`playRate`，缺失留空）+ 名字，加 Carry 英雄（`isCarry / isSubCarry`）头像 + 名字 + 装备；英雄 = `comp.heroes` 每行的头像 + 名字 + `starBreakdown` 星级均排 + `equipCountBreakdown` 最常见的装备件数；变阵 = `/comp/{id}/battle-builds` 按 `peopleNum` 取前 4 组，每组迷你棋盘 + 胜率 + N 场（`avgPlacement` 这类 null 字段不显示、不写「暂无」）；条件 = `conditions` 里的海克斯图标行 + `placementDistribution` 名次分布条。数据源没有升级节奏 / 经济 / 前期过渡阵容，速览不伪造这三块。完整面板比紧凑条多拉 equips / heroes / battle-builds 三份，且只在完整面板样式下才拉；两样式共用同一批子组件与同一次详情请求，切换不重新请求、不跳套，窗高随新内容重新 `onLayout` 回报。
- 紧凑条窗内没有任何可点控件（完整面板窗内的分区选项条可点，见本轮记录）；切换阵容走页面按钮或 `Ctrl+Shift+I`，显示/隐藏走 `Ctrl+Shift+O`。窗口属性组合：`movable: true`、`maximizable: false`、`minimizable: false`、`resizable: false`、`focusable: true`、`pointerEvents: "auto"`，`activate` 随样式切换（紧凑条 `false` 不抢游戏焦点、完整面板 `true` 才能收到窗内按压，切样式用 `WindowRef.set` 同步；悬浮窗当前不可见时只记样式、不动窗口属性，等 `showOverlay` 时再套，页面切样式不会把隐藏的窗弹出来抢焦点）。位置记忆：`boundsChange` 与隐藏/关闭时把 origin 写 `Storage("golden-cc.overlay-origin")`，下次打开用它作 `defaultPosition`；clamp 用窗口 origin 命中的那块屏的 `visibleBounds`（命中不到才退回主屏），`restoreOrigin` 走同一个 `clampOrigin`，样式切换不动位置、只按新宽高拉回屏内。
- 空态与加载都在固定 `h-28` 的内容区居中显示：加载为 `Spinner`，收藏为空显示「还没有收藏阵容」，强势无数据显示「暂无阵容」，阵容详情请求失败显示「加载失败」。

## 4. 组件

### 应用自己的组合层（`src/ui/`）
- `Panel` / `SectionHeader`：所有卡片统一圆角、边框、内边距和标题行。
- `PageHeader`：标题、eyebrow、副标题、右侧操作。
- `MetricTile`：指标标签 + 数值 + 趋势色。
- `StatStrip`：一组指标共用一张表面，内部用分隔线分列（也支持 `plain` 嵌入已有面板）；全应用统一用它替代“卡片里再放一排小卡片”。
- `EmptyHint`：区块内小型空态。
- `LoadingCards` / `LoadingRows`：列表和表格的骨架。
- `PageEnter`：页面根容器，挂载时用 `createMotion({ enter: { ...motions.fadeIn, duration: 180 } })` 淡入；不改变布局，系统要求减少动态效果时直接到位。

### 领域组件（`src/components/`）
- `AppTitleBar`：自绘窗口标题栏（`TitleBar` + 品牌区 + `windowControl` 按钮）。
- `HeroPortrait`：六边形头像 + 费用描边 + 星级点 + 装备角标 + 首字回退。
- `Board`：4×7 棋盘，row 1 显示在最上、row 4 在最下；真实 `row,col` 站位。
- `TierBadge`、`TraitIcon`、`ItemIcon`、`GameIcon`。
- `overlay/OverlayContent`：悬浮窗内容（顶栏拖动把手 + `OverlayStrip` / `OverlayPanel` 两种布局，共用 `HeroRow` / `TraitRow` / `HeroCell` / `TraitCell`），只在悬浮窗窗口与测试宿主 `OverlayContentHarness` 里渲染，量高回报窗口尺寸；窗口、样式与位置记忆在 `src/overlay.ts`（`startOverlay / stopOverlay / toggleOverlay / nextComp / prevComp / registerHotkeys / setOverlayStyle` 与一组 signal）。
- `equipQuick/EquipMatrix`（合成矩阵）、`EquipResult`（等式结果条）、`EquipFilters`（分类 Tabs + 搜索）、`EquipCardGrid`（装备卡片栅格）、`EquipArt`（官方装备图）、`matrix.ts`（合成对索引）、`catalog.ts`（type 分类与过滤）。
- `DistributionBars`、`TrendBars`、`RateBars`（装备/海克斯/羁绊指标条）。
- `DetailHero`（装备/海克斯/羁绊详情封面带：渐变色带 + 品类色环 + 副信息胶囊 + 右侧英雄头像或水印）、`StatsPreview`（资料库 HoverCard 内容）、`StatsDetail`（装备/海克斯/羁绊详情）。
- `HexPreview`（推荐阵容详情里海克斯 HoverCard 的内容，定义在 `OfficialLineupDetail.tsx`）。
- `CompCard`、`CompTableRow`。
- `DetailSections` / `DetailExtra`：`/heroes`、`/hexes`、`/equips`、`/battle-builds`、`/trend` 区块。
- `Sidebar`：分组、当前页高亮与底部登录/我的数据入口；无数据源/版本页脚。

### 直接使用 nsh-ui
`Button`、`Input`、`Combobox`、`Select`、`ToggleGroup`、`Table`、`Alert`、`Empty`、`Skeleton`、`Spinner`、`Tooltip`、`HoverCard`、`Toaster`、`toast()`、`Icon`；通过 `setTranslator` 把库内建文案翻成中文。

## 5. 状态与无障碍

- 每个页面/区块都有：首次加载骨架/Spinner、错误 Alert + 重试、空态、正常内容。
- 卡片整卡是语义 `Button`，`accessibilityLabel` 为“查看<阵容名>”；详情返回、复制阵容码、收藏/取消收藏等按钮都有中文名称。
- 资料库表头、Select、Combobox、ToggleGroup、搜索框都有明确标签；Combobox 选项按样本量倒序、同名去重。
- 羁绊图标带 Tooltip；棋盘头像 hover 显示英雄名 / 费用 / 主C；按钮和 ToggleGroup 使用 nsh-ui 自带的焦点与键盘行为。
- 资料库装备 / 海克斯 / 羁绊行是语义 Button（“查看<名称>”），悬浮预览只是补充，详情页可通过键盘与点击进入；详情返回按钮名称为「返回装备/海克斯/羁绊列表」。
- 侧边栏底部入口名称为「登录 / 我的数据」；二维码登录状态、绑定搜索、个人页刷新/更换角色/退出登录均为有名称的语义控件；图表同时显示文字与数值，不只靠颜色。
- 颜色不单独表意：梯度、名次、费用均有文字/数值辅助。
- 不展示原始英文 API 字段、数据源/来源/上游版本标注；错误提示不暴露上游地址与原始报错。
- 窗口按钮有 `accessibilityLabel`（最小化 / 最大化或还原窗口 / 关闭窗口）；标题栏可拖动、双击最大化，系统标题栏隐藏后仍保留 NSH 的缩放边框、阴影与圆角。
- 设置页外观分段控件为 `ToggleGroup`（`accessibilityLabel` 为「外观」），三项名称分别为「跟随系统 / 浅色 / 深色」，键盘方向键与选中态由 nsh-ui 提供；说明文字挂在 `Field` 上，读屏在每项名称后读出。

## 6. 动效清单（Motion inventory）

| 变化 | 使用的工具 | 时长/缓动 | 减少动态效果 |
| --- | --- | --- | --- |
| 页面进入 | 每个页面挂载时 `createMotion({ enter: { ...motions.fadeIn, duration: 180 } })`，作用于页面根容器透明度；不跨页面滑动 | 180ms，ease-out（库预设） | `createMotion` 默认遵守 reduced motion，直接到位 |
| 侧边栏当前项 | nsh-ui Button 的 selected 状态 | 按库内置过渡 | 由 nsh-ui 关闭 |
| 标题栏左上角图标 hover | 图标缩放到 0.88，金铲铲图标与侧边栏开关图形交叉淡入淡出（`transition-transform` + `transition-opacity`，150ms ease-out） | 150ms，ease-out | `motion-safe:` 关闭过渡，状态即时切换 |
| 标题栏左上角图标按下 / 松开 | 按压缩放到 0.80（`group-active`），松开后恢复金铲铲图标与 1.0 缩放 | 150ms，ease-out | 即时 |
| 侧边栏收起 / 展开 | `LayoutAnimation.configureNext(LayoutAnimation.create(220, "easeInEaseOut"))`；品牌区宽度 208↔56、侧边栏宽度 208↔0、内容区同步伸缩 | 220ms，easeInEaseOut | `reduceMotion()` 时不调用 LayoutAnimation，即时切换 |
| 标题栏窗口按钮 hover / active | `transition-colors duration-100` + `hover:bg-muted active:bg-muted` | 100ms，默认缓动 | `motion-reduce:transition-none` |
| 最大化 ↔ 还原图标切换 | 条件渲染（方框 / copy 图标），无动画 | 即时 | 同 |
| 卡片 hover | `transition-colors` 背景 wash + 金色边框（`hover:border-gold/50 hover:bg-muted/60`，150ms，ease-out） | 150ms，ease-out | `motion-reduce:transition-none` |
| 卡片按下 | nsh-ui 按压缩放 + `active:opacity-90` | 按库内置 | 按库内置关闭 |
| 总览 Hero 横幅 | 赛季/阵容数据到达后文字、胶囊指标与头像条件渲染；无入场动画 | 无（数据区避免跳动） | 同 |
| 梯度 S 徽章 | 金属金渐变与高光为静态样式；无状态切换动画 | 无 | 同 |
| 快捷入口 / 公告行 / 列表行 hover | 快捷入口用 nsh-ui Button 自带 hover wash / 按压缩放；公告与列表行用 `hover:bg-muted/30` 颜色变化 | 按库内置 / 150ms（行） | 按库内置关闭 / `motion-reduce:transition-none` |
| 棋盘布局随窗口宽度变化 | `onLayout` 量宽后按六边形几何重算格子尺寸，条件渲染无动画 | 即时（避免拖动窗口时抖动） | 同 |
| 资料库详情英雄网格 | 数据到达后条件渲染；无逐项入场动画 | 无（数据阅读区） | 同 |
| 资料库详情 hero 封面带 | 数据到达后条件渲染（标题胶囊、英雄头像行、水印）；无入场动画 | 无（数据阅读区） | 同 |
| 视频讲解 Dialog | nsh-ui Dialog 原生打开/关闭；点击卡片后加载视频直链并用原生 `Video` 播放 | 按库内置 | 按库内置关闭 |
| Combobox 弹层打开/关闭、选择 chip | nsh-ui Combobox 原生弹层动效 | 按库内置 | 按库内置关闭 |
| Select 弹层打开/关闭 | nsh-ui Select 原生弹层动效 | 按库内置 | 按库内置关闭 |
| ToggleGroup / Tabs 外观切换 | nsh-ui 原生状态 | 按库内置 | 按库内置关闭 |
| 复制 / 收藏成功/失败 | nsh-ui Toast 滑入/淡出 | 按库内置 | 按库内置关闭 |
| 骨架加载 | nsh-ui Skeleton 脉动；Spinner 旋转 | 按库内置 | 骨架遵循减少动态；Spinner 仍转（表示进行中） |
| 名次分布/趋势更新 | 不添加动画：数据阅读区，横条宽度随数据即时更新 | 无 | 同 |
| 指标条细进度条 / 阶段卡细条 | 不添加动画：宽度随数据即时更新 | 无 | 同 |
| 资料库图片悬浮预览 | nsh-ui HoverCard 原生动效（180ms 打开、120ms 关闭），从图片右侧弹出 | 按库内置 | 按库内置关闭 |
| 推荐阵容海克斯条目 hover / 按下 | Button 的 hover wash（`transition-colors duration-150`）+ `active:opacity-90`；HoverCard 原生动效（180ms 打开、120ms 关闭），从条目左侧弹出 | 150ms，ease-out；HoverCard 按库内置 | `motion-reduce:transition-none`；HoverCard 按库内置关闭 |
| 海克斯推荐 → 海克斯详情 → 返回 | 页面切换即时；详情加载为 Spinner 旋转；返回后恢复推荐阵容详情（重新取缓存数据） | 无跨页动画 | 同 |
| Skills / MCP / 关于 页面切换 | 即时切换，无跨页滑动 | 无动画 | 同 |
| 版本变动页面切换 / 筛选 | 页面进入 `PageEnter` 淡入 180ms；筛选结果即时刷新；类别与增强/削弱 Select 弹层按库内置 | 180ms / 按库内置 | `PageEnter` 与 Select 按库内置关闭 |
| 复制提示词 / 复制 MCP 配置 | nsh-ui 按钮按压缩放 + Toast 滑入/淡出 | 按库内置 | 按库内置关闭 |
| MCP「查看配置」Dialog | nsh-ui Dialog 原生打开/关闭动效 | 按库内置 | 按库内置关闭 |
| AI Skills 卡片 hover | 卡片背景 wash（150ms）+ HoverCard 原生动效（180ms 打开、120ms 关闭），从卡片下方弹出 | 150ms / 按库内置 | `motion-reduce:transition-none`；HoverCard 按库内置关闭 |
| 扫码登录阶段与个人页加载 | 条件渲染二维码/状态文本；个人页切换显示 Spinner | 即时/按库内置 | 同 |
| 主题切换 | token 值即时切换（标题栏、侧边栏、窗口按钮一并跟随）；设置页三个选项用 nsh-ui `ToggleGroup` 自带选中态与按压缩放 | 无额外动画 / 按库内置 | 同 / 按库内置关闭 |
| 设置页进入 | 同其他页面，`PageEnter` 淡入 180ms | 180ms，ease-out | `PageEnter` 按库内置关闭 |
| 装备速查矩阵格 hover / 选中 | 格背景与金边用 `transition-colors duration-150`（`hover:border-gold/40 hover:bg-muted/40`、选中 `border-gold bg-gold/10`）；HoverCard 原生动效（140ms 打开、80ms 关闭），从格右侧弹出 | 150ms，默认缓动 / 按库内置 | `motion-reduce:transition-none`；HoverCard 按库内置关闭 |
| 装备速查等式结果区 | 选中格后结果区条件渲染，无入场动画；结果区固定 88px 高，不因选中而变化 | 无（避免矩阵跳动） | 同 |
| 悬浮窗页面换阵容 / 开关按钮 | `Button` 按压与 hover wash 由 nsh-ui 提供；阵容切换即时更新预览，内容条件渲染无入场动画 | 按库内置 | 按库内置关闭 |
| 悬浮窗打开 / 显示 / 隐藏 | 复用已开的 `WindowRef`：`show()` / `hide()` 由 NSH 原生窗口处理；首次 `Window.open` 一次建窗；窗内内容是纯展示，无动画 | 按系统窗口行为 | 同 |
| 悬浮窗小圆点切换 | 条件色的 class 变化，无过渡（极小元素，避免闪烁） | 无 | 同 |
| 悬浮窗切换紧凑条 / 完整面板 | 内容条件渲染，无入场动画；窗高由 `onLayout → setBounds` 跟上新内容（避免切换时窗先跳高再回落） | 无 | 同 |

## 7. Finishing / Design review（本轮核对）

**已验证（截图 + 测试）**
- 界面清理：侧边栏底部页脚已移除；导航为「推荐阵容 / 公告」；页头、卡片、详情、错误提示不再出现来源、版本或署名类字样（错误提示统一为简短网络提示）。阵容详情页头新增「复制阵容码」，阵容码面板内也有「复制」按钮，两处均写入剪贴板。左侧底部有「登录 / 我的数据」入口。
- 浅色/深色：阵容排行、阵容详情、英雄/装备/海克斯/羁绊资料库、装备悬浮预览、装备/海克斯/羁绊详情、推荐阵容、推荐阵容详情、总览、数据检索、公告、登录页、我的数据（桩数据）。
- 资料库新交互：`HoverCard` 预览（大图 + 说明 + 均排/前四/出场）在浅/深截图确认（`stats-equip-hover-{light,dark}.png`）；真实网络下装备/海克斯/羁绊三个详情均进入并返回，返回按钮名称分别为「返回装备列表 / 返回海克斯列表 / 返回羁绊列表」。
- 第二轮打磨：悬浮预览改为锚定图片右侧、内容宽度自适应卡片（不再溢出边框）；指标统一为 `StatStrip`；卡片圆角 16px、去掉重复的“查看详情/查看阶段站位”底行、资讯列表改为单卡分组行；装备/海克斯/羁绊详情页头补图标、核心指标独立成条、栏目用分隔线。
- 羁绊档位修复：从官方 `desc2` 的档位标记（`（3）…（5）…`）按门槛拆出每一档文字，`realDesc` 只作兜底；K/DA 这类把全部档位写在同一段的条目现在每一档都有说明（测试夹具覆盖 3/5/7 三档）。
- 我的数据：登录页与个人页浅/深截图（桩数据）确认指标卡、名次分布名次卡、最近对局徽章条、常用英雄头像网格、占比刻度、近期对局列表；绑定搜索与未识别角色路径由测试覆盖。
- 自绘标题栏：light/dark 截图确认顶部为 40px 应用标题栏（左侧侧边栏同色品牌区、右侧三个窗口按钮），无双层标题栏；窗口按钮 hover 颜色、最大化图标切换由条件渲染实现。
- 1024 宽：阵容排行、阵容详情、英雄资料库、推荐阵容、推荐阵容详情（沿用上一轮专项；新页面为自适应 wrap 布局，检索条件/榜单/快捷入口在窄宽换行）。
- 资料库 110 / 139 / 299 / 97 行；推荐阵容 49 套；阵容 35 套；公告 620 条；个人页显示最近 35 局。
- `App.test.tsx` 12 条通过：卡片/表格、搜索空态、梯队筛选、排序、错误重试、复制阵容码、阶段切换；总览、数据检索、公告、收藏；资料库悬浮预览与详情（装备/海克斯/羁绊）；登录（扫码桩 → 图表 → 退出）与未自动识别角色的搜索绑定；含“界面无来源/版本标注与无署名类字样”断言。
- 截图测试 3 条通过：live 浅/深各一次（新增装备悬浮、装备/海克斯/羁绊详情），桩数据个人页浅/深各一次。

**未验证 / 限制**
- 未用 `nsh run` 在真实桌面窗口逐个页面人工查看；截图来自 Win32 测试宿主（`nsh test --target windows --headless`）。
- 真实微信扫码登录、登录后的个人接口与真实头像/段位图/成就图未在本应用内用真实账号验证；个人页截图使用桩数据；扫码、绑定、图表、退出由桩网络测试覆盖。
- 未做屏幕阅读器人工朗读测试；仅通过语义控件、可访问名称和测试选择器验证。
- 标题栏拖动、双击最大化、Windows 贴边分屏属于 NSH 原生行为，headless 测试不做真机手势验证。
- 移动端/TUI 不在本次目标内。
- 赛季与统计数字随上游变化；当前数据快照为 2026-12-30。
- 登录为非官方客户端协议：可能顶掉手机同账号、搜索有限流与账号限制风险；不做自动对局；凭据只存本机并可退出清除。

### 7.1 本轮（侧边栏 / 标题栏 / AI / 排版）核对

**已验证（截图 + 测试）**
- 侧边栏分组顺序改为「主页 / 阵容 / 资料库 / AI / 更多」；AI 为第 4 组，图标为 `activity`（Skills）与 `settings`（MCP）；「更多」在最下方，含公告 / 我的收藏 / 关于；导航区可滚动，最小窗口高度下登录入口固定可见。
- 标题栏左上角只放官方金铲铲图标（`assets/jcc-logo.png`），不再显示应用名与版本号；只有 32×32 图标按钮可点击。hover 截图确认图标收缩并切换为圆角矩形 + 左侧竖线的侧边栏开关图形，松开/点击后恢复金铲铲图标；点击切换侧边栏收起/展开，`LayoutAnimation` 220ms，`reduceMotion()` 时即时切换。
- AI Skills：6 张游戏美术卡片（真实英雄头像 / 装备 / 海克斯 / 羁绊图标）+ 名称 + 一行说明；HoverCard 预览完整提示词；点击复制并 toast；顶部官方图标提示条与「去 MCP」。
- AI MCP：官方图标 + 6 张游戏美术分组卡（阵容 / 统计与检索 / 推荐阵容 / 公告与资料 / 补充排行 / 系统）+ 工具数量；「查看配置」Dialog 展示 JSON 并可复制；不再平铺 15 个工具名。
- 关于页：官方图标、版本 / 构建 / 界面语言 / 本机存储、功能一览与使用说明；不出现来源、上游版本或署名。
- 推荐阵容详情：只列出有站位的等级（6/8/9 级），无站位等级不再出现；整组无站位时显示带图标的紧凑 Empty；海克斯条目 hover 有说明、点击进入海克斯详情并返回（`返回推荐阵容`）。
- 海克斯详情：同名不同等级 id 按名称兜底（实测官方 20629 杖之工匠 ↔ 统计 10629），说明与强化等级按官方 id 显示（强化等级 2），指标与阶段按统计行显示；无统计时显示说明 +「—」+「暂无阶段数据」。
- 排版：页头 24/32 + eyebrow 12/16 + 副标题 15/24；公告正文、装备/海克斯/羁绊说明、运营攻略、关于页说明统一 15/24 且 `max-w-2xl`；数值 `tabular-nums`；配置/代码等宽 12px。
- 浅色/深色截图：`ai-skills-{light,dark}.png`、`ai-mcp-{light,dark}.png`、`about-{light,dark}.png`、`titlebar-logo-hover-{light,dark}.png`、`sidebar-collapsed-{light,dark}.png`、`official-hex-hover-{light,dark}.png`、`hex-detail-{light,dark}.png`，以及既有页面重拍。
- `App.test.tsx` 14 条通过（含新增「侧边栏 AI 分组与关于」「标题栏：图标切换侧边栏收起与展开」）；截图测试 3 条通过。

**未验证 / 限制**
- 标题栏图标 hover 的收缩动画与侧边栏 `LayoutAnimation` 只在 headless 测试中验证状态与截图（hover 后截图、收起后截图），未在真实 `nsh run` 窗口逐帧目检动画手感。
- 图标切换的「松开恢复」通过点击时把 hover 状态置 false 实现；指针停留在图标上不会重新触发 hover，移出再移入才会再次切换。
- AI 页面的游戏美术资源按名称从当前赛季资料匹配（金克丝 / 蓝霸符 / 升级咯！ / 爵士乐 / 娑娜 / 伊莉丝 / 盖伦）；赛季改名或下架时回退为首字占位。

### 7.2 本轮（主题 / 总览 / 棋盘 / 详情 / 视频）核对

**已验证（截图 + 测试）**
- 主题：以 NSH 官方 blue 预设为主色与表面基底，保留 nsh 胶囊控件与 Figtree，合并官方 longbridge 的彩色图表色（浅色用较深色保证对比度）；新增 `hero-*`、`tier-s-from/to/foreground/highlight` 等 token。S 级徽章改为金属金渐变 + 深金文字，浅/深截图确认不再像普通黄底标签。
- 总览：顶部新增深蓝渐变赛季 Hero 横幅（赛季名、当前最强阵容、阵容/英雄/装备胶囊、4 个真实英雄头像、「查看强势阵容」），4 个快捷入口改为蓝/琥珀/紫/青绿彩色图标底；`home-light.png` / `home-dark.png` 确认无多余空白、明暗对比正常。
- 棋盘：`Board.tsx` 改为 4×7 尖头六边形、奇偶行错位半格、六边形凹槽与行号 1–4 垂直居中，按面板宽度自适应（1280 宽约 80px 格子，1024 宽约 50px，不溢出）；`comp-detail-light.png` / `comp-detail-dark.png` 确认。
- 详情布局：`HeroGrid` 头像 48→60px、统一 `w-24` 列宽、名称/样本条/数字同列对齐；装备为「核心占比 : 推荐英雄」1:2；海克斯为「核心占比 / 适用阶段」两列，装备与海克斯的「核心占比」在等高面板中用 `fill` 把三行指标均匀铺开，解决右侧高面板并排时底部留白；羁绊改为上排「核心占比 + 激活档位」、下排「所属英雄」通栏，避免三列高低差与强行拉伸留白；三种详情区块竖条分别用琥珀/紫/蓝。`hex-detail-layout-{light,dark}.png` 与 live 详情截图确认。
- 视频：详情页头不再放「看视频」；`VideoSection` 位于内容最下方，B 站检索结果以缩略图卡片展示（封面、播放图标、时长、标题、作者、播放量），点击卡片后在 Dialog 内用原生 `Video` 直接播放，Dialog 内不显示视频标题/作者文字。当前已加平台/赛季/条目聚焦/时长/付费硬门禁，实测「升级咯」只剩 1 个当前赛季相关视频（`video-filtered-live.png`），云顶与旧赛季结果被挡掉。真实 Win32 测试宿主已加载真实卡片并播放视频（`video-cards-restored.png` / `video-dialog-clean.png`）；检索失败可重试，无结果有空态；播放失败可「在浏览器打开」。核心占比去掉「按 0–100% 绘制」副标题，阶段柱图去掉底部说明，减少无信息文字。
- 视频资源调研：官方 `equip.js` / `hex.js` / `trait.js`（19.19.4-S20）不含 video 字段；官方 B 站账号与 TFT 官方 YouTube 未发现逐条装备/羁绊/海克斯视频，只有赛季/分类级内容。`CURATED_VIDEOS` 保持为空，不把旧赛季或分类级视频冒充逐条视频。
- `nsh check` 通过、`nsh build` 0 警告、`nsh test --target windows --headless` 25 条通过（App.test 14、Media.test 7、StatsDetail.test 1、Screenshots.test 3）。

**未验证 / 限制**
- B 站视频来自搜索结果而非逐条官方授权视频，只保留标题/标签/简介含金铲铲 / 云顶 / TFT 的结果；未逐个验证所有视频编码都能被原生 `Video` 播放，加载失败时有浏览器兜底。
- K/DA 详情在测试夹具里所属英雄为 0（官方赛季夹具未含 K/DA 英雄映射），真实 8 名英雄的头像网格未截图；主唱（9 名英雄）的 live 截图已覆盖通栏英雄网格。
- 1024 窄窗只做了装备/羁绊详情与棋盘的专项截图，未在真实可交互窗口逐个页面手测；tooltip 悬浮与窗口拖动 resize 未逐帧验证。
- 未做读屏人工测试；键盘/焦点沿用 nsh-ui 组件能力。

### 7.3 本轮（UI 精致化 T01–T11）核对

> 基线检查点 `12bc2af`；验收命令见 `desktop/README.md`。

**已验证（截图 + 测试）**
- T01/T02 文案：清除实现注释式文案（「绘制」「鼠标悬停可查看」「可选中复制」「挂在头像下方」「柱越高越稳」）；页头计数改为「35 套阵容」「110 条」；测试断言同步。
- T03 品牌主题：浅色暖纸底（`#f5f2ea`）+ 象牙白卡片 + 墨蓝主操作（`#1f3a5c`）+ 金（`#8a6212`）；深色墨黑蓝（`#0b0e14`）+ 金主操作（`#d8b16a`）；对比度脚本 4.89–16.92；`home-*`、`comp-list-dark`、`stats-equip-detail-*`、`stats-hero-dark` 截图核对。
- T04 按钮：页头刷新统一 ghost（nsh-ui 图标集无 `refresh-cw`，不加图标）；复制/收藏保持 outline；每屏一个实心主操作。
- T05 排印：`font-heading` token；金色 eyebrow + `tracking-wider`；`StatStrip` 数值 `tracking-tight`；SectionHeader 维持 14px 并加 `tracking-wide`（未引入字面量字号）。
- T06 布局：装备详情 `items-start` 取消强行等高；新增 1024 窄窗截图测试（`comp-detail-1024-*`、`stats-equip-detail-1024-*`、`home-1024-*`）。
- T07 总览：Hero 顶部金线 + `py-6`、区块 `gap-6`、快捷入口金边 hover + 箭头位移、1024 四卡一排。
- T08 图标：`icon-stroke-width: 1.75`；侧边栏选中图标金色、浅金底；阵容排行 icon 改 `file`；icon-only 按钮扫描全部有 `accessibilityLabel`。
- T09 图表：名次分布百分比 / 样本两列右对齐（条高 12），核心占比条高 10，趋势图去掉「柱越高越稳」。
- T10 新鲜度：总览 / 阵容排行 / 资料库 / 推荐阵容 / 公告页头显示「更新于 HH:mm」；资料库与推荐阵容补 ghost 刷新；全部刷新保留 loading；App 测试断言「更新于 」。
- T11 微交互：`PageEnter` 淡入 180ms（15 个页面）；卡片 hover 统一金色边 + `bg-muted/60`；hover 截图测试；动效清单已更新。
- 最终全量：`nsh check` / `nsh build` 通过，`nsh test --target windows --headless` 27 条通过（14 App + 7 Media + 1 StatsDetail + 5 截图）。

**未验证 / 限制**
- 页面淡入与卡片 hover 过渡只在 headless 宿主截图（`comp-card-hover-light.png` 等）与测试中验证，未在真实 `nsh run` 窗口逐帧目检动画手感。
- 1024 窄窗覆盖总览、阵容详情、装备详情；其他页面未逐个 1024 截图。
- 图标线宽与 `text-gold` 在当前 Win32 宿主渲染下截图为静态帧；未做高对比度模式/系统字号放大测试。

### 7.4 本轮（快捷入口原生化 / 名次分布重做）核对

**已验证（截图 + 测试）**
- 快捷入口：改为 4 个原生 `nsh-ui` `Button`（outline、md、`icon` + 标签，收藏数用 `Badge secondary`）；移除彩色图标底、Item 包裹与自绘箭头；`home-{light,dark}.png` 与 `quick-tile-hover-light.png` 核对（hover 由 Button 原生 wash 提供）。
- 名次分布：2×4 填色名次卡改为 8 行横条（名次数字 + `bg-muted` 轨道上的 rank 色占比条 + 固定宽 `w-12` 右对齐百分比，`style={{ numberOfLines: 1, textOverflow: "clip" }}` 防换行）；零场次行整行 50% 透明；每行带 `第 N 名 X%` 无障碍名。`comp-detail-{light,dark}.png`、`profile-{light,dark}.png` 确认百分比全部单行显示（如 42.8% / 15.7%）。
- 动效清单同步：快捷入口 hover/按下走 Button 原生动效；名次分布数据更新仍不加动画。
- 验证：`nsh check` 无类型错误、`nsh build` 通过、`nsh test --target windows --headless` 39 条全通过（含 live 浅/深截图、1024 窄窗、个人页桩数据、快捷入口 hover 截图）。

### 7.5 本轮（官方美术补齐：档位 / 机制 / 托盘）核对

**已验证（截图 + 测试）**
- 羁绊激活档位：官方羁绊图标 + 档位色描边 + 同色阈值徽章 + 说明（`stats-trait-detail-{light,dark}.png`，浅/深色均无溢出裁字）；`statInfo.ts` 带出每档 `color` / `picture`，快照 `SLIM_FIELDS.traits` 保留 `color`；`theme-nsh.json` 补 `prismatic` token（浅/深）。
- 版本变动机制条目：卡片与详情弹窗改用官方美术（大橘大利 mode16/S400001 卡牌与装备、S19 英雄头像，本地打包 `assets/mechanic-*.png`），按归一化名字匹配（等级后缀、密钥/钥匙），匹配不到回退官方金铲铲 logo；不再出现自绘齿轮（`version-changes-live-*.png`、`mechanic-{light,dark}.png`）。
- 托盘图标：`App.tsx` 启动调用 `initTray()`（`nsh/desktop` 的 `Tray.set`，官方金铲铲 logo、tooltip「金铲铲助手」、菜单「显示主窗口 / 退出」、点击显示主窗口，`isAvailable` + try/catch 守卫）；`nsh.json` 新增 `icon: assets/jcc-logo.png`，构建时自动生成 `icon.ico` 并传给宿主；实测系统通知区注册项 `InitialTooltip=金铲铲助手`，图标快照为 24×24 官方 logo。
- 验证：`nsh check` 无类型错误、`nsh build` 通过、`nsh test --target windows --headless` 46 条全通过。

### 7.6 本轮（官方档位徽章 / 实体悬停卡与弹窗）核对

**已验证（截图 + 测试）**
- 激活档位：每档左侧官方羁绊图标（档位色描边），紧随官方六边形档位徽章（`assets/trait-tier-{bronze,silver,gold,prismatic}.png`，数字按官方配色浅金/深色），右侧说明；`stats-trait-detail-{light,dark}.png` 确认无溢出裁字。
- 实体悬停与弹窗：`EntityHover`（`HoverCard` 简介卡：44px 图 + 名称 + 类别 + 72 字截断描述 +「点击查看完整资料」）与 `EntityDialog`（64px 图 + 标题 + 类别 pill + 完整描述 + 装备合成路径 + 羁绊档位 + 所属英雄）。卡片/表格行内图标按压只开弹窗不触发整卡跳转，键盘可达。覆盖：阵容卡片与表格行、阵容详情（棋盘、羁绊、海克斯、装备、阶段构筑）、推荐阵容列表与详情、数据检索、总览榜单、版本变动卡片（悬停简介，点击仍是变动详情）、我的数据。版本变动 live 截图流程改为点卡片标题文字打开详情。
- 验证：`nsh check` 无类型错误、`nsh build` 通过、`nsh test --target windows --headless` 54 条全通过。

### 7.7 本轮（设置页：外观主题切换）核对

**已验证（截图 + 测试）**
- 侧边栏「更多」分组在「关于」前新增「设置」入口（图标 `settings`），分组现为 版本变动 / 公告 / 我的收藏 / 设置 / 关于；当前页高亮与图标金色沿用侧边栏既有规则。
- 设置页（`SettingsPage.tsx`）只有一项「外观」：`ToggleGroup`（outline、sm）三选一「跟随系统 / 浅色 / 深色」+ 一行说明；`tmp/round6/settings-{light,dark}.png` 与 `settings-{light,dark}-hover.png` 确认浅/深两套下选中态（选中填充贴合胶囊轮廓、选中项字色更亮）、hover wash、面板留白与文字对比；颜色全部走 `card` / `border` / `foreground` / `muted-foreground` / `toggle-*` token，无裸 hex。
- 切换即时生效并持久化：`src/store.ts` 的 `setAppearance()` 调 NSH `setColorScheme`，浅色/深色写入 `Storage("appearance")`，选「跟随系统」删掉该键；启动时 `initAppearance()` 恢复已存偏好，没选过就沿用 `nsh.json` 的 `appearance: "system"`（`nsh.json` 未改动）。
- `settings.test.tsx` 4 条通过：三选一即时生效与写入本机（断言说明文字的实际前景色在浅/深之间切换 + `app.storage()` 写入与清除）、跟随系统时随系统外观切换（`setColorScheme` 模拟系统明暗）、重新打开后恢复上次选的深色、浅/深与 hover 截图。
- 验证：`nsh check` 无类型错误、`nsh build` 0 警告、`nsh test --target windows --headless` 62 条全通过。

**未验证 / 限制**
- 设置页只在无头 Win32 宿主截图与测试中验证，未在真实 `nsh run` 窗口目检鼠标点击与方向键漫游手感（选中态与键盘行为由 nsh-ui `ToggleGroup` 提供）。
- 「跟随系统」清除本机偏好用 `Storage.removeItem`；未接入 `Storage.on("change")`，其它窗口/实例切换外观不会即时跟随。
- 设置页与 AI · MCP 共用 `settings` 图标（侧边栏此前已有 `file` / `layout-dashboard` 复用）。
### 7.8 本轮（详情页返回按钮 / 激活档位官方档位美术）核对

**官方「每档专属」图标实查：没有**

- 官方 S20 羁绊数据 `https://game.gtimg.cn/images/lol/act/jkzlk/js/19/19.19.4-S20/trait.js`（200，146 846 字节）108 条 entries，字段固定 18 个（id / checkId / name / type / color / level / maxLevel / num / numList / values / picture / icon_dark / prefix / desc / desc2 / realDesc / setid / mapID）。K/DA 6 档（num 3 / 5 / 7 / 10 / 13 / 15）的 `picture` 全是同一张 `mode19s20/trait/s19_trait_icon_kda.png`，`icon_dark` 全是同一张 `..._dark.png`；没有任何按档位区分的图片字段。
- 猜路径全 404：`s19_trait_icon_kda_1.png` / `_3.png` / `_gold.png` / `_level1.png` / `_1_dark.png`；`.../mode19s20/trait/` 与 `game.gtimg.cn/images/jk/` 目录 403（不可列目录）。
- 官方阵容模拟器（`https://jcc.qq.com/act/a20250327jccsimulatorpc/` 的 `index-OsfZNIBn.js` 83 680 字节、`JCCSimulatorChina.umd.js` 1 408 028 字节、`/TSimulator/style.css` 147 184 字节）：全库无 per-trait 分档图文件；档位只用通用六边形 `https://game.gtimg.cn/images/jk/TSimulatorTest/image/synergy-level-{0..4}.png`（CSS `.fetters-list-item.--level1 .fetters-list-pic-box{background:url(.../synergy-level-1.png)}`），与具体是哪条羁绊无关。现有 `assets/trait-tier-*.png` 来自同一官方模拟器的 28×32 版 `images/jk/synergy-level{1..4}.png`。
- Riot/TFT 官方数据（CommunityDragon `cdragon/tft/zh_cn.json`，200，11.8 MB）：set 19 的 50 条 traits 每条只有一个 `icon`（K/DA → `tft/plugins/gamefeatures/set_19/content/traits/_traiticons/iconmask/t_traiticon_19_kda.png`，200，178 字节），`effects[]` 只有 `style`（1/3/5 档位色）与阈值；`..._kda_1.png` / `_tier1.png` / `_gold.png` 全 404。即 Riot 侧也只有每羁绊一张图 + 通用档位色。

**已验证（截图 + 测试）**
- 返回按钮：`DetailHero` 的返回按钮改为 `bg-hero-foreground` 浅色圆底 + `iconClass="text-hero-from"` 深色箭头（`hover:bg-hero-foreground/85 active:bg-hero-foreground/70`）；hero 在两个主题下都是墨蓝渐变，按钮因此始终是浅圆底深箭头。`kda-tiers-light.png` / `kda-tiers-dark.png` / `kda-tiers-light-back-hover.png` / `equip-*.png` / `hex-*.png` 确认清晰可见，hover 仍可辨。
- 激活档位：每行只留官方档位六边形（`assets/trait-tier-{bronze,silver,gold,prismatic}.png`，35×40，门槛数字 `text-sm` 字重 600 压在图上）+ 说明；删掉每行重复的羁绊图与自绘档位色环（`TraitTierIcon` 不再接收 `name` / `picture`，`TraitTierBadge` 并入同一组件；`EntityDialog` 的档位行同步）；羁绊大图只保留在 hero。`kda-tiers-{light,dark}.png`（6 档）、`producer-{light,dark}.png`（单档棱彩）确认数字可读、无溢出裁字。
- 数字颜色用 token：青铜/白银/黄金 `text-hero-foreground`，棱彩 `text-hero-from`（不再用 `#fff5e0` / `#1c1c1c` 裸色值）。
- 验证：`nsh check` 无类型错误、`nsh build` 通过、`nsh test --target windows --headless` 58 条全通过。

### 7.9 本轮（工具：装备速查 / 对局悬浮窗）核对

**已验证（真机 + 截图 + 测试）**
- 真机（主工作区 `nsh run`）：`nsh.json` 的 `capabilities.windows` 改为对象（`kinds` 含 `overlay`、`levels` 含 `floating`、`max: 2`、`overlay: true`）后 `Window.open` 成功：悬浮窗以 420×452、置顶无边框开在主屏右侧（x = 屏宽 - 420 - 24、y = 80），根节点圆角卡片正常。
- 真机热键：`Ctrl+Shift+O` 显示/隐藏切换、`Ctrl+Shift+I` 下一套均生效。
- 由真机结论改设计：非激活浮窗（`activate: false`，`focusable` 无论 false 还是 true）收不到鼠标点击 → 悬浮窗改为纯展示，窗内去掉上一套 / 下一套 / 关闭三个按钮，只保留官方 logo + 阵容名 + 当前套数小圆点（`bg-gold` / `bg-muted`，套数 1 或超过 8 不显示）；所有可点控制移到页面控制面板（开关、来源切换、上一套 / 下一套）与两个热键；窗口属性仍为 `focusable: false`、`activate: false`、`level: "floating"`、`frame: "none"`。
- 版面（`tmp/overlay-page.png` 浅色、`tmp/overlay-page-dark.png` 深色，均为满编九人夹具）：顶栏 → 棋盘 → 英雄行（头像 44px + 装备图标 16px，7+2 两排）→ 羁绊行（6 个 26px 图标贴底），窗内无按钮；深色下小圆点、按钮与面板对比正常。
- 页面控制行：来源 `ToggleGroup`（强势阵容 / 我的收藏）与「上一套 / 下一套」同排，少于 2 套时按钮禁用；预览仍为 420×452 的 1:1 容器。
- 验证：`nsh check` 无类型错误、`nsh build` 通过、`nsh test Overlay.test.tsx --target windows --headless` 5 条全通过（断言含：全页只有一个「上一套阵容」/「下一套阵容」按钮、没有「关闭悬浮窗」按钮、预览内小圆点数 = 3）。

**未验证 / 限制**
- 真机只验了开窗、位置与尺寸、两个热键以及「窗内点击无效」，未在各种阵容套数下逐个目检；显示/隐藏与切换阵容的响应延迟未计时。

### 7.10 本轮（悬浮窗完整面板 + 两种样式拖动）核对

**已验证（无头测试 + 截图）**
- 样式：`overlayStyle`（默认 `strip`）与页面第二个 `ToggleGroup`（紧凑条 / 完整面板）；切换后预览立刻换成完整面板，详情请求次数不变（不重拉数据、不跳套），窗高跟随新内容（`overlay-preview` 高 = `overlay-card` 高），`Storage("golden-cc.overlay-style")` 落盘；用存档 `panel` 重开即完整面板，切回紧凑条写回 `strip`。
- 完整面板版式（`tmp/overlay-r4-panel.png` 浅色自查）：顶栏 官方 logo + 阵容名 + 右对齐「均排 3.70 / 前四 60.7% / 登场 0.3%」+ 3 枚小圆点 → 9 英雄行（官方头像 42px + 装备 12px）→ 4×7 棋盘（无越界、`clipped: false`，图片与控制体都落在卡片内 11px 安全边内）→ 3 条激活羁绊（阈值过滤与紧凑条一致）。无大片空白、文字只有名字与数字。
- 拖动把手：`overlay-drag`（顶栏整条，宽 = 卡片宽 - 24、贴卡片顶边 +12）两种样式都在；`windowDrag` 只在悬浮窗自身窗口为真（页面预览里同一份内容为 `false`，拖预览不会带动主窗）。
- 位置记忆：无头下悬浮窗真的能开，`app.window("overlay").state()` 可读 —— 存档 `{x:160,y:120}` 打开即落在 `160,120`，之后切样式位置不变。
- 验证：`nsh check` 0 类型错误、`nsh build` 通过、`nsh test Overlay.test.tsx --target windows --headless` 10 条全通过。

**未验证（真机）**
- 「热键被占用」文案只在代码路径里（headless 下 `isAvailable` 为假，状态为空），未在真机上构造热键冲突验证。
- 装备速查的 hover / 选中手感由装备速查 lane 核对，本轮只补文档。
- 鼠标按住顶栏是否真能拖动窗（`activate: false` 下若仍收不到按压，改 `openOverlayWindow` 的 `activate`）；拖动结束后的位置落盘与下次打开恢复；多显示器 / 分辨率变化时的 clamp；深色下完整面板的对比与棋盘观感。

### 7.11 本轮（悬浮窗完整面板分区 + 悬浮窗页重排）核对

- `OverlayPage` 不再用「左面板拉伸对齐右预览」：控制条整行置顶（`overlay-controls`，`flex-wrap`，高度不随样式变），下方 `overlay-body` 一行：预览列（宽 = 当前样式窗口宽）+ 等宽卡片栅格（`flex-1 min-w-[240px]`），放不下时卡片落到预览下方；页面不再强制留空白。
- 完整面板加宽到 780 并按 Blitz 做「顶栏 + 选项条 + 分区」：顶栏 `TierBadge` / 阵容名 / N 人成型 / 羁绊小图标 20px（≤4）/ 四统计（含登顶）/ 圆点；选项条 5 个分区（速览 / 装备 / 英雄 / 变阵 / 条件）金色下划线高亮，空数据分区不出现；各分区都用真实数据（`/equips`、`/heroes`、`/battle-builds`、`conditions`、`placementDistribution`），无数据源的部分（Leveling 等级节奏、Gold Spend、变体列表）不做。
- 窗口属性：`movable: true`、`maximizable: false`、`minimizable: false`、`resizable: false`、`focusable: true`、`pointerEvents: "auto"`，`activate` 随样式切换（紧凑条 `false` / 完整面板 `true`，`WindowRef.set` 同步）以支持窗内选项条可点；拖动仍是顶栏整条 `desktop={{ windowDrag: true }}`，两种样式都在，双击不最大化。
- 尺寸与位置：`overlaySize()` 按样式给宽（520 / 780），`applyOverlayHeight` 同时套宽高并 clamp 位置，`boundsChange` 也 clamp —— 高度变高后底边不再出屏。
- 验证：`nsh check` 0 错误、`nsh build` 通过、`nsh test Overlay.test.tsx --target windows --headless` 12 条全通过（含窗口被拉回屏内的 clamp 断言与分区空数据断言）；截图 `tmp/overlay-r5-*.png` 已核对：信息密度接近 Blitz、棋盘与各区块无越界、控制条高度不随样式变化。

**未验证（真机）**
- 完整面板 `activate: true` 下窗内 tab 是否能真点到；若收不到 `onPress`，按计划退路改为页面侧分区 `ToggleGroup` 驱动。
- `activate: true` 呼出后键盘焦点给悬浮窗、隐藏后不回游戏的体感；拖动时贴边 clamp 的手感；多显示器 / 缩放变化下的 clamp；深色主题下完整面板与棋盘对比度。

### 7.12 本轮（悬浮窗页去预览 + 阵容卡片头像放大）核对

**已验证（无头测试 + 截图）**
- 页面：整块删掉「预览」（预览标题、1:1 `OverlayContent` 预览框与预览列容器；`overlay-preview` / `overlay-preview-col` / `overlay-body` 均不再渲染），页面右侧也无悬浮窗内容的副本；布局改为 页头 → 控制条 `overlay-controls`（`Panel` 原样、`flex-wrap`、高度不随样式变，测试比对切样式前后 `controls.frame.height` 相同）→ `Scroll`（`flex-1`）里的 `overlay-comps` 卡片栅格铺满整行（1280 宽 3 列 333px、1024 宽 2 列 378px，等宽等高、`clipped: false`）。
- 页面补齐 `overlayCount` 与索引 clamp（去掉预览后这两个值此前只由预览里的 `OverlayContent` 写入，「上一套 / 下一套」会一直禁用、`Ctrl+Shift+I` 也轮不动）；加载中 `Spinner`、空态 `EmptyHint` 也移到页面。
- 卡片：官方头像 48px（六边形内可见图像 44px，测试断言图像宽 44–48px），卡内 5 列 × 2 行英雄栅格（9 人 = 5+4 两行；10 人 = 5+5），头像恒在自己格内、不溢出卡片、不被裁；当前套 `border-gold bg-gold/10` 且无障碍 `selected` 为真（点卡片 / 上一套 / 下一套 / 越界回卷都有断言）。
- 悬浮窗本体一行不动：紧凑条 / 完整面板 / 选项条 / 分区 / 拖动把手 / 位置记忆 / 宽度 520 ↔ 780 / 高度 clamp 全部沿用上一轮，测试改用 `OverlayContentHarness`（按当前样式宽度渲染 `OverlayContent`）继续覆盖，窗口尺寸与位置仍走 `app.window("overlay").state()`。
- 验证：`nsh check` 0 类型错误、`nsh build` 通过、`nsh test Overlay.test.tsx --target windows --headless` **14 tests: 14 passed, 0 failed**（8 条内容/分区用例 + 6 条页面与窗口用例）；截图 `tmp/overlay-r6-page-strip.png`、`overlay-r6-page-panel.png`、`overlay-r6-card.png`、`overlay-r6-content-*.png` 已核对：无预览、控制条不随样式变、卡片铺满整行、48px 头像清晰、无越界无大片空白。

**未验证（真机）**
- 真实数据（6 套、满编 9–10 人）下卡片栅格与内部滚动的观感；深色主题下卡片与当前套金边的对比度；1024 逻辑宽 2 列时的滚动条手感。
- 上一轮遗留：完整面板 `activate: true` 下窗内选项条能否真点到、呼出/隐藏后键盘焦点是否回游戏、顶栏拖动与 `boundsChange` 落盘、多显示器 / 缩放变化下的 clamp。

### 7.13 本轮（r5+r6 审查修复：多屏 clamp / 隐藏不激活 / 分区归位 / 卡片统计与头像间距）核对

**已验证（无头测试 + 截图）**
- 多屏 clamp：`clampOrigin` 改为用窗口 origin 命中 `displays()` 里 `visibleBounds` 包含它的那块屏（命中不到才退回主屏），`restoreOrigin` 与 `boundsChange` 走同一个函数 —— 悬浮窗拖到副屏后不再被拉回主屏，存档在副屏的位置也按副屏 clamp。
- 隐藏不抢焦点：`applyOverlayMode` 在悬浮窗不可见时只记样式、不动窗口属性（`activate` 与宽高留到 `showOverlay` 时由 `applyOverlayChrome` 一起套），页面切样式不会把隐藏的窗弹出来抢游戏键盘焦点。
- 分区归位：`OverlayContent` 加一条 effect，`overlayTab` 指向的分区在当前数据下不存在且详情/piece 请求已加载完成时把它写回「速览」，切回有该分区的套不会自己跳分区（请求还在飞时不改写，避免切套瞬间被清掉）。
- 卡片与速览：卡片英雄栅格改 `repeat(5, 48px)` + 行内 `justify-content: space-between`（头像恒 48px、间距一致、不再每列各留内边距）；卡片底部补「均排 / 前四 / 登顶 / 登场」四统计一行（取卡片自己那份 `/comp/{id}` 详情，字段缺失不放这一格、四格全无整行不渲染）；完整面板「速览」分区的英雄行在头像与装备之间补一行 11px 截断名字（紧凑条不写名字）。
- 测试：`conditions` 夹具补真实形状 `[{ type: "hex", value: "3008" }]` 并断言「条件」分区出现 `overlay-condition-row` 与海克斯名；页面用例断言卡片四统计；「下一套」用例改成在完整面板下开悬浮窗，用 `/comp/150/equips → /comp/126/equips → /comp/777/equips` 的请求变化证明窗内内容真的跟着换了套（页面只拉 `/comp/{id}`，piece 请求只可能来自窗内 `OverlayContent`）。
- 验证：`nsh check` 0 类型错误、`nsh build` 通过、`nsh test Overlay.test.tsx --target windows --headless` **14 tests: 14 passed, 0 failed**；截图 `tmp/overlay-r6-page-panel.png`、`overlay-r6-card.png`、`overlay-r6-content-panel-quick.png` 已核对：卡片多了四统计一行、头像间距一致、速览英雄带名字、无越界。

**未验证 / 限制**
- 页面底部（卡片不足一屏时）仍是空白，本轮只把卡片做充实，没有把栅格行高拉伸填满（拉伸只会把空白挪进卡片内部）；真机 6 套两行时观感待看。
- 多显示器 clamp 只在无头（单屏）下跑过用例，真机双屏拖动仍待验；`activate: true` 的焦点体感同上轮遗留。

### 7.14 第一版（悬浮窗完整面板速览双栏改版）核对（已由 §7.15 / §7.16 修版取代）

> 历史记录：本节写的是第一版（左栏 300、右栏 438、核心行带 `border-b`、装备优先级叠图标），布局与尺寸都已由 §7.15 修版和 §7.16 修正取代，当前以 §7.15 / §7.16 为准。

**已验证（无头测试 + 截图）**
- 核心行上提：完整面板把带名字的英雄行（`overlay-heroes`）放到 `PanelTabs` 上面，所有分区共用、`border-b` 收尾；沿用 `w-11` 格 + 42px 六边形头像 + 11px 名字 + 12px 装备，10 人一行且不越卡片右缘。装备 / 英雄 / 变阵 / 条件四个分区的内容与空数据隐藏逻辑没动。
- 速览双栏（`overlay-quick`）：左栏 `overlay-quick-left` 定宽 300、右栏 `overlay-quick-right` `flex-1 min-w-0`，栏间距 16、块间距 8。左栏＝变阵（`overlay-quick-builds`，每组一行「N 人成型 · 胜率 X% · 样本 Y」+ 该组最佳 build 的 32px 头像横排）+ 制胜条件（`overlay-quick-win`，`border-t` 分隔，小标题 + 「条件强化与关键羁绊」副标题，条件 hex 26px `GameIcon` + 名字，激活羁绊复用 `TraitCell`）；任一块无数据不渲染（两块都空时左栏留空、棋盘仍在右栏不被拉宽）。
- 右栏：4×7 `Board`（`interactive={false}`）随右栏宽度自适应当到约 51px 格子（`overlay-board` 宽 = 右栏宽 438，不再铺满整窗）；棋盘下并排两块各占一半：装备优先级（图标 24px + `×N`，无名字）与主C单位（36px 头像 + 11px 名字 + 3 件 16px 装备的竖卡、可换行）。
- 数据源没有升级节奏 / 经济 / 前期过渡阵容，速览不伪造这三块。
- 测试：`Overlay.test.tsx` 面板速览断言改成双栏结构与核心行位置（核心行在选项条上、左栏 300、栏间距 16、棋盘在右栏内且远窄于卡片、变阵文案「4 人成型 / 胜率 79.6% / 样本 103」、装备优先级 4 格无名字、主C 2 张卡带 8 张图）；新增「速览缺变阵与制胜条件数据时两块都不渲染」；780 宽用例补双栏与 10 人核心行单行不越界、所有图片都在卡片内。
- 验证：`nsh check` 0 类型错误；`nsh build` 通过（543.0 KB js、11 assets）；`nsh test Overlay.test.tsx --target windows --headless` = **15 tests: 15 passed, 0 failed**。截图自查 `tmp/round7/quick-light.png`、`quick-dark.png`（深色用 `setColorScheme("dark")` 同一用例内取）、`quick-items.png`（装备分区仍带核心行）、`quick-bare.png`（无变阵 / 制胜条件数据）、`quick-comps.png`、`quick-units.png`：双栏对齐、无重叠无裁切、棋盘尺寸克制。

**未验证 / 限制**
- 真实数据下多组变阵（每组 10 个头像）在 300 左栏里的换行观感，夹具只有一组 2 人头像；主C 超过 2 个（3–4 张竖卡）在半个右栏里的换行观感。
- 真机 780 宽窗内 `activate: true` 下的分区点击与焦点遗留项同上一轮。

### 7.15 本轮（速览照参考图修版：头部横带 / 圆角选项条 / 348 左栏 / 网格块）核对

**已验证（无头测试 + 截图）**
- 头部拆两行：标题行（`TierBadge` + 阵容名 +「N 人成型」+ ≤4 个羁绊小图标 + 圆点）只留身份信息，四统计移出顶栏；下一行 `overlay-core` 横带 = 左 核心行（`overlay-heroes`，10 人头像缩到 40px，`min-w-0 flex-1`）+ 右 四统计（`overlay-core-stats`，`StatCell` 一行、右缘贴卡片内边距），`border-b` 收尾。
- 选项条换圆角底块：`overlay-tabs` 加 `border-b`，当前项 `rounded-lg bg-muted` + `text-foreground` 加粗，未选 `text-muted-foreground`（testID 与无障碍名不变）。
- 左栏 348：变阵条目改成无边框无底色两行——行 1 左「[均排 Y] N 人成型 · 样本 X」+ 右对齐次要色「胜率 Z%」，三处 null 字段都整段不出现（不再有「胜率 —」）；行 2 该组最佳 build 的头像 28px、间距 4、单行不换行（10 人 = 316 ≤ 348）；条目间距 12。
- 制胜条件改 3 列小卡片网格（`rounded-lg border border-border bg-background`）：条件 hex 用 26px `GameIcon` + 名字，激活羁绊用 26px `TraitIcon` + 激活数（金色）+ 名字小字（不再用大号 `TraitCell`；紧凑条的 `TraitCell` 与档位刻度未动）。
- 右栏下部：装备优先级改 5 列图标网格（32px 图标、`×N` 金色小字叠在图标左上角（该 `×N` 标签与列宽问题已在 §7.16 修掉，标签数字又在 §7.17 改成 `playRate` 百分比）、不带名字，速览取 `equips` 前 10，装备分区仍取前 8），主C单位改横排卡片（44px 头像 + 名字 + 3 件 16px 装备），两块都加了副标题（「优先给主C的装备」/「终局装备持有者」）。所有尺寸与间距抽常量（`QUICK_*`）集中定义。
- 其它分区、紧凑条、`OverlayPage` / `CompCard` / `Board` / data 层都没动；数据源没有的 leveling / gold / 前期阵容仍不伪造。
- 测试：新增「真实形态速览」用例（`realNetwork`：10 人核心、4 组变阵含 10 人组且 `winRate: null`、10 件装备、2 个主C、3 个条件 hex），断言头部两行顺序、四统计在横带内、核心行 10 头像同 y 不裁切、左栏 348 / 右栏约 394、变阵 10/6/5/4 个头像各在同一行且在左栏内、全页不出现「—」、制胜条件卡片 3 列同 y、装备优先级 2 行各 5 个、主C 横排、棋盘与下部两块不重叠、所有图片都在卡片内；原有面板用例改成新结构断言（左栏 348、`Carry` 与装备网格同基线）。
- 验证：`nsh check` 0 类型错误；`nsh build` 通过（550.9 KB js、11 assets）；`nsh test Overlay.test.tsx --target windows --headless` = **16 tests: 16 passed, 0 failed**。截图 `tmp/round7/quick2-light.png`、`quick2-dark.png`、`quick2-panel-*.png`、`quick2-items.png`、`quick2-comps.png`、`quick2-units.png`、`quick2-bare.png` 已逐块核对：头部两行、圆角选项条、变阵条目不换行无「—」、制胜条件卡片名字完整、装备优先级 5/行、主C 横排、无重叠无裁切。

**未验证 / 限制**
- 装备优先级 `×N` 叠在图标左上角在深色/浅色下都偏小（10px）并按固定宽溢出列，已在 §7.16 修掉；`×N` 语义本身又在 §7.17 换成 `playRate` 百分比。夹具 10 件装备已是上限（速览固定取前 10）。
- 变阵超过 4 组、主C 超过 2 个时的换行观感仍待真机；`activate: true` 窗内 tab 点击与焦点遗留项同前几轮。

### 7.16 本轮（审查 3 条 🟡 修复：`×N` 不压图标不溢列 / 文档消歧 / 超 10 人兜底）核对

**已验证（无头测试 + 截图）**
- 装备优先级小格改纵向堆叠：`overlay-quick-priority-item` 高 = 标签行 12（`QUICK_PRIORITY_LABEL_LINE`）+ 图标 32（`QUICK_PRIORITY_TILE`），标签在上、图标在下，零重叠零绝对定位；标签（`overlay-quick-priority-count`）宽跟列宽（`w-full min-w-0 truncate`，不再写死 40），字色从金色改成 `text-foreground`（浅色主题下也看得清）；数字去掉千分位（`priorityCount`，万以上仍压缩成「万」），4 位样本数 `×4426` 在约 34px 列宽里完整显示不截断；样例数缺失时用等高空行占位，图标基线与同排一致。
- 变阵条目超过 10 个头像时只渲染前 10 个（`QUICK_BUILD_HERO_LIMIT`），行尾补 `+N`（`overlay-quick-build-extra`，`text-[10px]` 次要色、`flex-none` 不换行）；核心行同样最多 10 个（`CORE_LIMIT`，`HeroRow` 支持 `limit` / `nowrap`）。
- 去掉 `CoreBand` 的 `border-b`：头部横带与选项条之间不再有两条挨着的分隔线，唯一分隔线留在 `overlay-tabs` 下方。
- 文档消歧：§7.14 标注为第一版、已被 §7.15 / §7.16 取代；右栏宽度按测试实测改正为 394（`DESIGN.md` 总述与 §7.15 测试断言描述、`README.md` 总述与验证记录一并改）。
- 测试：真实形态速览用例对每个装备优先级小格补断言——标签 frame 下沿 ≤ 图标 frame 上沿、标签与图标的 frame 都在自己 tile 内；新增「超过 10 个英雄时变阵头像截到 10 个带 +N、核心行也截到 10 个」（13 人 build + 11 人核心，断言核心行 10 个不裁切、变阵行 10 张图、`+3` 在左栏内且在同一行）。
- 验证：`nsh check` 0 类型错误；`nsh build` 通过；`nsh test Overlay.test.tsx --target windows --headless` = **17 tests: 17 passed, 0 failed**。截图 `tmp/round7/quick3-light.png`、`quick3-dark.png`：`×N` 在图标上方、不再压图也不越列。

**未验证 / 限制**
- 窗口高度 clamp（`overlay.ts`）本轮未做，沿用上一轮遗留；`×N` 标签 10px 在真机分辨率下仍偏小（该数字已在 §7.17 改为 `playRate` 整数百分比，两位数字在 34px 列宽内完整显示）。
- 3–4 个主C / 更多变阵组的换行观感、`activate: true` 窗内 tab 点击与焦点仍待真机。

### 7.17 本轮（速览修版 2：装备数字改 `playRate` 百分比 / 各区块对齐）核对

> 历史记录：本节里「装备优先级显示 `playRate` 百分比（速览正文不出现 `×`）」的部分已由 §7.18 取代——速览的装备优先级改成「阵容 9 件装备拆散件计数 `×N`」，只有完整面板「装备」分区仍保留 `playRate` 百分比；其余对齐结论仍有效。
- 装备数字：用户原话「一个装备有3000多个吗？你那3000多个什么意思？」——速览装备优先级里的 `×4426` 是 `equips[].sampleCount`（场次样本），不是优先级。改为 `equipRate(equip.playRate)` 的整数百分比（`62%`，钳在 0–100），小字仍排在图标上方独立一行（`QUICK_PRIORITY_LABEL_LINE` + `QUICK_PRIORITY_ICON` = 44 高 tile，零重叠），`tabular-nums`；`playRate` 缺失时不放数字、只用等高空行占位。完整面板「装备」分区的 `PriorityCell` 也把 `×N` 改成同一个百分比（`overlay-priority-rate`），只换数字格式、布局没动。速览正文不再出现任何 `×`。
- 变阵条目行 1 统一两端对齐：左固定「N 人成型」（`overlay-quick-build-people`，`flex-none`，各行同一 x），右 `overlay-quick-build-meta`（`flex-1 justify-end`）里依次「样本 X」+「·」+「胜率 Y%」，右缘统一贴左栏右缘；去掉「均排」前缀（`winRate` 缺失只显示样本，两者都缺整段空白），无「—」占位。
- 制胜条件改固定 3 列等宽网格（`repeat(3, minmax(0, 1fr))`）+ 卡片定高 `QUICK_WIN_CARD_HEIGHT` 40（hex 卡与羁绊卡同高），两行同列 x 相同、宽度相同、高度相同（hex 卡去掉了 `py-1` 改由定高居中）。
- 右栏下部两块改 `QuickLower`：`overlay-quick-lower` 是 2 列等宽 `grid`（只有一块时退成 1 列占满），两块等高（`align-items: stretch`）、标题 `overlay-quick-priority-title` / `overlay-quick-carries-title` 与副标题、内容起始 y 三线对齐；主C单位改等宽卡片网格（最多 2 列，`QuickCarryCell` 由固定 52 宽改成 `w-full` 铺满列宽，名字 `truncate`）。
- 头部四统计与核心行仍垂直居中（`CoreBand` `items-center`）、`CoreBand` 无 `border-b`（唯一分隔线在 `overlay-tabs` 下）；其它分区、紧凑条、`OverlayPage` / `CompCard` / `Board` / data 层未动；所有尺寸间距仍是 `QUICK_*` / `CARRY_*` / `RATE_MAX` 常量。
- 夹具：`realEquips` 补上 `playRate`（10 件装备，仍沿用 10 人核心 / 4 组变阵含 `winRate: null` / 10 装备 / 2 主C / 3 hex 那套真机形态）。
- 测试：真实形态速览用例补断言——4 条变阵的「N 人成型」x 都等于左栏 x、`overlay-quick-build-meta` 右缘贴左栏右缘且同一行、样本文案为「样本 156 / 64 / 133 / 143」；制胜条件 hex 行与羁绊行同列 x 与宽度一致、6 张卡同高（40）；右栏两块标题 y 相同、内容起始 y 相同、两块等宽等高、间距 8 且右缘贴右栏；主C 两卡等宽等高；`overlay-quick-priority-count` = `["62%","52%","49%","46%","42%","38%","29%","28%","24%","19%"]`，速览正文不匹配 `/×\s*\d/`；原面板用例的 `×2675` / `×2,675` 断言改成 `60%` + 不含 `×`。
- 验证：`nsh check` 0 类型错误；`nsh build` 通过（552.5 KB js、11 assets）；`nsh test Overlay.test.tsx --target windows --headless` = **17 tests: 17 passed, 0 failed**。截图 `tmp/round7/quick4-light.png`、`quick4-dark.png` 逐块对照参考图：头部标题行 + 核心横带 / 圆角底块选项条 / 左栏变阵四条两端对齐、头像单行、无「—」/ 制胜条件 3 列两行同宽同高 / 右栏棋盘紧凑 + 装备优先级 5 列两行（百分比在图标上方、不压图标、不截断）+ 主C 两张等宽卡，无重叠无裁切。

**未验证 / 限制**
- 窗口高度 clamp（`overlay.ts`）本轮仍未做，沿用前几轮遗留。
- `playRate` 百分比小字仍是 10px（列宽约 34px，两位数字刚好放下）；真机分辨率下的观感待看。
- 3–4 个主C（最多 2 列会自动换第二行）、变阵超过 4 组、`activate: true` 窗内 tab 点击与焦点仍待真机。

### 7.18 本轮（速览修版 3：装备优先级改散件计数 / 主C 副C 核实与小标 / 新增 Leveling 块）核对

**核实依据（实时数据，2027-01-01）**

- 数据版本：dataj `setId=19` 最新 `gameVersion=19.2d`（`/gamedata/gameVersion` 返回 19.2d / 19.2 / 19.1a / 19.1 (12/08) / 19.1），`/comp/rank` 35 套。
- 官方赛季资源：`basicConfig.js` → `mode=19`；`versiondataconfig.js` 取 `is_newest_version=1` 的 19.19.4（棱彩音乐盛典），装备表 `/19/19.19.4-S20/equip.js` 共 173 条；`1004 女神之泪` 等 8 件基础装备 `synthesis1/2 = "0"`，`2022 蓝霸符 = 1004/1004`、`2025 振奋盔甲 = 1004/1007`、`2028 石像鬼石板甲 = 1005/1006`、`2038 珠光护手 = 1003/1009` 等与 dataj `equipId` 同号。
- 琴女17（`/comp/150`）：10 英雄、10 羁绊、`equips` 9 项 = 蒙多医生（2025 振奋盔甲 / 2034 狂徒铠甲 / 2028 石像鬼石板甲）、娑娜（2022 蓝霸符 / 2024 适应性头盔 / 2038 珠光护手）、史密奇（2010 鬼索的狂暴之刃 / 2012 泰坦的坚决 / 2006 汲取剑）。拆散件结果：女神之泪 ×4、负极斗篷 ×3、巨人腰带 ×3、反曲之弓 ×2、无用大棒 ×2、锁子甲 ×2、暴风之剑 ×1、拳套 ×1（18 个半件，无跳过）。次数降序 + 同次数按基础装备 id 升序的显示顺序 = `1004×4 / 1006×3 / 1007×3 / 1002×2 / 1003×2 / 1005×2 / 1001×1 / 1009×1`（计划里「巨人腰带×3」写在「负极斗篷×3」前，实测按 id 升序应是 1006 在前）。
- 旧的 `/comp/150/equips` 排行（已从速览移除）：69 行，前 10 是 2010 鬼索的狂暴之刃（sample 4426 / playRate 76.04）等，与上面 9 件不是一套——这就是「上面 9 个下面 10 个」对不上的原因。
- 主C 旗标：`/comp/150` 只有 1 个 `isCarry`（娑娜，同时 `isCore`）、0 个 `isSubCarry`。35 套里 24 套 = 1 主C + 1 副C、7 套 = 只有 1 主C、4 套 = 都没有、0 套 = 纯副C，且没有任何一套出现 >1 主C 或 >1 副C（与主控 24/7/4 一致）。
- 「娑娜 + 卡莎」两张卡的来源：当前与历史实现（`aa4899d` / `10c3cef` / 现在）都用同一句式取人——`detail.heroes` 里 `isCarry || isSubCarry` 的行 id，再按 `boardUnitsFromComp` 的 `hero.id` 精确匹配，逻辑本身无 bug。实时 `19.2d` 琴女17 没有卡莎，`19.2 / 19.1a / 19.1 (12/08) / 19.1` 版本同样没有（都是同一份 10 人名单）；卡莎只出现在 125 赌妮蔻 / 128 赌德莱文（卡莎是 128 的副C）/ 135 K/DA阿狸里。旧截图的第二张卡最可能来自当时展示的是「1 主C + 1 副C」的另一套（24/35 是这种形态）或旧版夹具（夹具里卡莎原先是 `isCarry`）。夹具已按实况改成 娑娜 `isCarry` + 卡莎 `isSubCarry`。
- Leveling 数据来源：官方 `19/19.19.4-S20/config.js`（1.6 MB）顶层只有 `data.{race, job, hero, tinyhero, hex, equip, trait, scenetypedesc}`，无任何等级/经验表；`jcc.qq.com/data-js/*`、`/config/levelconfig.js`、`/19/19.19.4-S20/{level,xp,exp,upgrade,stage,round,battle,guide}.js` 全部 404；dataj 也没有 leveling/levels/stage 端点。因此节奏表用通用 Fast 10 常量（Lvl 2 1-3、Lvl 3 1-4、Lvl 4 2-1、Lvl 5 2-5、Lvl 6 3-2、Lvl 7 3-5、Lvl 8 4-2、Lvl 9 5-1，参考图与公开攻略一致），金币列用公开一致的升级经验表（2→3:2、3→4:6、4→5:10、5→6:14、6→7:20、7→8:36、8→9:48、9→10:84，累计 2 / 8 / 18 / 32 / 52 / 88 / 136 / 220，来源：游侠手游《金铲铲之战s14升级经验表》与九游同题页，两处数字一致），1 金币 = 1 经验，所以金币列 = 累计升级经验。**这是通用 Fast 10 节奏 + 公开升级经验表累计值，不是平台私有经济建议**（参考图上 Lvl 5/6/7/8/9 的 2 / 6 / 8 / 28 / 188 是 MetaTFT 自己的经济算法，我们不复刻）。

**已验证（无头测试 + 截图）**

- 装备优先级：删掉速览从 `/comp/{id}/equips` 取前 10 的排行（`quickPriority` / `itemPriority(…, QUICK_PRIORITY_LIMIT)` 走法移除），改成 `priorityBasics(season, comp.equips)`——遍历阵容详情 `equips`，取 `season.equips[equipId]` 的 `synthesis1 / synthesis2`（空或 `"0"` 跳过），按基础装备 id 计数，次数降序 + 同次数 id 升序，最多 10 项，一个都拆不出整块不渲染。显示 = `ItemIcon`（基础装备官方图标）+ `×N` 前景色小字在图标上方独立一行。完整面板「装备」分区的 `PriorityCell` 仍用 `playRate` 百分比（只换了数字格式、布局未动）。
- 主C/副C：新增 `carryCards()`（主C 在前、副C 在后，`QuickCarry { unit, role }`），`QuickCarryCell` 在名字下多一行小标（`overlay-quick-carry-role`，`主C` 金色 / `副C` 次要色，两卡结构相同、等高）；`isCarry` 与 `isSubCarry` 都没有时整块不渲染（`QuickLower` 退成 1 列，装备优先级占满右栏）。装备分区用的 `carries()` 沿用原按 `hero.id` 精确匹配、顺序未变。
- Leveling 块：`QuickLeveling` 放在 `overlay-board` 与 `overlay-quick-lower` 之间，居中标题 `LEVELING_TITLE` + 副标题 `LEVELING_SUBTITLE`，8 列等宽网格（`QUICK_LEVELING_COLUMNS` / `QUICK_LEVELING_GAP`），每列 = `Lvl N`（次要色）+ 回合（前景色等宽数字）+ 金色圆点金币标记与数字（`Lvl 2` 累计 0 不显示数字、用等高 `QUICK_LEVELING_GOLD_LINE` 占位）。官方没有金币图标资源，标记用 `bg-gold` 圆点替之（不加外链域名）。数据是编译期常量 `LEVELING_ROWS`。
- 测试：真实形态速览用例改为断言——装备优先级 8 格 = `×4 / ×3 / ×3 / ×2 / ×2 / ×2 / ×1 / ×1`（两行 5 + 3）、正文不含 `%`、不匹配 `/×\s*\d{3,}/`、8 个基础装备的无障碍名都在；Leveling 块 8 列（`overlay-leveling-cell` 同 y 同宽、在第 780 卡片右栏内）、等级 / 回合 / 金币文本分别是 `Lvl 2…Lvl 9`、`1-3…5-1`、`2 8 18 32 52 88 136`、棋盘底 ≤ Leveling 顶 ≤ 下部两块顶；主C 两张卡带 `["主C", "副C"]` 小标。新增两条：「只有主C时出一张主C卡」与「主C副C都没有时主C块不渲染、装备优先级占满右栏」。原面板用例的 `×2675 / ×2,675` 与速览 `60%` 断言改成 `×4` / 不含 `%`（装备分区的 `60%` 保留）。
- 验证：`nsh check` 0 类型错误；`nsh build` 通过；`nsh test Overlay.test.tsx --target windows --headless` = **19 tests: 19 passed, 0 failed**。截图 `tmp/round7/quick5-light.png`、`quick5-dark.png`（另有 `quick5-prio-crop.png` 局部放大）：`×N` 在图标上方不压图、5 个一行、百分比已消失；Leveling 8 列在棋盘下方居中；主C / 副C 两卡等高带小标；无重叠无裁切。

**未验证 / 限制**

- 窗口高度 clamp（`overlay.ts`）仍未做，沿用前几轮遗留；加入 Leveling 块后速览更高，真机屏幕矮时窗口底部可能出屏。
- `×N` 与 Leveling 小字是 10–11px，真机分辨率下的观感待看；Leveling 金币标记是金色圆点（无官方金币图标）。
- 3–4 个主C（数据实测最多 2）、变阵超过 4 组、`activate: true` 窗内 tab 点击与焦点仍待真机。
