> **已归档（2027-01-02）**：旧的 NSH（TSX）桌面端 `desktop/` 已从仓库删除，本文件与 [DESIGN.md](DESIGN.md) 只作留档。新桌面端在 `desktop-mygo/`（Go + MyGo + CrychicUI，v0.1.0），见仓库 [README.md](../../README.md) 与 [MYGO-MIGRATION-REPORT.md](../MYGO-MIGRATION-REPORT.md)。

# 金铲铲助手 v3

NSH 原生桌面应用（TSX + `nsh-ui`），面向金铲铲之战国服：阵容/统计/检索 + 推荐阵容/公告 + 个人数据，以真实英雄头像、装备/羁绊/海克斯图标、4×7 棋盘、指标卡和图表作为界面主体。

界面不展示数据源、来源、标注名字或上游版本等字样；错误提示也不暴露上游地址与原始报错。左侧分组为「主页 / 阵容 / 资料库 / 工具 / AI / 更多」，最下方有「登录」入口：微信扫码后可查看个人区服、段位、场次与近况图表。

- 应用 id：`com.liangxiaorui.jccdesktop`
- 版本：`0.3.0`
- 窗口：默认 1280×820，最小 1024×680，`appearance: "system"`
- 标题栏：隐藏系统标题栏（`titleBar: { style: "hidden", height: 40, controls: "app" }`，`nsh.json` 首帧默认 + `<Window>` 属性），应用自绘标题栏：左上角只放官方金铲铲图标（`assets/jcc-logo.png`，不再显示应用名与版本号），右上角是最小化/最大化/关闭按钮，可拖动与双击最大化；只有图标本身是按钮，悬停时图标收缩并切换为侧边栏开关图标，移开或松开后恢复为金铲铲图标，点击切换整条侧边栏收起/展开（`LayoutAnimation` 220ms easeInEaseOut）
- 目标平台：Windows 桌面（NSH 原生窗口，不是网页/Electron）

## 运行

```sh
cd E:\workspace\golden-cc\desktop
export PATH="$LOCALAPPDATA/nsh/bin:$PATH"
export RUSTUP_TOOLCHAIN=1.97.1-x86_64-pc-windows-msvc

nsh check
nsh build
nsh test --target windows --headless
nsh run
```

> 本机必须使用 MSVC 工具链；默认的 GNU 工具链会在 quickjs / libsqlite3 编译期报错。  
> `nsh run` 的真实窗口在本机此前会话有隐藏现象；截图来自 Win32 测试宿主。本轮的新页面同样通过 `nsh test --target windows --headless` 的 live 截图验证。

## 页面与功能

### 1. 总览（新增）
- 赛季 Hero 横幅：深蓝渐变、赛季名、当前最强阵容名、阵容/英雄/装备数量胶囊，右侧展示当前最强阵容的真实英雄头像与「查看强势阵容」入口。
- 快捷入口：一排等宽快捷卡（圆角图标块 `chart-1..4` / `gold` 配色 + 标题 + 一行说明 + 箭头），数据检索 / 推荐阵容 / 公告 / 我的收藏；收藏数量用 `Badge`，保留 `打开数据检索` 等 accessibilityLabel 与 `accessibilityHint`。
- 当前版本强势阵容：按梯队（S→D，未定级最后）与平均排名排序，卡片直接进详情。
- 资料榜单：英雄 / 装备 / 海克斯 / 羁绊各 Top 5（按出场率），头像/图标 + 前四率 + 出场率，“全部”进入对应资料库。
- 最新公告：最新 4 条（日期 + 类型徽章 + 标题），点击进正文。
- 每个区块独立加载/错误/重试；“刷新全部”一次重取。

### 2. 阵容排行（默认页）
- 当前版本梯队榜（实测 35 套，`tier` 可能为 `null`）。
- 卡片 / 表格双视图，梯队筛选（自动生成，含“未定级”）、搜索（阵容名 / 英雄名 / 羁绊名）、排序（均排 / 前四 / 登顶 / 出场 / 样本）、刷新。
- 卡片主体：v2 哑光六边形梯度徽章（外圈梯队色环 + 哑光纯色内牌 + 粗体单字母 S/A/B/C/D，不显示「级」字；未定级显示 `—`）、阵容名、样本、平均排名、7 个六边形英雄头像（56px，主C优先，费用描边、星级点、装备角标）、羁绊图标、前四/登顶/出场率；卡片边框随梯度着色。
- 表格同样带头像、头像下方完整显示装备图标与羁绊图标；整行可点击进入详情。
- 加载卡片骨架、错误重试、空态“清除筛选”。

### 3. 阵容详情
- 返回、阵容名、梯度与样本；右上角「复制阵容码 / 收藏 / 已收藏」，底部阵容码面板也自带复制按钮。
- 5 个指标卡：平均排名、前四率、登顶率、出场率、样本场次。
- 4×7 尖头六边形站位棋盘（真实 `row,col`，前排在上，奇偶行错位半格，随面板宽度自适应格子尺寸） + 头像 / 装备角标 / hover 提示。
- 羁绊图标 + 名称、名次分布（一条堆叠比例条 + 4 列紧凑图例：色点 + 名次 + 百分比）、可选中阵容码（面板内复制按钮）。
- 英雄与装备小卡：头像、费用、星级、主C/副C、装备图标与名称。
- 补充数据：`/heroes` 英雄统计表、`/hexes` 海克斯推荐、`/equips` 装备排行、`/battle-builds` 阶段构筑、`/trend` 前四率折线图。每个区块独立加载/失败/重试，不阻塞主内容。

### 4. 数据检索（新增）
- 四个可搜索多选 Combobox：英雄 / 装备 / 羁绊 / 海克斯；同名条目按样本量最大的一行（与 CLI 名称解析口径一致）。
- 条件按 AND 提交 `POST /api/web/explorer/query`（`version`、`setId=19`、`filter: {combinator:"and", rules}`），支持清空条件、加载/错误/重试/空态。
- 结果：命中阵容数、相关对局、平均排名、前四率、登顶率 5 个指标 + 阵容卡片（可进详情）。

### 5. 推荐阵容 / 推荐阵容详情
- 一次取回 lineup JSON，卡片直接展示英雄头像 + 装备角标、名称、时间、赞、shareCode；当前实测 49 套。
- 详情展示阶段站位（ToggleGroup 只列出有站位的等级，切换 4×7 棋盘）、海克斯推荐 / 可替换、阵容码（页头与阵容码面板均可复制），以及四张默认折叠的运营攻略卡（前期过渡 / 运营节奏 / 站位与对位 / 海克斯与装备；默认标题 + 一行摘要 +「展开」）。顶部不再有重复的发布时间/点赞/阵容码/可用阶段指标条。
- 没有站位的等级不再出现在切换条里；整组都没有站位时显示带图标的紧凑空态，而不是大块空白棋盘。
- 海克斯推荐 / 可替换的每个条目都是可点击按钮：悬浮显示图标、名称、强化等级与效果说明（HoverCard）；点击进入海克斯详情页（复用资料库详情：指标、适用阶段、核心占比），没有统计数据时回退到说明与空指标；返回按钮回到推荐阵容详情。
- 详情右上角「复制阵容码 / 收藏 / 已收藏」；不编造英雄星级；上游没有的字段不显示。

### 6. 公告 / 公告详情（新增）
- 列表：`apps.game.qq.com/cmc/cross`（serviceId=283、source=JK_gw、tagids=116054），搜索标题、刷新、错误重试、空态。
- 详情：`complexDetail`（md5 签名 `md5("JK_gw"+"JK_gw"+"283"+unix_ts)`），HTML 转纯文本按段落阅读，带返回/重试/加载态。
- 公告内图片不渲染，只展示文本（不额外放开图片域名）。

### 6.5 版本变动
- 侧边栏「更多 → 版本变动」：当前官方版本 vs 上一版，按英雄/装备/羁绊/海克斯/机制分组，以两列卡片陈列。
- 每张卡片：左侧真实美术资源（英雄六边形头像 + 费用描边 / 装备与海克斯图标 / 羁绊图标 / 机制条目官方美术，匹配不到的机制条目用官方金铲铲 logo 兜底，不再用自绘齿轮），右侧名称、增强/削弱（或新增/移除）彩色标签与一行摘要；卡片边框随增强（绿）/削弱（红）着色。
- 点击卡片打开详情卡片（Dialog）：大图、名称与标签、版本区间、逐条改动（旧值 ⇒ 新值）；解析不确定的标「待确认」，方向判不出的中性条目统称「调整」。列表页不再平铺整段文字，也不显示来源。
- 官方版本数据本身没有变化的条目（例如只出现在更新公告里的英雄调整）按名称从当前/上一版官方版本数据回填图片与费用。
- 顶部指标条：全部 / 新增 / 移除 / 增强 / 削弱 计数；支持类别、关键词、仅增强/仅削弱筛选；加载失败可重试，未找到公告或数据文件时显示「解析提示」。
- 对应 CLI `jcc changes [FROM] [TO]`、MCP `jcc_changes` 使用同一套解析/差异口径。

### 7. 我的收藏（新增）
- 阵容收藏与推荐阵容收藏两组，条目可回看详情或取消收藏；空态说明如何收藏。
- 通过 NSH `Storage` 持久化（key `golden-cc.favorites.v1`，JSON 字符串），跨次启动保留。

### 8. 资料库
英雄 / 装备 / 海克斯 / 羁绊四个页面，共用 `StatsPage`，本次实测约 110 / 139 / 299 / 48 条（羁绊按羁绊合并档位后 48 条）：
- 统计行粒度：数据源每行是一个实体的一行，但羁绊的一行是「羁绊 × 激活档位」（`traitTierId`，48 个羁绊共 96 行），所以取数层统一归一化成「一个实体一行」：羁绊按 `traitId` 合并（样本求和；平均排名 / 前四率 / 登顶率按样本加权；出场率相加），与数据源自己的羁绊级聚合（`/stats/trait/{traitId}/detail`）实测一致；英雄同名不同 `heroId` 是不同棋子（官方也是独立条目与技能），不合并；装备与海克斯按各自 id 一行。归一化在 `dataj.ts` 的 `fetchStats` 出口完成，总览榜单、资料库四页、数据检索选项、悬浮预览与详情页统一吃到实体行。
- 真实图片：英雄头像、装备图标、海克斯图标、羁绊图（白色线稿放在深色方块上，浅色/深色都清晰）。
- 英雄行显示推荐装备图标，装备行显示推荐英雄头像。
- 装备 / 海克斯 / 羁绊的图片支持鼠标悬浮预览（HoverCard：大图 + 一句说明 + 均排/前四/出场三个数字），预览锚定在图片右侧；点击整行进入详情页。
- 羁绊详情按官方档位门槛拆分每一档的说明；有的羁绊把全部档位写在同一段文字里（如 K/DA），也会逐档显示，不再出现只有第一个档位有文字的情况。每一档只用官方档位六边形（青铜/白银/黄金/棱彩，35×40，门槛数字压在图上），不再每行重复同一张羁绊图与自绘档位色环；羁绊大图只保留在顶部 hero。
- 羁绊行的副标题显示官方激活门槛（如 `激活 3 / 5 / 7 / 10 / 13 / 15`）；羁绊详情里的每档右侧显示该档自己的均排与样本，数据源没有该档行时显示「暂无数据」，不再把各档当成列表里的多条羁绊。
- 装备详情：大图、基础属性与效果说明、合成路径（两件组件图 + 成品图）、核心指标与「推荐英雄」1:2 并排（头像 60px、统一列宽、样本量条）；核心占比指标条在等高面板中铺满。
- 海克斯详情：大图、效果说明、强化等级、核心指标，指标条下方是「推荐英雄」（dataj `/api/web/stats/hex/{id}/comps` 的阵容列表按样本加权聚合，最多 8 名，区块只留标题 + 头像与名字两行、不显示样本数与阵容套数，接口无数据或失败时整块不渲染），之后是「适用阶段」（各阶段前四率与样本阶段卡）；核心占比与适用阶段等高且无底部留白。
- 羁绊详情：大图、效果说明、左列「核心占比 + 所属英雄」与右列「激活档位」并排（不强行拉伸面板高度）。
- 视频讲解：装备/羁绊/海克斯详情最下方是视频预览卡片区，不再有页头「看视频」按钮；按条目检索 B 站视频，卡片显示封面预览、播放图标、时长、标题、作者和播放量，点击卡片后在应用内 Dialog 直接播放，Dialog 内不显示标题/作者文字（先解析视频直链，失败时可改用系统浏览器打开）。检索失败可重试，无结果有空态。搜索结果先过平台/当前赛季/条目聚焦/时长/付费门禁，纯云顶、PBE、旧赛季、阵容类标题和错条目结果不会进入卡片。
- 搜索 + 排序（均排 / 前四 / 登顶 / 出场 / 样本）；加载骨架、错误重试、空态清除搜索。
- 列表使用 NSH `List` 虚拟化，行高固定，适合长列表；统计结果在会话内缓存 5 分钟（总览/资料库/检索器共用）。

### 9. 我的数据（新增）
- 左侧底部「登录」按钮进入；未登录时显示微信扫码登录（二维码 + 扫码状态 + 刷新/取消），不需要内置浏览器。
- 登录成功后自动读取当前账号的角色；没有角色时可输入账号 ID 或完整游戏昵称搜索并选择角色；会话与角色绑定只存本机。
- 个人页（图表 + 图片为主）：头像/区服/等级/段位与成就图标；总场次 / 吃鸡 / 前四 / 前四率 / 吃鸡率指标卡；名次分布名次卡、最近 24 局名次徽章条、常用英雄头像网格与出场次数、占比刻度、最近 10 局名次与英雄头像列表。
- 数据范围：区服、昵称、段位、等级、成就；当前赛季总场次、吃鸡、前四（吃鸡率/前四率由计数计算）；最近约 35 局（名次、模式、赛季、开局时间、胜点变化、英雄与星级）。不显示单局详情、好友、隐藏分。
- 登录使用非官方客户端协议；登录可能使手机同账号下线，搜索接口有限流；退出登录会清除本机会话与角色绑定。界面只显示简短错误提示，不暴露接口或地址。

### 10. AI · Skills
- 左侧「AI」分组位于「资料库」之后、「更多」之前，包含 `Skills` 与 `MCP` 两个入口（图标分别为 activity / settings）。
- Skills 页：6 张游戏美术卡片（版本强势阵容 / 装备分配 / 海克斯选择 / 过渡与节奏 / 手牌反查 / 对局复盘），每张用真实英雄头像、装备/海克斯图标或羁绊图标做主体，只配名称与一行说明；鼠标悬浮用 HoverCard 预览完整提示词，点击卡片复制提示词并 toast「已复制提示词」。顶部一条「先去 MCP 接入」的提示条（带官方图标与「去 MCP」按钮）。
- MCP 页：顶部官方图标 + `jcc MCP` + 16 个工具总数 +「查看配置 / 复制配置」；下方 7 张游戏美术分组卡（阵容 / 统计与检索 / 推荐阵容 / 公告与资料 / 补充排行 / 版本变动 / 系统），每张显示真实图标、分组名、一行说明与工具数量；配置 JSON 放在「查看配置」Dialog 里（等宽、可选中、可复制）。

### 10.5 工具 · 装备速查 / 对局悬浮窗
- 侧栏在「资料库」与「AI」之间新增「工具」分组：装备速查（icon `tag`）与悬浮窗（icon `eye`），两页各自独立、互不嵌套。
- 装备速查（`EquipQuickPage`）：页头「装备速查」+ 眉题「工具」，主体是左右两栏（`flex-row`，整页不做纵向滚动；左栏固定宽、右栏 `flex-1 min-w-0`）。左栏是圆角面板里的 10×10 合成矩阵——顶部一行与左侧一列是基础装备官方图标（官方 `equip.js` 里 `type: "基础装备"` 的条目，按 id 排序），交叉格是能合成的成品官方图标（按 `synthesis1` / `synthesis2` 建对索引，对角线是同件合成，无成品的格留空）、格间距 4px，格宽按内容区可用宽高同时算并夹在 32–56px（`onLayout` 量一次，默认窗口约 44–48px、宽窗按上限 56px，一屏看完 11 行不滚动）；等宽结果条（高 88px）在矩阵下方，左栏更高时贴栏底。右栏从上到下是分类 Tabs（按 `type` 计数，一排放不下时横向滚动）+ 搜索框 + 装备卡片栅格（按可用宽度自适应 2–4 列等宽，卡片官方图标 48px + 名称，区域内部自己纵向滚动，点击弹详情，无结果显示「没有匹配的装备」）。鼠标悬浮格出 HoverCard（成品图标 + 名称，锚在右侧）；点击格在结果条显示「散件 + 散件 = 成品」等式，成品可点开装备详情弹窗。
- 对局悬浮窗（`OverlayPage` + `src/overlay.ts`）：开启后弹出独立置顶无边框小窗 `520` 宽、高度贴合内容（`OVERLAY_SIZE` 初始 244，`OverlayContent` 量出内容高后 `setBounds` 跟随）（`id: "overlay"`、`kind: "overlay"`、`title: "悬浮窗"`、`level: "floating"`、`frame: "none"`、`titleBar: { style: "hidden", controls: "app" }`、`resizable: false`、`movable: true`、`minimizable: false`、`maximizable: false`、`restoreBounds: false`、`taskbar: false`、`transparent: true`、`focusable: true`、`activate: false`、`pointerEvents: "auto"`；首次打开位置在主屏 `visibleBounds` 右侧留 24px、顶部留 80px）。窗口是**纯展示**：根节点自绘 `rounded-2xl border border-border bg-card` 卡片（`selectable={false}`，文字不参与选中）；紧凑条窗内没有可点控件，完整面板窗内的分区选项条可点（见本轮记录）。
- 悬浮窗两种样式（`overlayStyle`，`Storage("golden-cc.overlay-style")`，默认「紧凑条」）：紧凑条 `strip` = 顶栏（官方 logo 20px + 阵容名一行截断 + 当前套数小圆点）→ 英雄行（每格固定 `w-11` + 官方头像 42px + 下方居中贴同一英雄的最多 3 件装备官方图标 12px，格间距 4px 让装备归属一眼分开，10 人也保持单行不溢出）→ 羁绊行（只列达到至少一档且不是「单档门槛为 1」的独有羁绊：官方图标 26px + 激活数 + 各档阈值刻度，达到的那一档金色）；完整面板 `panel`（宽 780，照 MetaTFT 阵容详情的信息层级）= 标题行（`TierBadge` + 阵容名 +「N 人成型」+ ≤4 个羁绊小图标 + 圆点）→ **核心横带**（`overlay-core`，与标题行分两行，不再加分隔线，唯一分隔线在选项条下方）：左 = 核心行（40px 头像 + 11px 名字 + 12px 装备，所有分区共用，最多 10 人单行不裁切），右 = 四统计（均排 / 前四 / 登顶 / 登场，取 `fetchCompDetail` 的 `avgPlacement` / `top4Rate` / `topRate` / `pickRate`，字段没有就不放、不写「暂无」）→ 分区选项条（`border-b`，当前项 `rounded-lg bg-muted` 底块 + 前景色加粗、未选次要色；空数据分区不出现；当前分区不可用时 `overlayTab` 归位到「速览」）→ 当前分区内容：**速览 = 双栏**（左栏定宽 348、右栏 `flex-1 min-w-0` 约 394，间距 16）：左栏＝变阵（`battle-builds` 每条两行：行 1 两端对齐——左「N 人成型」、右对齐「样本 X · 胜率 Y%」（`winRate` / `sampleCount` 为 null 时对应段不出现、不写「—」，不显示均排）；行 2 该组最佳 build 的最多 10 个 28px 头像单行不换行，超出 10 个时行尾补次要色 `+N` 小字；无数据整块不渲染）+ 制胜条件（小标题 + 副标题「条件强化与关键羁绊」，固定 3 列等宽小卡片网格（两行同列同宽、卡片定高 40）：条件 hex 用 26px `GameIcon` + 名字、激活羁绊用 26px `TraitIcon` + 激活数 + 名字，两者都空整块不渲染）；右栏＝ 4×7 `Board`（`interactive={false}`，格子随右栏宽度缩到约 45px，不铺满整窗）+ 棋盘下 2 列等宽 `grid`（两块等高，标题 / 副标题 / 内容起始 y 三线对齐）：装备优先级（副标题「优先给主C的散件」，32px 基础装备官方图标每行 5 个、`×N` 散件计数在图标上方独立一行；数据只取阵容详情 `equips` 的 9 件，用官方赛季 `synthesis1/2` 拆成基础装备计数，次数降序、同次数按基础装备 id 升序，拆不出整块不渲染）与主C单位（副标题「终局装备持有者」，最多 2 列等宽卡片：`isCarry` 卡带金色「主C」小标、`isSubCarry` 卡带「副C」小标，44px 头像 + 名字 + 3 件 16px 装备）；棋盘与下部两块之间是 Leveling 块（标题「Leveling: Fast 10」+ 副标题「Try to reach Lvl 10 as soon as possible.」+ 8 列 Lvl 2–Lvl 9 的回合 1-3…5-1 与金币 = 累计升级经验 2/8/18/32/52/88/136，通用 Fast 10 节奏常量）；其余分区见下一条。数据源没有升级节奏 / 经济 / 前期过渡阵容（Leveling 用通用 Fast 10 节奏 + 公开升级经验表累计值，不是平台私有经济建议）。两种样式共用同一份数据请求、同一批子组件（`OverlayStrip` / `OverlayPanel` 只组合布局），切样式不重新请求详情、不跳套，窗高由 `onLayout → applyOverlayHeight → setBounds` 立即跟随新内容。
- 拖动与位置记忆：顶栏整条设 `desktop={{ windowDrag: true }}`（只在渲染于悬浮窗自身时打开：测试宿主里同一份内容用的是主窗，`windowDrag` 保持 `false`），两种样式都是这一条把手，内部没有按压控件；`WindowAttributes` 组合为 `movable: true`、`maximizable: false`、`minimizable: false`、`resizable: false`、`focusable: true`、`pointerEvents: "auto"`，`activate` 随样式：紧凑条 `false`、完整面板 `true`（切样式用 `WindowRef.set` 同步）。位置在 `WindowRef.on("boundsChange")`（拖动结束）以及隐藏/关闭时写入 `Storage("golden-cc.overlay-origin")`；下次打开优先用它作 `defaultPosition`，并按窗口所在屏（origin 命中 `displays()` 里 `visibleBounds` 的那块，命中不到才退回主屏）clamp（窗不跑出屏幕），没有存档才用默认位置；样式切换只改高度不改位置。悬浮窗当前不可见时切样式只记样式、不动窗口属性，等 `showOverlay` 时再套 `activate` 与宽高，不会把隐藏的窗弹出来抢焦点。
- 悬浮窗数据：现用阵容取 `fetchCompRank` 当前版本梯队前 6 套，或「我的收藏」的 `favorites().comps`；选中后以 `${gameVersion}\0${compId}` 为键 `fetchCompDetail` 取英雄与装备，`loadOfficialSeason` 提供官方图、`traitTiers` 给出各档阈值；羁绊按 `checkId` 统计件数（`season.traits` 取不到 id 时按 `checkId` 回退），只显示达到至少一档的羁绊，且单档门槛为 1 的独有羁绊不显示，详情请求失败显示「加载失败」。内容只在真实悬浮窗（和测试宿主）里渲染。
- 全局热键（`nsh/desktop` 的 `GlobalShortcut`）：`Ctrl+Shift+O` 显示/隐藏悬浮窗（未开启时开启），`Ctrl+Shift+I` 下一套阵容；`register` 返回 false 时页面显示「热键被占用」，headless 宿主下该状态为空不显示。`stopOverlay()` 会 `unregisterAll` 热键、关窗并复位索引与热键状态。
- 悬浮窗页面（没有任何「预览」，页面不渲染悬浮窗内容的副本）：页头下方控制条 `Panel`（`overlay-controls`）竖分三层、行间 `border-t` 分隔、行内左右内边距都是 16px 共用一条左基线——① 主操作行：官方 logo +「对局悬浮窗」在左，「开启悬浮窗 / 关闭悬浮窗」主按钮在右；② 选项行：三组带 `text-xs` 次要色小标题的控件横排底对齐（「样式」`ToggleGroup` 紧凑条 / 完整面板、「阵容来源」`ToggleGroup` 强势阵容 / 我的收藏、「切换阵容」上一套 / 下一套 outline `sm` 按钮（少于 2 套时禁用）+ 等宽数字小字「第 N / 共 M 套」），三组控件同为 nsh-ui `sm` 档等高，整组 `flex-none` 只整组换行；③ 快捷键行：「显示/隐藏」+ `KbdGroup`（`Ctrl + Shift + O`）、「下一套」+ `KbdGroup`（`Ctrl + Shift + I`）在左，状态文案（悬浮窗不可用 / 热键被占用）在右，键帽组 `flex-none` 不会单独掉行；控制条高度固定不随样式变。下面 `Scroll` 内铺满整行的阵容卡片等宽栅格（`repeat(auto-fill, minmax(300px, 1fr))`，1280 宽 3 列、1024 宽 2 列，等高卡片，区域内部滚动、页面不整体滚），卡片 = 阵容名一行截断 + 官方头像 48px（可见图像 44px）的 5 列 × 2 行固定栅格（最多 10 人，10 人两行、不留空列），点击切到该套，当前套描金边并带 `selected` 无障碍状态；加载中显示 `Spinner`，空态「还没有收藏阵容 / 暂无阵容」。

### 11. 更多 · 关于
- 侧边栏原「资讯与收藏」更名为「更多」，放在最下方，包含「版本变动 / 公告 / 我的收藏 / 设置 / 关于」。
- 关于页：官方图标品牌区、一句话说明、版本 / 构建 / 界面语言三格指标（不展示数据源、上游版本或署名）。

### 11.5 更多 · 设置
- 侧边栏「更多」分组在「关于」前新增「设置」入口，图标 `settings`。
- 设置页只有一项「外观」：`nsh-ui` 的 `ToggleGroup`（outline、sm）三选一「跟随系统 / 浅色 / 深色」，下方一句说明。
- 选中即时生效：`src/store.ts` 的 `setAppearance()` 调 NSH `setColorScheme`，浅色/深色写入 `Storage("appearance")`，选「跟随系统」清掉该键；启动时 `initAppearance()` 恢复已存偏好，没选过就沿用 `nsh.json` 的 `appearance: "system"`。
- 测试 `settings.test.tsx` 4 条：三选一即时生效与写入本机、跟随系统随系统外观切换、重新打开后恢复已选外观、浅/深色截图。

### 12. 排版与布局（ui-typography 迭代）
- 页面标题：24px / 32px 行高、`tracking-tight`；eyebrow 12px / 16px、`tracking-wide`；副标题 15px / 24px。
- 长阅读正文（公告正文、装备/海克斯/羁绊说明、运营攻略、关于页说明）统一 15px / 24px，正文列宽限制在 `max-w-2xl`（约 40 个汉字/行），不再用 14px 长行铺满整屏。
- 层级优先用间距与分组：区块标题上方留白、组内紧凑；仅保留必要的分隔线（资料库表头、表格行、公告正文卡）。
- 数值统一 `tabular-nums`，代码/配置用等宽 12px；中文与英文/数字之间保留空格（如「D 牌」「2-1 / 3-2 / 4-2」）。

## 数据源

| 来源 | 用途 | 地址/说明 |
| --- | --- | --- |
| dataj | 版本、梯队、阵容详情、阵容补充数据、检索器 | `https://www.dataj.cc/api/web`，`setId=19`；检索器 `POST /explorer/query`（`version` 字段，HTTP 201、body `code=200`） |
| dataj SSR | 英雄/装备/海克斯/羁绊统计 | `https://www.dataj.cc/{hero,equip,hex,trait}?setId=19&gameVersion=...`，解析 Next.js RSC 里的 `"initialRows"` |
| 腾讯官方 | 当前赛季英雄/装备/羁绊/海克斯图标与名称；装备速查的合成对（`equip.js` 的 `synthesis1` / `synthesis2`）与「基础装备」分类 | `basicConfig.js` → `versiondataconfig.js` → `chess.js` / `equip.js` / `trait.js` / `hex.js` |
| 腾讯官方 | 官方阵容库（49 套） | `lineup_urls` 的 `Mode19_S20` 模板替换 `${channel}` |
| 腾讯官方 | 官方公告列表与正文 | `apps.game.qq.com/cmc/cross` 与 `complexDetail`（md5 签名） |
| 个人数据 | 微信扫码登录、个人角色、段位、赛季统计与最近对局 | `mlol.qt.qq.com` 非公开接口；扫码 SDK `open.weixin.qq.com` / `long.open.weixin.qq.com` |
| 游戏图标 | 标题栏、关于页、AI 页、系统托盘与机制条目兜底的官方金铲铲图标 | `https://game.gtimg.cn/images/jk/logo-jcc.png` → 本地打包为 `assets/jcc-logo.png`（92×92）；`nsh.json` 的 `icon` 字段也指向它，NSH 构建时自动生成 `icon.ico` |
| 机制条目美术 | 版本变动「机制」条目的官方卡牌/装备/头像图 | `game.gtimg.cn` 官方图床（大橘大利 mode16 / S400001 卡牌与装备、S19 英雄头像），本地打包到 `assets/mechanic-*.png` |
| 视频资源 | 装备 / 羁绊 / 海克斯的视频讲解 | 当前赛季官方源无逐条视频；详情底部按条目检索 B 站视频，展示缩略图卡片，点击后解析直链并在应用内播放，不下载视频；B 站搜索先经 `finger/spi` 取游客 cookie，结果只保留金铲铲 / 云顶相关视频；官方/精选直链表 `CURATED_VIDEOS` 预留为空 |

实现要点：
- 所有请求在 TSX 内完成：UI → `src/data/*` → `fetch` → 解析/映射 → 视图；没有独立服务器。
- `http.ts` 对 429/5xx/网络错误退避重试，并响应 `AbortSignal`。
- 版本信息、官方阵容库做模块级缓存；官方赛季资料（英雄/装备/羁绊/海克斯图标映射）除模块级缓存外，还以精简快照写入 `Storage`（TTL 8 小时，启动先读本地快照即时出头像映射，同时后台网络刷新更新内存与快照）；统计页结果 5 分钟模块级缓存。
- 阵容排行、阵容详情及其补充区块有 4 分钟内存缓存与并发请求合并：在列表/详情/总览之间往返时直接显示缓存内容，不闪骨架屏；点击「刷新」通过 `resource` 的 `refetching` 参数强制重新请求网络，刷新期间保留旧内容。
- 图片预热（`src/data/artwork.ts`）：应用启动即非阻塞加载赛季资料，并在后台按 `high`（当前页头像/装备/羁绊/海克斯图标优先）与 `low`（全量官方图）两档调用原生 `Image.prefetch`，把字节提前写入原生内存与磁盘图片缓存。调度并发上限 3（硬上限 4），in-flight 与已完成 URL 去重，失败静默冷却 30 秒；原生预取走最低 `Priority::Prefetch`，不会抢占可见 `<Image>` 下载。
- dataj 百分比字段本身已是百分数，不再 ×100。
- `tier: null` 徽章内显示 `—`（可访问名称为「未定级」，筛选选项为「未定级阵容」），不崩溃、不丢行。
- `initialRows` 使用字符串 + 括号扫描 raw decode，不用整段 `JSON.parse`。
- 官方数据中英雄 id 以 `1` 开头（如 dataj `7553` ↔ 官方 `17553`）；官方 lineup `hero_id` 已经是官方 id。
- 公告正文签名使用 `crypto.createHash("md5")`；HTML 去标签/实体解码为段落文本。
- 登录：`get_sdk_ticket` → 微信扫码签名 → 长轮询 → `login_by_wechat` → `get_web_ticket` 校验；会话按有效期 80% 提前刷新；个人接口使用会话 Cookie，过期（1001）清会话并要求重新扫码。

## Capabilities 与存储

`nsh.json` 中声明：

```json
"capabilities": {
  "network": {
      "hosts": ["www.dataj.cc", "jcc.qq.com", "game.gtimg.cn", "apps.game.qq.com", "*.gtimg.cn", "q.qlogo.cn", "mlol.qt.qq.com", "open.weixin.qq.com", "long.open.weixin.qq.com", "api.bilibili.com", "*.hdslb.com", "*.bilivideo.com", "*.biliapi.net", "*.akamaized.net", "*.acgvideo.com"]
  },
  "openUrl": { "schemes": ["https"] },
  "clipboard": true,
  "windows": {
    "kinds": ["normal", "dialog", "panel", "popup", "overlay"],
    "levels": ["floating"],
    "max": 2,
    "overlay": true
  },
  "application": true
}
```

- `network`：覆盖 API、SSR 页面、官方配置/资料/阵容/公告 JSON、gtimg/qlogo 图片、登录与个人接口、B 站视频检索与播放；`openUrl` 只放开 https 外链。
- `clipboard`：阵容码/提示词/配置/阵容码复制；`windows`：`Window` 与 `desktop` 窗口属性，对象形式声明可开的窗口种类（含 `overlay`）、层级 `floating`、同时最多 2 个窗口、允许悬浮窗能力的 `overlay: true`（对局悬浮窗依赖这四项）；`application`：标准菜单/托盘等应用能力。
- 收藏、登录会话与赛季/基础配置快照持久化使用 NSH 核心模块 `Storage`（`golden-cc.favorites.v1`、`golden-cc.official-season.v1`、`golden-cc.basic-config.v1` 等，`nsh.json` 无需额外权限声明）。
- 设置页的外观偏好用键 `appearance`（值 `light` / `dark`；选「跟随系统」时删掉该键，启动即按 `nsh.json` 的 `appearance: "system"` 跟随系统）。

## 项目结构

```
desktop/
  App.tsx                     # 窗口（隐藏系统标题栏）、自绘标题栏、路由、全局中文翻译、Toaster、收藏与登录状态加载
  assets/jcc-logo.png         # 官方金铲铲图标（标题栏 / 关于 / AI / 托盘 / 机制条目兜底）
  assets/mechanic-*.png       # 版本变动机制条目官方美术（本地打包）
  src/tray.ts                 # 系统托盘：官方 logo 图标、tooltip、显示主窗口/退出菜单
  App.test.tsx                # 行为测试（桩数据）15 条（含登录与角色绑定、AI、侧边栏收起、托盘注册）
  screenshots.test.tsx        # live 浅/深截图 + 桩数据个人页 + 1024 窄窗 + hover 截图（5 条）
  settings.test.tsx           # 设置页外观切换与持久化（4 条，含浅/深截图，落 tmp/round6）
  Overlay.test.tsx            # 悬浮窗页面与悬浮窗内容（10 条，含截图落 tmp/overlay-r4-strip.png、tmp/overlay-r4-panel.png）
  overlay-page.test.tsx       # 悬浮窗页控制条三层结构与分组（3 条，含截图落 tmp/round7/overlay-page-wide.png、tmp/round7/overlay-page-narrow.png）
  OverlayHarness.tsx          # 悬浮窗测试挂载入口（只挂 OverlayPage + 加载收藏）
  EquipQuick.test.tsx         # 装备速查合成矩阵与等式结果区
  EquipQuickHarness.tsx       # 装备速查测试挂载入口
  test-fixtures.ts            # 真实响应形状夹具（含 tier:null、检索器、公告）
  theme-nsh.json              # 墨蓝 + 金主题 token（暖纸浅色 / 墨黑蓝深色）
  nsh.json                    # 应用清单/capabilities/窗口首帧默认
  src/
    store.ts                  # 路由、跨页筛选状态与外观偏好（setColorScheme + Storage）
    favorites.ts              # 收藏（Storage 持久化）
    profile.ts                # 登录、角色绑定、个人数据状态
    overlay.ts                # 对局悬浮窗：状态 signal（来源 / 样式 / 索引 / 内容高）、开窗/关窗、位置记忆与 clamp、display 定位、全局热键注册与注销
    format.ts
    data/
      http.ts
      dataj.ts                # API、SSR initialRows、统计缓存、检索器
      official.ts             # 官方赛季资料、官方阵容、官方公告
      statInfo.ts             # 装备/海克斯/羁绊说明、合成、档位与所属英雄
      zm.ts                   # 微信扫码登录、会话刷新、个人对局接口
      types.ts
    ui/                       # Panel/PageHeader/MetricTile/骨架等组合层
    components/               # AppTitleBar/HeroPortrait/Board/TierBadge/DetailHero/StatsPreview/StatsDetail/RateBars/AiArtIcon/... 领域组件
      overlay/OverlayContent.tsx   # 悬浮窗内容（顶栏拖动把手 + 紧凑条 / 完整面板两种布局），只在悬浮窗窗口与测试宿主里渲染，量高回报 overlay.ts
      equipQuick/                  # 装备速查：EquipQuickView（左矩阵 + 右列表两栏）/ EquipMatrix（合成矩阵）/ EquipResult（等式结果条）/ EquipFilters（分类 Tabs + 搜索）/ EquipCardGrid（卡片栅格）/ EquipArt / matrix.ts（合成对索引）/ layout.ts（两栏尺寸计算）
    pages/                    # Home/CompList/CompDetail/Explorer/OfficialLineups/.../Favorites/StatsPage/ProfilePage/AiSkillsPage/AiMcpPage/AboutPage/SettingsPage/HexDetailPage/EquipQuickPage/OverlayPage
  shots/                      # 本地验收截图（gitignore，由 nsh test 重新生成）
  DESIGN.md                   # 信息架构、视觉体系、动效清单
```

## 验证记录（2026-12-31，UI 精致化 T01–T11）

### 命令结果

```text
$ nsh check
→ nsh-ui 0.2.1 ships no API record: nsh.json's requirement on it is not checked against what the app uses
✓ No type errors in .

$ nsh build
✓ Built App.tsx into .nsh\out (345.1 KB js, 1.4 MB bytecode, 1 asset, 90ms)

$ nsh test --target windows --headless
✓ 27 tests: 27 passed, 0 failed（14 App + 7 Media + 1 StatsDetail + 5 截图）
```

以上为 T01–T11 UI 精致化改动后的最终全量复跑（MSVC 工具链，2026-12-31）。

Python 侧（CLI/MCP）：`pytest` 77 条通过（2026-12-31 合并 F03/F17 后，见根 README 与 TEST.md）。

### 新增功能验收

- 第三轮（侧边栏 / 标题栏 / AI / 排版）：
  - 侧边栏分组改为「主页 / 阵容 / 资料库 / AI / 更多」，AI 为第 4 组；导航区可滚动，最小窗口高度下登录入口固定可见。
  - 标题栏左上角只保留官方金铲铲图标（`assets/jcc-logo.png`），不再显示应用名与版本号；只有 32×32 图标按钮可点击。hover 时图标收缩并切换为侧边栏开关图形，松开/点击后恢复；点击切换侧边栏收起/展开（`LayoutAnimation` 220ms，`reduceMotion()` 时即时）。
  - AI Skills：6 张游戏美术卡片（真实英雄头像 / 装备 / 海克斯 / 羁绊图标）+ 名称 + 一行说明；HoverCard 预览完整提示词；点击复制并 toast；顶部官方图标提示条与「去 MCP」。
  - AI MCP：官方图标 + 6 张游戏美术分组卡（阵容 / 统计与检索 / 推荐阵容 / 公告与资料 / 补充排行 / 系统）+ 工具数量；「查看配置」Dialog 展示 JSON 并可复制。
  - 关于页：官方图标、版本 / 构建 / 界面语言 / 本机存储、功能一览与使用说明。
  - 推荐阵容详情：阶段切换只列出有站位的等级（实测 6/8/9 级），整组无站位时显示紧凑 Empty；海克斯推荐/可替换 hover 显示说明、点击进入海克斯详情并返回。
  - 海克斯详情：同名不同等级 id 按名称兜底（实测官方 20629 杖之工匠 ↔ 统计 10629），说明与强化等级按官方 id 显示（强化等级 2），指标与阶段按统计行显示；无统计时显示说明 +「—」+「暂无阶段数据」。
  - 排版（ui-typography）：页头 24/32 + eyebrow 12/16 + 副标题 15/24；公告正文、装备/海克斯/羁绊说明、运营攻略、关于页说明统一 15/24 且 `max-w-2xl`；数值 `tabular-nums`；配置/代码等宽 12px。
  - `App.test.tsx` 14 条通过（新增「侧边栏 AI 分组与关于」「标题栏：图标切换侧边栏收起与展开」）；截图测试 3 条通过。
- 第四轮（详情视频 / 面板留白）：
  - 装备 / 海克斯 / 羁绊详情底部新增视频预览卡片区，移除页头「看视频」；卡片保留封面预览、时长、标题、作者与播放量，点击后在应用内 Dialog 直接播放，Dialog 内不显示标题/作者文字。
  - 装备与海克斯的「核心占比」在等高面板中均匀铺开，不再出现右侧高、左侧底部大块留白。
  - 媒体测试 7 条、详情集成测试 1 条，全量 25 条通过。
- 第五轮（UI 精致化 T01–T11，基线检查点 `12bc2af`）：
  - 文案：去掉「长条按……绘制」「鼠标悬停可查看」「可选中复制」「装备图标挂在英雄头像下方」「柱越高越稳」等实现注释式文案；页头计数统一为「35 套阵容」「110 条」。
  - 主题：自建墨蓝 + 金游戏化色板（浅色暖纸底 `#f5f2ea` + 墨蓝主操作 `#1f3a5c`；深色墨黑蓝 `#0b0e14` + 金主操作 `#d8b16a`）；对比度脚本 4.89–16.92；`DESIGN.md` §2.1 同步。
  - 层级：页头刷新统一 ghost；每屏一个实心主操作；`PageHeader` eyebrow 金色 + `tracking-wider`、`font-heading` token；`icon-stroke-width: 1.75`、侧边栏选中项金色图标。
  - 布局：总览 Hero 金线 + `gap-6`、快捷入口金边 hover 与箭头位移、1024 四卡一排；装备详情 `items-start` 取消强行等高；新增 1024 窄窗截图测试。
  - 数据与动效：名次分布百分比 / 样本两列右对齐、条形收敛；五页页头「更新于 HH:mm」+ 资料库/推荐阵容 ghost 刷新；15 个页面接入 `PageEnter` 180ms 淡入；卡片 hover 统一金边 + `bg-muted/60`；新增 hover 截图测试。
  - 最终：`nsh check` / `nsh build` 通过，27 条测试通过（14 App + 7 Media + 1 StatsDetail + 5 截图）。
- 前两轮行为测试（桩数据）12 条：除既有阵容/资料库/总览/检索/公告/收藏外，新增资料库悬浮简介与详情（装备合成/推荐英雄、海克斯阶段、羁绊档位/所属英雄）、登录（扫码桩 → 指标/图表 → 退出）与未自动识别角色的搜索绑定；阵容排行与总览仍有“界面无 dataj / 腾讯 / 数据源 / 官方字样”断言。
- 第六轮（快捷入口原生化 / 名次分布重做）：快捷入口改为一排原生 nsh-ui `Button`（outline + icon + 标签，收藏数 `Badge`），去掉彩色图标底、Item 包裹与自绘箭头；名次分布从 2×4 填色名次卡改为 8 行横条（名次数字 + 占比条 + `w-12` 单行百分比），修复百分号换行；`DESIGN.md` §2.1 / §3 / §6 / §7.4 同步。
- live 截图：新增 `shots/stats-equip-hover-{light,dark}.png`、`shots/stats-equip-detail-{light,dark}.png`、`shots/stats-hex-detail-{light,dark}.png`、`shots/stats-trait-detail-{light,dark}.png`；既有阵容/资料库/推荐阵容截图重拍以确认自绘标题栏与左侧登录入口。
- 个人数据截图（桩数据）：`shots/profile-login-{light,dark}.png`、`shots/profile-{light,dark}.png`。
- 第二轮界面打磨：悬浮预览改为锚定图片右侧、内容宽度跟随卡片（不溢出边框）；指标统一为 `StatStrip` 分隔条；公告改为单卡分组行；阵容/推荐阵容卡片去掉重复的“查看详情/查看阶段站位”底行；装备/海克斯/羁绊详情页头加图标、指标独立成条、栏目用分隔线；海克斯阶段柱图改为柱高=前四率并在下方显示样本。
- 羁绊档位修复：按官方文案里的档位标记（`（3）…（5）…`）拆出每一档效果，K/DA 这类把全部档位写在同一段的条目不再只有第一档有文字（行为测试夹具覆盖 3/5/7 三档）。
- 界面清理：侧边栏底部页脚移除，导航改为「推荐阵容 / 公告」，页头与卡片去掉来源、上游版本等标注；错误提示统一为简短的网络提示，不暴露上游地址。阵容详情页头与阵容码面板各有一个复制按钮（测试分别按 `复制阵容码` 与 `label:复制文本区阵容码` 验证）。
- 自绘标题栏：窗口以 hidden title bar + app 控件运行；截图顶部为应用自己的 40px 标题栏（侧边栏同色品牌区 + 右侧窗口按钮），无双层标题栏。

### 截图

- 浅色/深色：`shots/comp-list-{light,dark}.png`、`shots/comp-detail-{light,dark}.png`、`shots/stats-hero-{light,dark}.png`、`shots/stats-trait-{light,dark}.png`、`shots/official-list-{light,dark}.png`、`shots/official-detail-{light,dark}.png`、`shots/home-{light,dark}.png`、`shots/explorer-{light,dark}.png`、`shots/news-{light,dark}.png`
- 第三轮新增：`shots/ai-skills-{light,dark}.png`、`shots/ai-mcp-{light,dark}.png`、`shots/about-{light,dark}.png`、`shots/titlebar-logo-hover-{light,dark}.png`、`shots/sidebar-collapsed-{light,dark}.png`、`shots/official-hex-hover-{light,dark}.png`、`shots/hex-detail-{light,dark}.png`
- 资料库新交互（live）：`shots/stats-equip-hover-{light,dark}.png`、`shots/stats-equip-detail-{light,dark}.png`、`shots/stats-hex-detail-{light,dark}.png`、`shots/stats-trait-detail-{light,dark}.png`
- 个人数据（桩数据）：`shots/profile-login-{light,dark}.png`、`shots/profile-{light,dark}.png`
- 1024 宽：旧版 `shots/comp-list-1024.png` 等；本轮新增 `shots/comp-detail-1024-{light,dark}.png`、`shots/stats-equip-detail-1024-{light,dark}.png`、`shots/home-1024-{light,dark}.png`
- 本轮（T01–T11）新增：`shots/comp-card-hover-light.png`、`shots/quick-tile-hover-light.png`；其余浅/深截图已用新主题重拍
- 截图均为 `nsh test --target windows --headless` 的 Win32 宿主离屏截图（1920×1230 为 150% 缩放下的 1280×820 窗口）。`shots/` 不入库，运行截图测试即可重新生成。

## 验证记录（2026-12-31，F03 版本变动）

- 桌面「更多 → 版本变动」：当前官方版本 vs 上一版，按英雄/装备/羁绊/海克斯/机制分组展示新增、移除、数值调整；每条带来源（公告版本/id 或版本数据文件 + 版本号 + 日期）；解析不确定标「待确认」，方向无法判定标「方向待确认」；支持类别、关键词、仅增强/仅削弱筛选；未找到公告时显示「解析提示」。
- 公告正文补解 `&rArr;` / `&rarr;` / `&middot;` / `&times;` 等 HTML 实体，避免箭头以实体文本显示。
- `nsh check` 0 类型错误；`nsh build` 通过；全量 `nsh test --target windows --headless` = **44 tests: 44 passed, 0 failed**（含 `changes.test.tsx` 3 条、版本变动夹具浅/深截图与 live 截图）。
- 截图：`shots/version-changes-{light,dark}.png`（夹具）、`shots/version-changes-live-{light,dark}.png`（实网）。
- Python：合并后 `pytest -q` 77 passed（F03 分支单独 59）；`jcc changes 19.19.3 19.19.4` 对比官方 19.2d 公告逐条核对无缺项；`jcc changes 19.19.2 19.19.3` 对比官方 19.2 公告逐条核对无缺项。

## 验证记录（2026-12-31，版本变动视觉改版）

- 版本变动页改为美术优先卡片 + 详情弹窗：英雄六边形头像（带费用描边）、装备/海克斯/羁绊图标、增强/削弱/新增/移除标签与边框着色，摘要缩成一行；点击卡片弹出详情卡片（逐条改动）；判断不出增强/削弱的中性条目标「调整」，不显示来源。
- 公告解析条目按名称从官方版本数据（当前版→上一版）回填图片与费用；`VersionChangeItem` 新增可选 `picture` / `price`。
- `nsh check` 0 类型错误；`nsh build` 通过；全量 `nsh test --target windows --headless` = **44 tests: 44 passed, 0 failed**。
- 截图：`shots/version-changes-live-{light,dark}.png`（全部分组首屏）、`shots/version-changes-live-equip-{light,dark}.png`（装备分组）、`shots/version-changes-detail-{light,dark}.png`（详情卡片，夹具数据）、`shots/version-changes-{light,dark}.png`（夹具）。已自查浅/深两套截图，头像与装备图标均正常加载。

## 验证记录（2026-12-31，UI 收尾第三轮）

- 四条并行 lane（worktree + lane/ui-* 分支）合并：推荐阵容详情删顶部指标条、运营攻略默认折叠；总览快捷入口改图标快捷卡、公告与最新公告加类型徽章（`src/newsMeta.ts`）；阵容卡片/表格前四率与登顶率按阈值用 up/down 语义色、侧边栏分组标题加金色圆点与更深的字色；名次分布改堆叠比例条 + 4 列紧凑图例。
- 合并无冲突；`nsh check` 0 类型错误、`nsh build` 通过；全量 `nsh test --target windows --headless` = **41 tests: 41 passed, 0 failed**；主仓截图自查 home / official-detail / comp-detail / news 浅色正常（深色由各 lane 截图验证）。
- 计划文档：`desktop/PLAN-UI-ROUND2.md`。

## 未验证 / 已知限制

- 未在真实 `nsh run` 窗口逐页人工查看（本机此前存在窗口隐藏现象）；未验证真实窗口拖拽、贴边分屏、缩放与字体的真机交互手感（标题栏拖动/双击由 NSH `TitleBar` 原生处理，窗口按钮使用 `windowControl`）。
- 页面淡入（`PageEnter`）与卡片 hover 过渡只在 headless 截图与测试中验证，未在真窗口逐帧检查动画手感；1024 窄窗只覆盖总览、阵容详情、装备详情。
- 未进行屏幕阅读器人工朗读测试；通过语义 Button/Combobox/Select/ToggleGroup、`accessibilityLabel` 和测试选择器保障。
- 移动端、TUI、macOS/Linux 不在本次目标内。
- 第三方数据会变化：推荐阵容数量/tag/图片、上游版本号和统计数字会更新；记录是 2026-12-30 的快照。
- dataj 统计页没有 JSON API，依赖 SSR `initialRows` 解析；页面改版会导致失效（有明确错误提示）。
- 推荐 lineup 的某些套没有 `shareCode` 或没有某等级站位，页面如实显示“无阵容码”/空态，不伪造。
- 公告正文只显示纯文本（HTML 图片不渲染）；列表一次取 30 条，无分页加载更多。
- 检索器当前只支持 AND 组合、基础目标（不含星级/装备数/海克斯轮次等高级规则），与 CLI 基础检索口径一致。
- 收藏只保存在本机（NSH Storage），无云同步；列表页暂未提供直接收藏按钮，需进详情页收藏。
- 个人登录：微信扫码获取二维码与轮询链路已由调研实测；本应用内**真实扫码登录、成功后的个人接口响应**尚未用真实账号验证（测试使用桩数据；成功响应形状来自开源参考实现）。登录会顶掉手机同账号、搜索有限流、可能受账号限制；不做自动对局。
- 个人页默认显示最近约 35 局；单局详情、好友排行、隐藏分未实现；`stat_list` 是否只统计当前赛季、`win_rate` 口径未实测（当前用 top1/top4 与 total 计算吃鸡率/前四率）。
- 个人页截图（`shots/profile-{light,dark}.png`）使用桩数据；头像/段位图/成就图与真实数据的图片域名未实测，加载失败只显示首字或空位，不影响图表。
- 装备/海克斯/羁绊详情依赖已加载的官方赛季资料；该请求失败时仍显示数字与图表，但说明、合成、档位与所属英雄可能缺失。
- 官方没有「每档专属」的羁绊/档位美术（S20 `trait.js` 只有 `picture` / `icon_dark` 两个图片字段且各档相同；官方阵容模拟器与 Riot/TFT 侧也只有通用档位六边形 / 档位色），因此激活档位每行只用通用官方档位六边形 + 阈值数字，见 DESIGN.md 7.7 的实查证据。
- 未实现：maomi 静态页、数据源状态页、Explorer 高级规则编排、阵容对比、个人单局详情/好友排行。
- 对局悬浮窗：历史真机实测非激活浮窗（`activate: false`，`focusable` false / true）收不到鼠标点击，所以窗内依旧只有展示内容、没有任何按钮，切换阵容还得用页面按钮或 `Ctrl+Shift+I`；本轮为实现拖动把窗属性改为 `focusable: true` + `pointerEvents: "auto"`、`activate` 仍保持 `false`（不抢游戏键盘焦点），**鼠标拖动是否真能收到按压要真机确认**——若仍不响应，唯一待改字段是 `openOverlayWindow` 里的 `activate`（改 `true`）；`windowDrag` 只在渲染于悬浮窗自身时打开（页面预览里同一份内容不接管拖动）。窗内「拖动后位置写 `Storage`」在无头宿主只能验证到「读出存档并 clamp 后作为窗口位置」，真实拖动手感与多显示器 clamp 要真机验；悬浮窗状态（是否开启、来源档、当前索引）不写入 `Storage`（只有样式 `golden-cc.overlay-style` 与位置 `golden-cc.overlay-origin` 持久化），重启应用后回到未开启与「强势阵容」第 1 套；`register` 返回 false 时显示的「热键被占用」只在真机出现，headless 宿主里该状态为空；悬浮窗内容与页面预览共用同一份 signal，但两者是各自独立的渲染实例，窗口只在打开期间存在。
- 设置页外观：只在无头 Win32 宿主截图与测试验证，未在真实 `nsh run` 窗口目检点击与方向键手感；「跟随系统」用 `Storage.removeItem` 清偏好，未接 `Storage.on("change")`，另一个窗口/实例改外观不会即时同步；侧边栏「设置」与 AI · MCP 共用 `settings` 图标。

## 参考手册与文件（实际读过）

Skills：
- `E:\Skills_Server\personal\nsh-entry\SKILL.md`
- `E:\Skills_Server\personal\nsh\SKILL.md`、`references/tsx.md`
- `E:\Skills_Server\personal\nsh-ui\SKILL.md`、`references/combobox.md`、`references/components.md`
- `E:\Skills_Server\personal\nsh-design-guides\SKILL.md`、`references/design-guides.md`
- `E:\Skills_Server\personal\nsh-runtime\SKILL.md`、`refs\local-windows-notes.md`
- `E:\Skills_Server\personal\golden-cc\SKILL.md`
- `E:\Skills_Server\projects\tft-companion\tft-companion\SKILL.md`
- `C:\Users\lr\.dsh\skills\magpie-skills\.skills\ui-typography\SKILL.md` 及 `refs/hierarchy.md`、`spacing-reading.md`、`paragraphs.md`、`choosing-fonts.md`、`size-visual-size.md`、`cjk-latin-mixing.md`、`type-scale.md`

在线文档（按需读取）：
- `https://nsh.dev/modules/nsh-desktop.md`（窗口属性、自绘标题栏、windowControl、nsh.json window）
- `https://nsh.dev/elements/title-bar.md`（`TitleBar` 元素）
- `https://nsh.dev/docs/testing-and-trace.md`（网络桩、Storage、选择器）
- `https://nsh.dev/modules/nsh.md`（Storage API）
- `https://nsh.dev/modules/standard-modules.md`（crypto `createHash`）

参考项目（只读）：
- `E:\workspace\golden-cc\src\jcc_cli\sources\dataj.py`、`official.py`、`service.py`（检索器规则与公告签名参考）
- `E:\workspace\golden-cc\src\jcc_cli\formatting.py`（html_to_text 参考）

### 第四轮（官方美术补齐：档位 / 机制 / 托盘）
- 羁绊激活档位：每档改为左图右文——官方羁绊图标（40px，按官方 `color` 着青铜/白银/黄金/棱彩描边）+ 同色阈值徽章 + 说明；`statInfo.ts` 带出每档 `color` / `picture`，快照保留 `color`；新增 `prismatic` 主题 token。
- 版本变动机制条目：去掉自绘齿轮，按归一化名称（等级后缀、密钥/钥匙）匹配官方美术，本地打包 `assets/mechanic-*.png`，缺图回退官方金铲铲 logo；详情弹窗同一组件。
- 系统托盘：`src/tray.ts` 的 `initTray()` 用 `nsh/desktop` 的 `Tray.set` 设置官方金铲铲 logo、tooltip「金铲铲助手」与「显示主窗口 / 退出」菜单，点击显示主窗口；`nsh.json` 加 `icon: assets/jcc-logo.png`。
- 验证：`nsh check` 0 类型错误；`nsh build` 通过；全量 `nsh test --target windows --headless` = **46 tests: 46 passed, 0 failed**。

### 第五轮（官方档位徽章 + 全局实体悬停与弹窗）
- 激活档位：官方阵容工具 SPA 的档位六边形徽章（`game.gtimg.cn/images/jk/synergy-level{1..4}.png`，28×32，青铜/白银/黄金/棱彩）本地打包为 `assets/trait-tier-*.png`；每档 = 官方羁绊图标（档位色描边）+ 官方六边形徽章（门槛数字）+ 说明；棱彩 token 改为官方青绿系。
- 全局实体悬停卡 + 详情弹窗：新增 `src/data/entity.ts`（`resolveEntity` 解析四类实体）、`EntityHover.tsx`、`EntityDialog.tsx`。英雄 / 装备 / 海克斯 / 羁绊在阵容卡片与表格行、阵容详情（棋盘、羁绊、海克斯、装备排行、阶段构筑）、推荐阵容列表与详情、数据检索结果、总览榜单、版本变动卡片、我的数据处：悬停出简介卡（官方图 + 名称 + 类别 + 一句官方描述），点击出详情弹窗（大图、名称、类别、完整描述；羁绊含各档位，装备含合成路径）。资料库列表保持原样（悬浮预览 + 点开详情页）。
- 精简快照 `SLIM_FIELDS.heroes` 补 `skillName` / `skillDesc`，冷启动即可显示英雄技能简介。
- 验证：`nsh check` 0 类型错误；`nsh build` 通过；全量 `nsh test --target windows --headless` = **54 tests: 54 passed, 0 failed**。

### 第六轮（设置页：明暗主题切换）
- 侧边栏「更多」分组在「关于」前新增「设置」入口（图标 `settings`）；`App.tsx` 加 `settings` 路由，启动调用 `initAppearance()`。
- 新页面 `src/pages/SettingsPage.tsx`：只有「外观」一项，`nsh-ui` 的 `ToggleGroup`（outline、sm）三选一「跟随系统 / 浅色 / 深色」+ 一行说明。
- `src/store.ts`：`setAppearance()` 调 `setColorScheme`，浅色/深色写 `Storage("appearance")`，选「跟随系统」删掉该键；`initAppearance()` 启动恢复，没选过沿用 `nsh.json` 的 `appearance: "system"`（`nsh.json` 未改）。
- 新增 `settings.test.tsx` 4 条（行为 3 条 + 浅/深截图 1 条）；截图写 `tmp/round6/`（`tmp/` 已 gitignore，先建目录 `mkdir -p tmp/round6`）。
- 顺带修掉主分支既有的一处类型错误：`StatsDetailGuestHarness.tsx` 里英雄夹具 `price: "5"` 与 `OfficialSeason` 的 `price?: number` 不符，改为 `price: 5`（此前 `nsh check` 会报 1 个 TS2322）。
- 验证：`nsh check` 0 类型错误；`nsh build` 0 警告；全量 `nsh test --target windows --headless` = **62 tests: 62 passed, 0 failed**（原有 58 + 设置页 4；需先有 `shots/` 与 `tmp/round6/` 目录，否则既有截图测试会报路径不存在）。
- 截图自查：`tmp/round6/settings-{light,dark}.png` 与 `settings-{light,dark}-hover.png`。
### 第七轮（详情页返回按钮 + 激活档位官方档位美术）
- 详情页返回按钮：`DetailHero` 左上角返回按钮改为浅色圆底（`bg-hero-foreground`）+ 深色箭头（`iconClass="text-hero-from"`），hover / active 用 `bg-hero-foreground/85` 与 `/70`；hero 在两个主题下都是墨蓝渐变，按钮因此在浅色与深色主题下都清晰可见（`tmp/round6/kda-tiers-{light,dark}.png`、`kda-tiers-light-back-hover.png`）。
- 激活档位：实查确认官方没有「每档专属」羁绊/档位美术（S20 `trait.js` 108 条只有 `picture` / `icon_dark` 且 K/DA 6 档完全相同；官方阵容模拟器只有通用 `synergy-level-{0..4}.png`；Riot/TFT `cdragon/tft` 每条羁绊只有 1 个 `icon`；候选分档 URL 全 404。证据见 DESIGN.md 7.7）。因此每档改为只用官方档位六边形（`assets/trait-tier-*.png`，35×40，门槛数字 `text-sm` 字重 600 压在图上，青铜/白银/黄金 `text-hero-foreground`、棱彩 `text-hero-from`）+ 说明；删掉每行重复的羁绊图与自绘档位色环，`TraitTierBadge` 并入 `TraitTierIcon`，`EntityDialog` 档位行同步；羁绊大图只保留在顶部 hero。
- 借 `StatsDetail.test.tsx` 更新档位断言（35×40、单列对齐、阈值数字落在六边形内、档位色计数不变）；修掉 `StatsDetailGuestHarness.tsx` 里 `price: "5"` 的类型错误。
- 验证：`nsh check` 0 类型错误；`nsh build` 通过；全量 `nsh test --target windows --headless` = **58 tests: 58 passed, 0 failed**。
### 第八轮（统计行按实体归一化：修掉同一实体多行）
- 复现与根因：dataj 四个统计页的 `initialRows` 实测 hero 110 行 / 110 个 `heroId`、equip 139 行 / 139 个 `equipId`、hex 299 行 / 299 个 `hexId`、trait 96 行但只有 48 个 `traitId`。羁绊的行粒度是「羁绊 × 激活档位」（`traitTierId` 就是官方 `trait.js` 的档位条目 id，K/DA 5 行 = 3/5/7/10/15 档），列表按行渲染就把同一羁绊排了多行；`/api/web/stats/{hero,equip,hex,trait}` 与 SSR 同源同行，不是多数据源冲突。数据源自己的羁绊级聚合 `/stats/trait/{traitId}/detail`（K/DA：37909 样本、均排 4.2、前四 56.38、登顶 13.53、出场 1.95）与「按样本加权合并各档」的算法一致（差的 56 样本是数据源省略了出场率 0.00% 的第 5 档）。
- 修法：`src/data/dataj.ts` 的 `fetchStats` 出口统一归一化 `normalizeStatsRows`（一个实体一行：trait 按 `traitId`，hero / equip / hex 按各自 id；样本求和、平均排名 / 前四率 / 登顶率按样本加权、出场率相加；`traitTierId` 保留样本最多档位作检索代表 id，`tiers` 保留每档明细）。`StatsPage` 行 id 改用 `statsRowKey`（`trait-<traitId>`），`Explorer` 羁绊选项用代表档位 id（检索接口实测任意档位 id 结果相同），`Home` 榜单 key 同步；英雄同名不同 `heroId` 是不同棋子，按 id 保留。
- 界面：羁绊列表行副标题显示官方激活门槛（`激活 3 / 5 / 7 / 10 / 13 / 15`）；羁绊详情「激活档位」每档右侧补该档自己的均排与样本（数据源没有该档行时显示「暂无数据」）。
- 新增 `StatsData.test.tsx` 4 条（`normalizeStatsRows` 口径 2 条 + 资料库羁绊列表 / 总览资料榜单 / 数据检索选项 2 条 UI 回归）与 `StatsListHarness.tsx`；`test-fixtures.ts` 的 K/DA 夹具改为真实三档行（含 `traitTierId` 85630101/102/103），旧夹具每羁绊只有一行掩盖了这个 bug。
- 验证：`nsh check` 0 类型错误；`nsh build` 通过；全量 `nsh test --target windows --headless` = **66 tests: 66 passed, 0 failed**。
- 截图自查：`tmp/round7/stats-trait-list-{light,dark}.png`、`stats-trait-search-{light,dark}.png`、`stats-trait-detail-{light,dark}.png`。

## 验证记录（2027-01-01 第三轮，装备速查改两栏）

- 用户看真机截图后要求：留白少 ≠ 把图做大——原矩阵格 86px，一屏只看 7 行要上下滚、放大发糊。
- 装备速查改为「左矩阵 + 右列表」两栏：左栏矩阵格压到 32–56px（默认窗口 44–48px，宽窗放到 56px，一屏看完 11 行不滚动）+ 88px 等宽结果条在矩阵下方、左栏更高时贴栏底；右栏分类 Tabs（一排放不下时横向滚动）+ 搜索 + 2–4 列等宽卡片栅格（48px 图标，区域内部自己滚动）。整页不再纵向滚动，窗口最小宽（1024 逻辑宽，内容区 768）两栏也放得下。
- `EquipQuick.test.tsx` 同步改断言：矩阵宽 < 640、矩阵与卡片并排同屏、结果条到栏底无大空白；新增「默认窗口与最小窗口两栏放得下且整页不滚动」（1280×820 与 1024×680 两档，`EquipQuickHarness` 补上 40px 标题栏与 208px 侧栏占位以还原真实内容区）。`nsh check` 0 类型错误；`nsh test EquipQuick.test.tsx --target windows --headless` = **7 tests: 7 passed**；截图 `tmp/equip-quick-r3-light.png` / `-dark.png`（1280×820）与 `-min.png`（1024×680）自查：无纵向滚动、矩阵与结果条与卡片同屏、无大片空白、图标清晰。

## 验证记录（2027-01-01，工具：装备速查 / 对局悬浮窗）

- 侧栏新增「工具」分组（装备速查 + 悬浮窗），两条 lane 并行实现后合入 main。
- 装备速查：10×10 合成矩阵（基础装备官方图标做表头与左列，交叉格为成品官方图标，对角线同件合成）+ 底部等式结果区（散件 + 散件 = 成品，成品可开装备详情弹窗）；数据只来自官方 `equip.js`；`EquipQuick.test.tsx` 覆盖矩阵与合成结果。
- 对局悬浮窗：真机（主控在 `nsh run`）实测确认 `Window.open` 开窗成功、位置尺寸正确（420×452，主屏右侧留 24px、顶部 80px）、`Ctrl+Shift+O` 显示/隐藏与 `Ctrl+Shift+I` 下一套可用；同时实测非激活浮窗（`activate: false`）收不到鼠标点击 → 悬浮窗改为**纯展示**：窗内去掉上一套 / 下一套 / 关闭按钮，只留官方 logo + 阵容名一行截断 + 当前套数小圆点，其余内容为 4×7 站位棋盘、英雄行（官方头像 44px + 装备图标 16px）、羁绊行（官方图标 26px）。所有可点控制移到「悬浮窗」页面（开关按钮、来源切换、上一套 / 下一套）与两个全局热键。
- 版面：窗高按内容收到 452（上一轮从 596 收窄），棋盘与英雄行、羁绊行填满窗高，无大片空白；窗口属性保持 `level: "floating"` / `frame: "none"` / `focusable: false` / `activate: false`。
- 验证（本 lane）：`nsh check` 0 类型错误；`nsh build` 通过（474.6 KB js、11 assets）；`nsh test Overlay.test.tsx --target windows --headless` = **5 tests: 5 passed, 0 failed**（页面预览与英雄/羁绊图、下一套与上一套轮换、收藏来源切换、收藏空态、满编九人填满窗高 + 截图）。截图另行在深色下自查一次（临时改测试跑完即回滚）。
- 文档：本文件补「工具」章节、悬浮窗与装备速查数据/热键/窗口属性、`capabilities.windows` 对象说明与项目结构；`DESIGN.md` 同步信息架构、两页视觉结构、动效清单与本轮核对。

## 验证记录（2027-01-01，悬浮窗完整面板 + 拖动）

- 样式：`overlayStyle` signal（`strip` / `panel`，默认 `strip`，`Storage("golden-cc.overlay-style")`，`initOverlayStyle()` 在 `overlay.ts` 模块加载时读回）；「悬浮窗」页面控制面板加第二个 `ToggleGroup`（紧凑条 / 完整面板），点击即时生效。
- 完整面板：顶栏多 1–3 个统计数字（均排 / 前四 / 登场，缺字段就不放）+ 同一份英雄行 + 4×7 `Board`（`interactive={false}`）+ 同一份羁绊行；与紧凑条共用同一套数据请求与子组件（`HeroRow` / `TraitRow` / `HeroCell` / `TraitCell`），切样式不重新请求详情、不跳套。
- 拖动：顶栏整条 `desktop={{ windowDrag: true }}`（仅在悬浮窗自身窗口内开启）；窗属性 `movable: true` / `maximizable: false` / `minimizable: false` / `resizable: false` / `focusable: true` / `activate: false` / `pointerEvents: "auto"`；`boundsChange` 与隐藏/关闭时把 origin 写 `Storage("golden-cc.overlay-origin")`，下次打开用它作 `defaultPosition` 并按主屏 `visibleBounds` clamp；样式切换只改高度不改位置。
- 无头验证结论：`nsh test` 里悬浮窗真的能开（`overlayWindowOk()` 为真），`app.window("overlay").state()` 能读到窗口 bounds → 存档 `{x:160,y:120}` 打开后位置就是 `160,120`，再切样式仍是 `160,120`；预览里 `windowDrag` 元素（顶栏整条，宽 = 卡片宽 - 24、贴着卡片顶边）两种样式都在。
- 验证（本 lane）：`nsh check` 0 类型错误；`nsh build` 通过；`nsh test Overlay.test.tsx --target windows --headless` = **10 tests: 10 passed, 0 failed**；截图 `tmp/overlay-r4-strip.png`（紧凑条）与 `tmp/overlay-r4-panel.png`（完整面板：9 英雄 + 装备、4×7 棋盘、3 条激活羁绊、均排 3.70 / 前四 60.7% / 登场 0.3%）自查：版式紧凑、无越界、无大片空白。
- 留给真机：`nsh run` 下鼠标按住顶栏是否真的拖动窗口（若 `activate: false` 下仍收不到按压，把 `openOverlayWindow` 的 `activate` 改 `true`）；拖动结束后的位置落盘与下次打开恢复；跨显示器/分辨率变化的 clamp。

## 验证记录（2027-01-01，悬浮窗完整面板补足信息 + 悬浮窗页重排）

- 悬浮窗页重排（`OverlayPage`）：页头下方一条整行的控制条 `overlay-controls`（官方 logo +「对局悬浮窗」→ 开关按钮 → 样式 `ToggleGroup` → 来源 `ToggleGroup` → `上一套 / 下一套` → 两组键帽 → 状态文案），`flex-wrap` 窄窗换行、**高度不随样式变**；下方 `overlay-body` 是内容行：左边「预览」列（宽 = 该样式窗口宽，`overlaySize()` 按样式返回 520 / 780），右边「阵容卡片」等宽栅格（`min-w-[240px] flex-1` + `repeat(auto-fill, minmax(240px, 1fr))`，内部不再嵌 `Scroll`，整页由外层 `Scroll` 滚动）。放不下时卡片自动落到预览下方（1280 宽下即是此形态）。
- 两种样式不同宽：紧凑条 520（不变），完整面板 780（`OVERLAY_PANEL_WIDTH`）；`overlaySize()` 返回 `{ width: overlayWidth(style), height: 内容量出的高 }`，预览与真实窗共用。`applyOverlayHeight` 现在同时套宽高（`appliedSize` 记宽高两个数，任一变化就 `setBounds`），高度变化后 `fitWindow()` 用 `clampOrigin` 把窗口拉回主屏 `visibleBounds` 内；`boundsChange` 回调同样做 clamp（拖到屏外会被拉回）。
- 完整面板（照 Blitz「选项条 + 多区块」）：
  - 顶栏 = `TierBadge`（官方 `tier`，20px）+ 阵容名 + 「N 人成型」（`battle-builds` 最大 `peopleNum`）+ 阵中羁绊小图标（官方，最多 4 个 20px）+ 4 个统计（`均排 / 前四 / 登顶 / 登场`，补上 `topRate`）+ 页码圆点；整条仍是拖动把手。
  - 选项条 `overlay-tabs`：`速览 / 装备 / 英雄 / 变阵 / 条件`，当前项金色下划线（`border-gold` + `text-gold`），空数据的分区**整个 tab 不出现**，当前分区失效时回退「速览」；分区 `overlayTab` signal 由窗内和预览共用，切分区不重新请求。
  - 速览：英雄行（头像 + 最多 3 件装备）+ 4×7 `Board`（`interactive={false}`）+ 已激活羁绊行（过滤规则不变）。
  - 装备：`/comp/{id}/equips` 按 `sampleCount` 降序前 8（成品/光明/神器，滤掉 `基础装备` 与 `转职纹章`；图标 + 出场占比整数百分比（`playRate`，缺失留空）+ 名字）+ `isCarry/isSubCarry` 的 Carries 卡（头像 + 名字 + 装备图标）。
  - 英雄：`comp.heroes` 顺序（`heroSort`：主C → 核心 → 费用）两列栅格，每行头像 + 名字 + `starBreakdown` 关键星级均排（`playRate >= 1%` 或 1★，最多 3 个）+ `equipCountBreakdown` 样本最多的装备件数；`/comp/{id}/heroes` 返回全量行，按 `heroId` 过滤到本阵容。
  - 变阵：`/comp/{id}/battle-builds` 按 `peopleNum` 分组（降序，最多 4 组），每组取 `sampleCount` 最大的 build：`N 人` + `winRate` + `N 场` + 迷你站位（`Board size=20`，只画 `position` 与星数，不画装备）；`avgPlacement` 为 null 就不显示，不写占位文案。
  - 条件：`conditions`（`type: "hex"`，查 `season.hexes` 拿名字与图标）图标行 + `placementDistribution` 复用 `DistributionBars`；两者都空时这个 tab 不出现。
  - 三份补充数据（`equips` / `heroes` / `battle-builds`）只在完整面板样式下用 `fetchCompPiece` 系列拉取（`pieceKey` 在紧凑条下为 `null`），切样式不重复请求详情、切套只换 key。
- 窗内选项条可点：完整面板窗口 `activate: true`（紧凑条保持 `activate: false`），`setOverlayStyle` 时用 `WindowRef.set({ activate })` 同步；`focusable: true` / `pointerEvents: "auto"` / `movable: true` / `maximizable: false` 等其余属性不变。代价是 `activate: true` 呼出会把键盘焦点给悬浮窗（退出后焦点不回游戏），已接受并记在此。
- 验证：`nsh check` 0 错误；`nsh build` 通过；`nsh test Overlay.test.tsx --target windows --headless` = **12 tests: 12 passed, 0 failed**（新增「分区空数据不出现对应选项」「完整面板高度变化后窗口被拉回屏内」两条，并扩展原完整面板用例覆盖顶栏登顶/成型人数/羁绊小图标、五个分区切换、控制条高度不随样式变化、预览宽 520 ↔ 780）。截图自查 `tmp/overlay-r5-strip.png`、`overlay-r5-panel-quick.png`、`overlay-r5-panel-items.png`、`overlay-r5-panel-comps.png`、`overlay-r5-page.png`。
- 留给真机：① 完整面板 `activate: true` 下窗内 tab 是否真能点（若仍收不到 `onPress`，退路是分区由页面侧 `ToggleGroup` 驱动，窗内 tab 只显示）；② 呼出/隐藏后键盘焦点是否回到游戏；③ 拖动过程中被 clamp 贴边的观感；④ 多显示器/缩放变化下的 clamp；⑤ 深色主题下棋盘与分区区块的对比度。

## 验证记录（2027-01-01，悬浮窗页去预览 + 阵容卡片头像放大）

- 用户原话：「我不需要界面的预览。你界面重新排版一下好吧」「下面那些英雄头像在阵容的时候能大一点，哪怕一排少放几个呢，不然我都看不清楚好吧。」本轮取代上一轮「悬浮窗页重排」里的预览列与 26px 卡片头像。
- `OverlayPage`：整块删掉「预览」（预览标题 + 1:1 `OverlayContent` 预览框 + 预览列容器，`overlay-preview` / `overlay-preview-col` / `overlay-body` 都不再有）；新结构 = 页头 → 控制条 `overlay-controls`（`Panel` 原样，`flex-wrap`，高度固定不随样式变）→ `Scroll`（`flex-1`，区域内部滚动、页面不整体滚）里的 `overlay-comps` 等宽卡片栅格（`repeat(auto-fill, minmax(300px, 1fr))` + `gap: 12`，1280 宽 3 列、1024 宽 2 列，铺满内容区整行）。加载中 `Spinner`、空态 `EmptyHint`（「还没有收藏阵容」/「暂无阵容」）由页面自己给（之前靠预览里的空态）。
- 页面补 `overlayCount` 与索引 clamp 的 `effect`：之前这两个值只由预览里的 `OverlayContent` 写入，去掉预览后「上一套 / 下一套」会一直禁用、`Ctrl+Shift+I` 也轮不动。
- 阵容卡片：官方头像从 26px 放大到 48px（六边形内可见图像 44px），卡内固定 5 列英雄栅格（`repeat(5, minmax(0, 1fr))`，列间距 4px，行高 55px × 2 行 = `CARD_HERO_HEIGHT` 114），最多 10 人（10 人两行 5+5、9 人 5+4，换行不留空列）；卡片等宽等高（行内对齐），头像恒在自己的格内不溢出卡片也不被窗口右缘裁；卡内文字仍只有阵容名一行截断；点击切套，当前套 `border-gold bg-gold/10` 并加 `selected`（无障碍 state 也报出当前套）。
- 悬浮窗本体（紧凑条 / 完整面板 / 选项条 / 拖动 / 位置记忆 / 宽度 520 ↔ 780 / 高度 clamp）本轮一律没动。
- 测试：预览没了以后，紧凑条 / 完整面板 / 分区切换的覆盖改用新的测试宿主 `OverlayContentHarness.tsx`（按当前样式宽度渲染 `OverlayContent`，`testID="overlay-host"`）；窗口尺寸与位置仍用 `app.window("overlay").state()` 验；OverlayPage 断言 = 没有「预览」文案与预览节点、控制条在卡片上方、卡片栅格铺满整行且等高、卡片头像 ≥44px 且每行 5 个（9 人 5+4）、不越界不被裁、点卡片 / 上一套 / 下一套切当前套。
- 验证：`nsh check` 0 类型错误；`nsh build` 通过（530.3 KB js、11 assets）；`nsh test Overlay.test.tsx --target windows --headless` = **14 tests: 14 passed, 0 failed**。截图自查 `tmp/overlay-r6-page-strip.png`、`tmp/overlay-r6-page-panel.png`、`tmp/overlay-r6-card.png`（1024 宽 2 列近看）、`tmp/overlay-r6-content-strip.png`、`tmp/overlay-r6-content-wide.png`、`tmp/overlay-r6-content-panel-*.png`：页面无预览、控制条高度不随样式变、卡片铺满整行、48px 头像清晰、棋盘与分区区块无越界。
- 留给真机：① 卡片在真实数据（6 套 + 满编 9–10 人）下的观感与滚动（夹具只有 3 套、9 人）；② 深色主题下卡片与当前套金边的对比度；③ 窗口在最小宽（1024 逻辑宽）下的 2 列栅格与滚动条手感；④ 上一轮遗留的完整面板 `activate: true` 窗内 tab 点击、呼出焦点、拖动与 clamp 仍待真机。

## 验证记录（2027-01-01，悬浮窗完整面板速览双栏改版｜第一版，已被「照参考图修版」与审查修复取代）

> 第一版记录：左栏 300、右栏 438、核心行带 `border-b`、装备优先级叠图标，这些布局与尺寸都已被后面的修版改掉，当前实现见本文件上方「悬浮窗 完整面板」段落与 `DESIGN.md` §7.15 / §7.16。

- 用户给了参考图（MetaTFT 阵容详情 Quick Start）与现状图，原话「照着做吧」「这块排版布局乱乱的」；本轮只动完整面板的速览与核心行，紧凑条、装备 / 英雄 / 变阵 / 条件四个分区、选项条、顶栏、拖动与窗口属性一律没动。
- 核心行：带名字的英雄行从速览分区提到分区选项条上方（`overlay-heroes`，所有分区共用，`border-b` 收尾），沿用 `w-11` 格 + 42px 六边形头像 + 11px 名字 + 12px 装备，10 人一行不越卡片右缘。
- 速览双栏（`overlay-quick`）：左栏定宽 300（`overlay-quick-left`）、右栏 `flex-1 min-w-0`（`overlay-quick-right`），栏间距 16、块间距 8。左栏＝变阵（`battle-builds` 每组一行「N 人成型 · 胜率 X% · 样本 Y」+ 该组最佳 build 的 32px 头像横排）+ 制胜条件（`border-t` 分隔，小标题「制胜条件」+ 副标题「条件强化与关键羁绊」，条件 hex 26px `GameIcon` + 名字，激活羁绊复用 `TraitCell`）；任一块无数据不渲染。右栏＝ 4×7 `Board`（`interactive={false}`，随右栏宽度缩到约 51px 格子，不再铺满整窗）+ 棋盘下并排两块各占一半：装备优先级（图标 + `×N`，不带名字）与主C单位（头像 + 名字 + 3 件装备的竖卡，可换行）。
- 数据源没有升级节奏 / 经济 / 前期过渡阵容（r5 已查证），速览不伪造这三块。
- 测试：`Overlay.test.tsx` 的面板速览用例改成双栏断言（核心行在选项条上方、左栏 300、栏间距 16、棋盘在右栏内且远窄于卡片、变阵与装备优先级/主C 的文案与图片数），新增「速览缺变阵与制胜条件数据时两块都不渲染」，780 宽用例补双栏、10 人核心行单行与所有图片都在卡片内；页面相关用例未改。
- 验证：`nsh check` 0 类型错误；`nsh build` 通过（543.0 KB js、11 assets）；`nsh test Overlay.test.tsx --target windows --headless` = **15 tests: 15 passed, 0 failed**。截图自查 `tmp/round7/quick-light.png`、`quick-dark.png`、`quick-items.png`、`quick-bare.png`、`quick-comps.png`、`quick-units.png`：双栏对齐、无重叠无裁切、棋盘尺寸克制、其它分区仍带核心行。
- 留给真机：① 真实数据下多组变阵（每组 10 个头像）在 300 左栏里的换行，与 3–4 个主C在半个右栏里的换行；② 完整面板 `activate: true` 窗内 tab 点击、呼出焦点、拖动与 clamp 同上轮遗留。

## 验证记录（2027-01-01，悬浮窗完整面板速览照参考图修版）

- 用户看了真机截图说「排版布局跟参考图不一样」，本轮只重排完整面板的头部、选项条与速览双栏：头部拆成标题行 + 核心横带（左 40px 核心行 / 右四统计）、选项条换圆角底块（当前项 `rounded-lg bg-muted`）、左栏定宽 348、变阵条目改两行紧凑条目（去掉「胜率 —」，10 个头像单行不换行）、制胜条件改 3 列小卡片网格、装备优先级改 5 列图标网格（`×N` 叠左上角）、主C 单位改横排卡片 + 副标题。其它分区、紧凑条、`OverlayPage` / `CompCard` / `Board` / data 层一律没动。
- 所有尺寸与间距抽成 `QUICK_*` 常量；数据源没有的 leveling / gold / 前期阵容仍不做。
- 测试：新增「真实形态速览」用例（10 人核心、4 组变阵含 10 人组且 `winRate: null`、10 件装备、2 个主C）断言头部两行、核心行单行不裁切、变阵头像各在同一行且在左栏内、全页无「—」、装备优先级 5 个一行、主C 横排、区间不重叠、所有图片在卡片内；原面板用例同步新结构与左栏 348。
- 验证：`nsh check` 0 类型错误；`nsh build` 通过（550.9 KB js、11 assets）；`nsh test Overlay.test.tsx --target windows --headless` = **16 tests: 16 passed, 0 failed**。截图 `tmp/round7/quick2-light.png`、`quick2-dark.png`（真实形态夹具）逐块对照参考图已核对。
- 留给真机：① `×N` 叠在图标左上角的小字在真机分辨率下的观感；② 3–4 个主C / 更多变阵组时的换行；③ 完整面板 `activate: true` 窗内 tab 点击、呼出焦点、拖动与 clamp 同上轮遗留。

## 验证记录（2027-01-01，审查 3 条 🟡 修复：`×N` 不压图标不溢列 / 文档消歧 / 超 10 人兜底）

- 装备优先级小格由「绝对定位叠在图标左上角」改成纵向堆叠：小格高 = 标签行 12（`QUICK_PRIORITY_LABEL_LINE`）+ 图标 32，标签（`overlay-quick-priority-count`）在上、图标（`overlay-quick-priority-icon`）在下，零重叠；标签宽改 `w-full … truncate` 跟列宽（不再写死 40，右栏 394 时列宽约 34px 不溢列），字色由金色改 `text-foreground`（浅色主题下也看得清）；`×N` 数字去掉千分位（万以上仍压缩成「万」），4 位样本数在列宽里完整显示；样例数缺失时用等高空行占位保持同排基线。
- 超过 10 个英雄兜底：变阵条目只渲染前 10 个头像（`QUICK_BUILD_HERO_LIMIT`），行尾补 `+N`（`overlay-quick-build-extra`，`text-[10px]` 次要色、`flex-none` 不换行）；核心行同样最多 10 个（`CORE_LIMIT`，`HeroRow` 加 `limit` / `nowrap`）；`CoreBand` 的 `border-b` 去掉，唯一分隔线留在 `overlay-tabs` 下方。
- 文档消歧：`DESIGN.md` §7.14 与本节第一版记录都标明是历史第一版、已被取代；右栏宽度按测试实测改为 394。
- 测试：真实形态速览用例对每个装备优先级小格断言标签 frame 下沿 ≤ 图标 frame 上沿、标签与图标都在自己 tile 内；新增「超过 10 个英雄时变阵头像截到 10 个带 +N、核心行也截到 10 个」（13 人 build + 11 人核心，断言核心行 10 个不裁切、变阵行 10 张图、`+3` 在左栏内且在同一行）。
- 验证：`nsh check` 0 类型错误；`nsh build` 通过；`nsh test Overlay.test.tsx --target windows --headless` = **17 tests: 17 passed, 0 failed**。截图 `tmp/round7/quick3-light.png`、`quick3-dark.png`：`×N` 在图标上方、不压图不越列。
- 留给真机：① 窗口高度 clamp（`overlay.ts`）本轮未做；② `×N` 10px 小字与长数字 `truncate` 在真机分辨率下的观感；③ 3–4 个主C / 更多变阵组的换行、`activate: true` 窗内 tab 点击与焦点同上轮遗留。

## 验证记录（2027-01-01，速览修版 2：装备数字换 `playRate` 百分比 + 各区块对齐）

- 用户原话：「一个装备有3000多个吗？你那3000多个什么意思？」「位置，一块高一块低，有的地方高，有的地方低，有的位置摆放也不正确」「对着抄」。
- 装备数字：速览装备优先级的 `×4426` 是 `sampleCount`（场次样本），不是优先级 → 改成 `playRate` 的整数百分比（`62%`，钳 0–100，`tabular-nums`），10px 前景色小字仍排在 32px 图标上方独立一行（tile 44 = 标签行 12 + 图标 32，零重叠）；`playRate` 缺失时不放数字、只用等高空行占位。完整面板「装备」分区里的 `PriorityCell` 同步把 `×N` 换成同一个百分比（`overlay-priority-rate`），只换数字、布局没动；速览正文不再出现 `×`。
- 变阵条目行 1 两端对齐：左「N 人成型」（`overlay-quick-build-people`）+ 右对齐「样本 X · 胜率 Y%」（`overlay-quick-build-meta`，`winRate` 缺就只显示样本，去掉「均排」前缀），各行左端同一 x、右端统一贴左栏右缘。
- 制胜条件改固定 3 列等宽网格 + 卡片定高 `QUICK_WIN_CARD_HEIGHT` 40，hex 行与羁绊行同列同宽等高。
- 右栏下部两块改 `QuickLower`（2 列等宽 `grid`，单块时退 1 列占满）：两块等高、标题 / 副标题 / 内容起始 y 三线对齐；主C 单位改等宽卡片网格（最多 2 列，卡片 `w-full`，名字 `truncate`）。
- 头部四统计与核心行仍垂直居中、`CoreBand` 无 `border-b`；其它分区、紧凑条、`OverlayPage` / `CompCard` / `Board` / data 层未动；尺寸间距仍是常量（新增 `QUICK_WIN_CARD_HEIGHT` / `QUICK_CARRY_COLUMNS` / `QUICK_LOWER_COLUMNS` / `RATE_MAX`）。
- 测试：真机形态夹具 `realEquips` 补上 `playRate`；真实形态速览用例补断言——变阵「N 人成型」x 都等于左栏 x、meta 右缘贴左栏右缘且与左文同一行、制胜条件 hex 与羁绊同列 x/宽一致且 6 卡同高、右栏两块标题 y 与内容起始 y 相同且等宽等高、主C 两卡等宽等高、`overlay-quick-priority-count` = `62%…19%`、速览正文不匹配 `/×\s*\d/`；原面板用例的 `×2675` / `×2,675` 断言改成 `60%` 且不含 `×`。
- 验证：`nsh check` 0 类型错误；`nsh build` 通过（552.5 KB js、11 assets）；`nsh test Overlay.test.tsx --target windows --headless` = **17 tests: 17 passed, 0 failed**。截图 `tmp/round7/quick4-light.png`、`quick4-dark.png` 对照参考图逐块核对通过。
- 留给真机：① 窗口高度 clamp（`overlay.ts`）仍未做；② 10px 百分比小字在真机分辨率下的观感；③ 3–4 个主C（最多 2 列自动换行）、更多变阵组、`activate: true` 窗内 tab 点击与焦点同上轮遗留。
