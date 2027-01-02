# AI 分析结果「图片化」效果图 · 说明

效果图：`changeLog/ai-result-mockup.html`（单文件，内联 CSS，无第三方库；双击即可在浏览器打开，顶部切换方案，也可用 `#A` / `#B` / `#C` 直达）。

示例数据口径对齐应用：均排 3–5、前四率 40–65%、出场率 0–35%、名称全部取当前正式版 S20 的真实英雄 / 装备 / 海克斯名称。
版本按官方 `basicConfig.js`（mode 19 / season S20）+ `versiondataconfig.js` 的 `is_newest_version=1` 条目取到 **19.19.4 · 2026-12-23 · 棱彩音乐盛典**。

## 三套方案

| 方案 | 一句话定位 |
| --- | --- |
| **A · 数据墙** | 一屏密排：左边 Top5 阵容行（头像 / 强度条 / sparkline / 均排 / 前四 / 出场 / 涨跌），右边装备分配、海克斯三节点、上人口节奏，几乎无留白。 |
| **B · 英雄海报** | 拿主C官方原画当海报，叠强度环扇形与三项关键数字，右侧装备分配 + 海克斯，底部 Top5 条；最能满足「很精美的图片」。 |
| **C · 复盘时间轴** | 近 10 局名次柱状图 + 均排虚线，配过渡上人口折线与海克斯节点，底部 Top5 条；适合「对局复盘 / 过渡与节奏」两个技能。 |

图表全部是手写 SVG / CSS：sparkline（折线 + 面积）、强度条、环形强度、上人口阶梯折线、名次柱状图 + 均值虚线；没有引任何图表库。

## 用到的数据字段（对应 `internal/data/types.go` / `ai.go`）

- 阵容：`CompSummary.Name`、`AvgPlacement`、`Top4Rate`、`PickRate`、`SampleCount`、`Tier`（示例的「强度」= 由均排 + 前四率 + 场次折算的 0–100 指数，是我加的展示字段，非接口字段）、`HeroRef.HeroName / Price / IsCarry`。
- 走势：`TrendPoint.AvgPlacement`（七日序列，示例数据）。
- 装备：`CompEquipStat.Name / Picture / PlayRate`，按 `HeroRef.IsCarry / IsSubCarry / IsCore` 归到 主C / 副C / 前排。
- 海克斯：`CompHexStat.Name / Icon / RoundStats`（回合 2-1 / 3-2 / 4-2）、`Tier`（示例显示为 S/A/B）。
- 复盘：`BattleBuild.AvgPlacement / Top4Rate` 的同类口径，示例为 10 局名次数组。
- 技能入口与美术位：`AiSkill{ID, Name, Art}`（meta-comps / equip-plan / hex-plan / pacing / review），配图逻辑对应 `ResolveAiArt`（英雄取 `picture`→`icon`，海克斯取 `icon`→`picture`）。

## 官方资源（全部实测 200，未编造）

1. **头像 / 羁绊 / 装备 / 海克斯** —— 即应用 `official.go` 里 `VersionEntry` 的 `herourl / equipurl / traiturl / hexurl` 数据包中每个条目的 `picture` / `icon` 字段，基址：
   - 英雄头像 `https://game.gtimg.cn/images/lol/act/jkzlk/mode19s20/hero/s19_head_<英文名>.png`（128×128）
   - 羁绊图标 `https://game.gtimg.cn/images/lol/act/jkzlk/mode19s20/trait/s19_trait_icon_<英文名>.png`
   - 装备图标 `https://game.gtimg.cn/images/lol/act/jkzlk/gamedata/equip/<id>.png`（96×96）
   - 海克斯图标 `https://game.gtimg.cn/images/lol/act/jkzlk/gamedata/hex/<key>.png`（200×200）
2. **主C 原画（方案 B 海报）** —— `basicConfig.js` 的 `baseUrlManager.hero_pic_big["19_S20"]` 模板 `//game.gtimg.cn/images/jk/jkimg/mode19s20/1624x750/{{pic_name}}.jpg`，`pic_name` 取英雄条目的 `heroPaint`（烬 = `s19_jhin`）。
   > 注：这条原画模板**应用当前没有用到**（`VersionEntry` 里没有 `heroPaint` 与 `hero_pic_big`），要做方案 B 需要补一处取字段逻辑。
3. **段位宝石与 logo** —— 本地 `desktop-mygo/assets/trait-tier-{prismatic,gold,silver}.png`（此处借用来表达 S / A / B 档）与 `desktop-mygo/assets/jcc-logo.png`，用相对路径 `../desktop-mygo/assets/...` 引用，离线也在。
4. 字体走系统字体栈（Inter / Segoe UI / 微软雅黑），未引 CDN；所有图标都带 `onerror` 兜底：图片取不到时退化成首字方块，页面离线仍可读。

## 视觉规范落点

- 字号：每套方案只出现 3 档（A 11/14/20，B 11/16/32，C 11/14/24），字重只有 400 / 700。
- 数值列右对齐 + `tabular-nums`；圆角只有 2px / 3px 两级；卡片靠发丝线分割，没有多层套框。
- 语义色控制在 3 个：深蓝 `#1f3a5c`（结构 / 数据）、绿 `#18794e`（涨）、红 `#b42318`（跌）；金色只出现在官方宝石与海报高光里，不承担数据编码。
- 英雄六边形底色沿用应用 `Tokens.Cost[1..5]`（费用色，游戏语义，非数据语义）。
- 背景 / 卡面 / 文字色直接取 `internal/app/theme.go` 的 `LightTheme()` 与 `Tokens`（`#f5f2ea / #fffdf8 / #1b1f27 / #6a6253 / #e3dccd`）。

## 不确定 / 待确认

1. **「强度」指数的定义**：接口没有这个字段，我在效果图里做了 0–100 的折算。落地时要定死公式（建议 `top4Rate` 与 `avgPlacement` 加权，再按场次做置信度收缩），否则不同阵容之间不可比。
2. **装备/海克斯的名称取舍**：方案 A 只放图标 + 百分比，方案 B/C 放图标 + 4 字内名称。真实文案长度若更长（如「潘朵拉的装备 III」），旧推演格子会截断，需要 ui 侧再定截断规则。
3. **海克斯的 S/A/B** 目前用 `CompHexStat.Tier` 直接映射成字母 + 字色；如果接口 `Tier` 是数字或空，需要一层映射。
4. **方案 B 的原画模板**需要后端/数据层补 `hero_pic_big` 与 `heroPaint`；未验证该模板对全部英雄都有图（我只验了 烬 / 史密奇 / 弗拉基米尔 / 加里奥 四张）。
5. 头像只有 128px，方案 B 里除了主C 原画，其余阵容头像最多放大到 40–48px 左右，再大就糊。
6. 示例数据是我按当前版本编的合理值，用于看版式；真实数值会随版本波动。
