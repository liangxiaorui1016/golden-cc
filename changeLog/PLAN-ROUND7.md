# 金铲铲助手 · 第 7 轮（2027-01-01 下午）

用户给了四张图（原文：「照着做吧」「这块排版布局乱乱的」「有些超出的地方」）：

1. 参考图（要做成的效果，MetaTFT 阵容详情 Quick Start）：`C:\Users\lr\AppData\Roaming\alma\attachments\0b3a151e9e03cd14\image.png`（本地也有 `refs/overlay/metatft-app-comp-details.png`）
2. 我们现在（悬浮窗「完整面板」速览页）：`C:\Users\lr\AppData\Roaming\alma\attachments\749d6e332f86c45d\image.png`
3. 乱（悬浮窗页控制条）：`C:\Users\lr\AppData\Roaming\alma\attachments\5e4fd754b93267b4\image.png`
4. 溢出（阵容排行卡片里的「+3」「+1」被卡片右边裁掉、最后一个头像被切）：`C:\Users\lr\AppData\Roaming\alma\attachments\e90e75cefc5e30cc\image.png`

参考图结构（MetaTFT Quick Start）：顶栏 = Tier + 阵容名 + 右上统计；下面「Core」一行核心英雄头像（名字在下、装备贴底）；tabs；正文双栏——左栏：变式列表（每行「Avg Place / 场数」+ 一排小头像）+「Win Conditions」块；右栏：棋盘（紧凑）+「Item Priority」（装备图标 ×N）+「Carry Units」（主C头像 + 装备）。

我们数据源没有 leveling / gold / 前期阵容（r5 已查证），**不伪造、不做这两块**；其余用现有真实数据填进同样的双栏位置。

---

## lane A · 悬浮窗「完整面板」速览改版（主 lane）

worktree：`E:\workspace\golden-cc-wt-r7a`，分支 `lane/quickview`
负责文件：`src/components/overlay/OverlayContent.tsx`（可新增 `src/components/overlay/*.tsx`）、`OverlayContentHarness.tsx`、`Overlay.test.tsx`、`desktop/DESIGN.md`、`desktop/README.md`（只改对应段落）。

### 结构（panel 样式，780 宽）

1. **顶栏 `OverlayTopBar` 不动**（TierBadge + 阵容名 + 「N 人成型」+ 羁绊小图 + 四统计 + 圆点）。
2. **核心行**：从速览里提出来，放到 `PanelTabs` 上面（所有 tab 共用，照参考图）。全部阵容英雄（最多 10 个）一行，沿用 hex `HeroPortrait`（不要改成方形，保持现有视觉语言；尺寸约 44，名字小字在下、装备贴底）。10 个必须一行放得下、不裁切。
3. **`PanelTabs` 不动**（labels / testID `overlay-tab-quick` 等保持）。
4. **速览 tab 正文 = 双栏**（左定宽约 300、右自适应，gap 16；参考图左右比例）：
   - 左栏：
     - **变阵**（数据 `buildsRes` → `buildGroups`）：每组一行——「N 人成型 · 胜率 X% · 样本 Y」+ 该组最佳 build 的英雄小头像横排（约 32，自动换行）。无数据整块不渲染。
     - **制胜条件**（照参考图 Win Conditions 槽位）：条件 hex（`conditionHexes`，用 `GameIcon`）+ 激活羁绊（`overlayTraits`，沿用 `TraitCell` 的激活数 + 档位刻度）。两者都空则整块不渲染。块内小标题「制胜条件」，副标题一行小字（如「条件强化与关键羁绊」）。
   - 右栏：
     - **棋盘**：`Board units={units()} season={season()} interactive={false}`，宽度受右栏约束自动缩到约 46–52 的格子（不要再铺满整窗变成以前那种超大盘）。
     - 棋盘下两块并排（各占一半）：
       - **装备优先级**（`itemPriority`）：装备图标 + `×N`（紧凑，不带名字；名字在装备 tab 里保留）。
       - **主C单位**（`carries`）：头像 + 3 件装备（竖卡、可换行）。
5. 其它 tab（装备 / 英雄 / 变阵 / 条件）内容与空数据隐藏逻辑**不动**。
6. 保持「780 宽下所有图片都在卡片内、卡片不裁切」这一现有不变量。

### 测试 / 验证

- 改 `Overlay.test.tsx` 里速览 / 完整面板相关断言（`overlay-quick`、`overlay-heroes`、`overlay-board`、`overlay-traits` 等的结构变了要同步）；补：核心行显示全部英雄、双栏存在（变阵块 / 制胜条件块 / 装备优先级 / 主C 块）、无数据时对应块不出现、棋盘和所有图片在 780 卡片内。
- 只跑 `nsh test Overlay.test.tsx --target windows --headless`（`nsh check` 0 错、`nsh build` 过）。**禁止全量、禁止 screenshots.test.tsx**。
- 截图自查：`tmp/round7/quick-*.png`（速览 + 一个其它 tab），自己 Read 核对双栏对齐、无重叠无裁切。
- README / DESIGN 对应段落同步。

---

## lane B · 悬浮窗页控制条重排

worktree：`E:\workspace\golden-cc-wt-r7b`，分支 `lane/overlay-page`
负责文件：`src/pages/OverlayPage.tsx`、新增 `desktop/overlay-page.test.tsx`、`desktop/DESIGN.md` / `README.md`（只改对应段落）。
**不要改 `Overlay.test.tsx`**（lane A 在改）。现有 Overlay.test.tsx 里的页面测试必须继续通过——保留：testID `overlay-controls` / `overlay-comps`、`label:悬浮窗开关`、`label:上一套阵容` / `label:下一套阵容`、文本「对局悬浮窗」「关闭悬浮窗」「开启悬浮窗」、不出现「预览」。

现状问题（图 3）：一行里挤了 6 组控件（logo+标题、开启按钮、样式切换、来源切换、上一套/下一套、快捷键），两个 `ToggleGroup` 长得一样没标签，快捷键键帽掉到第二行像散落的说明，和页头「悬浮窗」还重复。

新布局（用 `nsh-ui` + 现有 `src/ui/*` + theme token；先读 `E:\Skills_Server\personal\nsh-design-guides` 的 SKILL.md 和 `references/design-guides.md` 的 Visual language / Layout patterns / Alignment details / Interface language 节，以及 `nsh-ui` SKILL.md 相关组件）：

- 控制条 Panel 内分三层，用 `border-t` 分隔：
  1. **主操作行**：左 logo + 「对局悬浮窗」，右 `开启/关闭悬浮窗` 主按钮。
  2. **选项行**：三组带小标题（text-xs muted）的控件横排且对齐基线——「样式」`ToggleGroup`（紧凑条 / 完整面板）、「阵容来源」`ToggleGroup`（强势阵容 / 我的收藏）、「切换阵容」上一套 / 下一套 + 「第 N / 共 M 套」小字。
  3. **快捷键行**：`显示/隐藏` + `KbdGroup`、`下一套` + `KbdGroup`；右侧放 `statusText()`（悬浮窗不可用 / 热键被占用）。
- 各控件高度统一、组间距一致；窄窗口只允许整组换行，不允许键帽单独掉行。
- 卡片网格区域（`overlay-comps`）其它不动。

验证：`nsh test overlay-page.test.tsx Overlay.test.tsx --target windows --headless`（新测试覆盖标签存在、快捷键行在选项行下、控件都在面板内不越界），`nsh check` / `nsh build`。截图 `tmp/round7/overlay-page-*.png` 自查。**禁止全量**。

---

## lane C · 阵容卡片溢出修复

worktree：`E:\workspace\golden-cc-wt-r7c`，分支 `lane/comp-card`
负责文件：`src/components/CompCard.tsx`、新增 `desktop/comp-card.test.tsx` + `CompCardHarness.tsx`（或复用 `TierBadgeHarness.tsx` 思路）、`desktop/DESIGN.md`（对应段落）。

根因（已核对）：卡片 `min-w-[480px] p-4` → 最小内容宽 448；头像行是 7×56 + 6×7 + `+N` 方块 64 = 498 > 448，`flex-row` 不换行 → 第 7 个头像和「+N」被卡片右边裁掉（图 4 两张卡都能看到；首页 / 检索 / 推荐用同一组件同样受影响）。另外 `+N` 方块 `h-16 w-16`(64) 和 56 的头像尺寸本来就不匹配。

要求：

- 用「宽度预算」的方式从根上修：让「N 个头像 + 间距 + `+N` 方块」的固定宽度 ≤ 卡片最小内容宽（448），尺寸/间距抽成常量，`+N` 方块的宽高与头像占位一致（hex 用同一高度比）。保留 7 个 + `+N` 的展示方式（或 6+`+N`，只要固定不溢出、观感不挤）。
- 确保 1280 窗口两列布局（卡片约 500 宽）和最小宽 480 两种情况下，所有头像 / `+N` / 羁绊图标 / 文字都落在卡片框内。
- 新增测试：挂 `CompCard`（10 人 + 9 人 + 有大量羁绊的 fixture），卡片固定 480 宽和 2 列宽两种，断言每个子图片与 `+N` 元素 frame 都在卡片 frame 内、纵向不越界；`nsh test comp-card.test.tsx --target windows --headless` + 回归 `TierBadge.test.tsx`（它会挂 CompCard）。`nsh check` / `nsh build`。
- 截图 `tmp/round7/compcard-*.png` 自查。**禁止全量**。

---

## 公共硬规则（每条 lane 的 prompt 都要写）

- 先读技能：`E:\Skills_Server\personal\nsh-entry\SKILL.md`（按需读 nsh / nsh-ui / nsh-design-guides / nsh-runtime），改 UI 前读 `nsh-design-guides/references/design-guides.md` 对应章节。
- 代码零注释（新增代码不写任何注释）；颜色只用 theme token，不写颜色字面量；不新增依赖、不新增外链域名；中文文案；不改 `nsh.json`、不改 data 层、不动 Board / 装备速查 / EntityDialog。
- 验证只跑指定测试文件：`nsh test <文件>.test.tsx --target windows --headless`；**禁止 `nsh test` 全量、禁止 `--changed`、禁止 screenshots.test.tsx、禁止起可见窗口抢前台焦点**，测完关进程。
- Bash 超时上限 600000ms、BashOutput block 上限 60000ms；长输出落盘只回读摘要；python 用 `python -X utf8`，多行用 heredoc；不写 /tmp 路径。
- 磁盘找文件先 everything-search MCP；联网先 magpie MCP（都不可用再退回并说明）。
- 只在各自分支 commit（中文 commit message，末尾空行 `Powered-by: Alma <https://alma.now>`），不 push、不改 main；不要动 `refs/`（未跟踪）和 `desktop/tmp/` 里的旧文件。

## 合并后（主控）

- 我合并三条 lane → `nsh check` / `nsh build` → 定向跑 `Overlay.test.tsx`、`overlay-page.test.tsx`、`comp-card.test.tsx`、`TierBadge.test.tsx`、`App.test.tsx`（合并进 main 前全量一次，按需）→ 自己看截图 → 审查子代理 → 推送 → 删 worktree / 分支 / 中间产物。

---

# 修版（2027-01-01 13:56，用户反馈「排版布局跟参考图不一样」）

用户截图（我们现在的速览，真实数据）：`C:\Users\lr\AppData\Roaming\alma\attachments\a416538f2d60d4fb\image.png`
参考图：`C:\Users\lr\AppData\Roaming\alma\attachments\0b3a151e9e03cd14\image.png`

对照参考图，当前版差在这些地方（逐条改）：

1. **头部横带**：参考图 = 标题行（只有梯队 + 名字 + 右上小徽章）→ 下一行「Core 核心行（左）+ 四统计（右，与核心行同一横带、垂直居中）」→ 分区选项条。现在把四统计挤在标题行里、核心行独占一行。
   - 顶栏（panel）只留 TierBadge + 阵容名 + 「N 人成型」+ 羁绊小图 + 圆点，不再放统计。
   - 新「核心横带」：左 = 核心行（全部英雄 hex 40px，名字在下、装备贴底，单行不换行不裁切）；右 = 四统计（StatCell 一行）。
2. **分区选项条样式**：参考图是当前项有圆角底色块、其余次要色；我们用金色下划线。改成：整条 `flex-row gap-1 border-b border-border`，当前 tab `rounded-lg bg-muted` + 文字加粗 `text-foreground`，未选 `text-muted-foreground`。testID 不变。
3. **左栏宽度与条目样式**（最大差异）：参考图左栏约占 47%（≈350px），「Early」列表每条 = 一行文字（Avg Place: 2.37 (282 boards)，右端灰色提示）+ **一行 5 个小方图标**，条目之间无边框、很紧凑。我们现在是 4 个高块（大字「N 人成型」+ 32px 头像换行成两排），把左栏撑到跟右栏不成比例，还出现「胜率 —」。
   - 左栏定宽 348；每条变阵改两行：行 1 左「N 人成型 · 样本 X」（有 `avgPlacement` 时前插「均排 Y」）右对齐次要色「胜率 Z%」（null 就整段不出现，**禁止「—」占位**）；行 2 = 该 build 全部英雄小头像（hex 26–28px、gap 4）**单行排完不换行**（10 个也要塞得下）。
   - 条目无边框背景、间距 12–14。
4. **制胜条件**：标题 + 副标题保留，内容改成参考图 Win Conditions 那种**小卡片网格**（3–4 列，每张卡 `rounded-lg border border-border bg-background`：条件 hex 用 GameIcon，羁绊用 TraitIcon + 激活数 / 名字 小字），不要现在横排的大号 TraitCell。
5. **右栏下部两块**：
   - 装备优先级：标题 + 副标题「优先给主C的装备」+ **图标网格每行 5 个**（图标 32，`×N` 金色小字叠在图标左上角，不带名字）。现在 2 列竖排 10 行太占高。
   - 主C单位：标题 + 副标题「终局装备持有者」+ **横排卡片**（头像 44 + 名字 + 3 件装备），无主C 整块不渲染。
6. **不做**：leveling / gold / 前期阵容 / 参考图左上 Early-Levels-Flex 子选项条（无数据，不伪造）。
7. 其它 tab 内容、紧凑条、tab 归位、`onLayout` 高回报、780 宽所有图片在卡片内 保持。

测试：新增/改一个「真实形态」夹具（10 人核心、4 组变阵含 10 人组且 winRate=null、10 个装备、2 个主C）断言：核心行 10 个头像同 y 且不裁切；变阵条目头像全在同一行同一 y、在左栏内；页面不出现「—」；装备优先级 5 个一行；主C 卡横排；区间无重叠。截图 `tmp/round7/quick2-*.png`（浅/深）自查。

---

# 修版 2（2027-01-01 14:27，用户反馈两点：装备数字没意义、位置高低不齐）

1. **装备优先级里的「×4426」看不懂**：那是 `equips[].sampleCount`（携带该装备的场次样本数），不是优先级；参考图的 `×5/×3` 是上榜棋盘里用它的次数（个位数），我们数据没有这种计数 → 不能照搬。改成有意义的**出场占比**：`playRate` 的整数百分比（如 `60%`），小字放图标上方；`playRate` 缺失就不放数字（不写「—」）。完整面板「装备」分区里的 `×N` 同样改 `playRate` 百分比。
2. **位置/对齐**：
   - 变阵条目行 1 现在有的带「均排」有的不带 → 文字起点参差。统一成：左固定「N 人成型」，右固定「样本 X · 胜率 Y%」（胜率缺失只显示样本，不显示均排）；各行文字左端同一 x、右端同一 x。
   - 制胜条件卡片：现在是 flex 换行导致两行列宽不一致（第 1 张窄）。改**固定 3 列等宽网格**（`minmax(0,1fr)`），两行同列对齐、卡片等高。
   - 右栏下方「装备优先级」「主C单位」两块：用 2 列等宽 grid，标题、副标题、内容起始 y 三线对齐（同一结构），两块等高（items-stretch），主C卡等宽。
   - 头部四统计与核心行垂直居中、四项间距一致。
   - 检查其它可见区块（tabs、核心行头像与名字、棋盘）不出现一高一低。
3. 其它不动；测试加断言：变阵各行「N 人成型」x 相同；制胜条件两行同列 x 一致且等宽；右栏两块标题 y 同、内容起始 y 同；速览不出现 `×` 加 4 位数的样本数，出现百分比。

---

# 修版 3（2027-01-01 14:47，用户三个点，全部先核实再改）

## 1. 装备优先级：数据从哪来、为什么上面 9 个下面 10 个 → 改成「上面那 9 件拆散件」

实测（主控已拉实时数据核对）：
- 上面站位/主C 的装备来自 `comp` 详情 `equips`（琴女17 = 9 项：蒙多医生 3 件、娑娜 3 件、史密奇 3 件，就是游戏内阵容的固定出装）。
- 现在速览「装备优先级」取的是 `/comp/{id}/equips` 按 `sampleCount` 前 10 的排行（69 行里取 10），跟上面 9 件不是一套 —— 这就是 9 和 10 对不上的原因，**删掉这个来源**。

改法（用户已确认的算法）：
- 只取 `comp.equips` 那 9 件（含 heroId/equipId），用官方赛季 `season.equips[equipId]` 的 `synthesis1` / `synthesis2` 拆成两件**基础装备**，按基础装备计数，次数降序；同次数按基础装备官方 id 升序。
- 显示基础装备官方图标 + `×次数`（个位数）；一个都拆不出来时整块不渲染。
- 琴女17 预期结果（先写进测试）：女神之泪×4、巨人腰带×3、负极斗篷×3、反曲之弓×2、无用大棒×2、锁子甲×2、暴风之剑×1、拳套×1。
- 官方 dataj equipId 与官方赛季 equip id 同号（2022 蓝霸符、2025 振奋盔甲…已核对）；`synthesis1/2` 为 "0"/空 的（部分纹章/神器）跳过不参与统计。

## 2. 主C 单位：核实是 1 个还是 2 个还是 3 个

主控已拉实时数据（`comp/rank` 35 套 + `comp/150`）：
- 旗标字段 `heroes[].isCarry` / `isSubCarry` / `isCore`；琴女17：只有 1 个 isCarry（娑娜），0 个 isSubCarry。
- 35 套里：24 套 = 1 主C + 1 副C、7 套 = 只有 1 主C、4 套 = 1 个都没有。
- 让子代理独立核实这两条，并核实速览的 `carries()` 取人逻辑有没有 bug（用户之前截图里出现过 2 张卡：娑娜 + 卡莎；当前数据琴女17 没有卡莎，查清原因）。
- 按核实结果展示：isCarry 打「主C」小标、isSubCarry 打「副C」小标（数据最多 2 张卡，不硬凑 3 个）；两者都没有时整块不渲染。

## 3. Leveling 块（参考图右侧中间那块，之前没做）

照参考图画：右栏棋盘下方居中标题「Leveling: Fast 10」+ 副标题「Try to reach Lvl 10 as soon as possible.」+ 一行 8 列（Lvl 2 … Lvl 9），每列：等级 + 回合（1-3 / 1-4 / 2-1 / 2-5 / 3-2 / 3-5 / 4-2 / 5-1）+ 金币小图标 + 数字。

数据来源必须先核实（不允许编）：
- dataj 无 leveling/levels/stage/guide 等端点（全部 404，已探）；comp 详情也没有升级字段。
- 公开资料（Blitz/MetaTFT 同款 widget）：这张表是通用「Fast 10」升级节奏（Lvl 2 1-3、Lvl 3 1-4、Lvl 4 2-1、Lvl 5 2-5、Lvl 6 3-2、Lvl 7 3-5、Lvl 8 4-2、Lvl 9 5-1），后面金币数是各平台自己算的经济建议（每套不同，我们的数据源没有）。
- 让子代理查官方数据（basicConfig / config.js / 官方 js 里有没有升级经验表）→ 用官方升级经验表（每级所需经验/累计）换算金币列（1 金币 = 1 经验），查不到就用公开一致的经验表并在 DESIGN 写明来源；节奏表用上面这套常量，DESIGN 里注明「Fast 10 通用节奏（公开攻略/Blitz 同款），金币=官方升级经验表累计值，非平台私有经济建议」。
