# PLAN-TOOLS-ROUND2 — 装备速查（OP.GG 式）+ 悬浮窗（MetaTFT 式）（2027-01-01）

用户结论（10:43）：
- 装备速查照 OP.GG 的信息架构做，桌面适配；**严禁大面积留白**，没内容的地方要垫上内容。
- 悬浮窗照 MetaTFT 的贴边条做，干净整洁。
- 用户硬规则：文字永远只做极少量辅助；能用官方美术 / 图 / 表的地方绝不用文字；两大忌讳：大面积堆文字、大面积留白。
- 主控写计划、子代理实现、主控审查。代码零注释。

参考图（本仓库，不要动）：
- `refs/equip/opgg-tft-items-matrix.jpg`（主参考：标题 → 11×11 合成矩阵 → 分类 Tabs + 搜索 → 5 列卡片栅格）
- `refs/equip/metabot-item-combination-chart.jpg`、`refs/equip/tactics-tools-item-cards.jpg`、`refs/equip/dataj-jcc-equip-stats.jpg`
- `refs/overlay/metatft-ingame-pinned-comp.png`（主参考：阵容名 + 一行英雄头像；屏幕边缘竖排激活羁绊 = 图标 + 激活数 + 档位刻度）
- `refs/overlay/blitz-comps-overlay.png`、`refs/overlay/nexatft-lineup.png`

两条 lane 并行，各自一个 git worktree（主控已建好），互不改同一文件：

| lane | 分支 | worktree | 负责文件 |
|---|---|---|---|
| A 装备速查 | `lane/equip-r2` | `E:\workspace\golden-cc-wt-equip2` | `src/pages/EquipQuickPage.tsx`、`src/components/equipQuick/*`、`EquipQuick.test.tsx`、`EquipQuickHarness.tsx`（如需） |
| B 悬浮窗 | `lane/overlay-r2` | `E:\workspace\golden-cc-wt-overlay2` | `src/pages/OverlayPage.tsx`、`src/components/overlay/*`、`src/overlay.ts`、`Overlay.test.tsx`、`OverlayHarness.tsx`（如需） |

## 全局硬规则（违反直接打回）

- 代码零注释（含 JSDoc、行内注释、TODO）。一个都不写。
- 只用 `nsh-ui` 官方组件 + 现有 `src/ui/*` 组合层 + `theme-nsh.json` 的 theme token；不自造控件、不写死颜色字面量。
- 官方美术：装备/英雄/羁绊图标一律用官方数据里的 `picture`（gtimg 图床），不新增网络域名、不打包新图（`assets/jcc-logo.png` 可复用）。
- 文字极少：仅名称 / 激活数这种必须的短标签，不写说明段落、不写副标题长句。
- 中文文案。不新增 npm 依赖。不改已有页面与公共组件（`Board.tsx`、`EntityDialog.tsx`、`statInfo.ts` 等只读复用，不修改）。
- 不抢前台：全程无头，不弹可见窗口。
- 测试（时间也是成本，硬禁令）：
  - 只准 `nsh test <你的文件>.test.tsx --target windows --headless`。
  - 禁止 `nsh test` 全量；禁止跑 `screenshots.test.tsx` / `App.test.tsx` / 别人的测试文件；禁止逐界面截图。需要看图就在自己 test 里加一条截图用例落 `tmp/` 后自己 Read。
  - 环境：`export PATH="$LOCALAPPDATA/nsh/bin:$PATH"`、`export RUSTUP_TOOLCHAIN=1.97.1-x86_64-pc-windows-msvc`。
  - `nsh check` 必须 0 错、`nsh build` 必须过。
- 在你自己的 worktree 里工作、`git add` 只加你改的文件、`git commit` 到你的分支（中文一句话）。回报：改动文件清单、关键实现、测试输出原文摘要、commit hash。

---

## 任务 A — 装备速查（EquipQuickPage）：OP.GG 式一页两段

### 现状问题（用户原话）
整页只有一张 11×11 图标矩阵，四周大片留白，没有名称、矩阵对称一半重复，结果卡孤零零贴在页底，像 demo。

### 数据（已有，直接用）
- `loadOfficialSeason()` → `season.equips`（`Record<id, OfficialSeasonEntry>`，字段 `id/name/type/basicDesc/desc/picture/icon/synthesis1/synthesis2`）。
- `type === "基础装备"` 共 10 件；`synthesis1`、`synthesis2` 都非空且不是 `"0"` 的条目是合成成品，用排序后的基础装备 id 对做 key（`equipRecipe`、现 `matrix.ts` 可参考）。
- 先跑一次数据确认 `equips` 里 `type` 实际有哪些取值（除 `基础装备` / `成型装备` 外还有哪些），分类 Tabs 按真实数据生成，不出现空分类。

### 页面结构（整页一个 Scroll；从上到下铺满宽度；间距紧凑）
1. 页头：`PageEnter` + `PageHeader`（标题「装备速查」，眉题「工具」），与其它页一致，不新造封面带。
2. **合成矩阵区**（主视觉，撑满内容宽度、居中，不留大片左右空边）：
   - 第一行 + 第一列 = 10 件基础装备官方图标（约 40–48px），交叉格 = 成品官方图标；格子尺寸随宽度自适应放大（窗口宽时矩阵可到 ~960–1080 宽），不要缩成一小块浮在中间。
   - hover：`HoverCard` 显示成品名；点击：选中该格。
   - 对称冗余可接受（保持 OP.GG 的方阵观感），选中/悬浮高亮用 gold。
3. **结果条**（紧贴矩阵正下方，不是页面底部）：
   - 固定高度、始终占位（未选中时显示淡色的加号和等号占位，不写文字），选中后点亮：`[散件大图 56] + [散件大图 56] = [成品大图 80 + 名称]`；成品可点开 `EntityDialog`（`openEntity({kind:"equip", ...})`，沿用现有用法）。
   - 避免因选中与否导致整页跳动。
4. **分类 + 卡片区**（下半页，铺满宽度）：
   - 分类 Tabs（用 nsh-ui 现有组件，先查现有页面写法）：`全部` + 每个真实 type（如 成型装备 / 基础装备 / …）。默认「全部」或「成型装备」（以卡片最多的一类为准，保证首屏有内容）。
   - 搜索框（可选但建议，OP.GG 有；用 nsh-ui 现有的输入组件）：按名称过滤卡片。
   - 卡片栅格 5 列（随宽度 3–6 列自适应）：每张卡 = 官方图标 56–64px + 一行小字名称；**不写描述**；点击打开 `EntityDialog` 详情。卡片区要铺满，最后一行不满也照常排（grid 自动填充）。

### 测试（EquipQuick.test.tsx，更新原有）
- 矩阵与卡片区渲染、基础装备数量、点「暴风之剑」+「反曲之弓」出正确成品名（先确认真实数据）、同件合成也出结果、Tabs 切换后卡片变化、搜索过滤生效、无成品格不崩。
- 可选 1 条截图用例落 `tmp/equip-quick-r2-{dark,light}.png` 自己看。

---

## 任务 B — 悬浮窗（OverlayPage + 悬浮小窗）：MetaTFT 贴边条

### 现状问题（用户原话）
棋盘占 70% 面积、42 格只站 8 个英雄；下面那排头像和棋盘完全重复；羁绊只有 4 个光秃图标没名没档位；整体像 demo。

### 目标布局（窗内，自上而下）
1. 顶行：`jcc-logo` 20px + 阵容名（一行截断）+ 右侧翻页圆点（沿用现有 dots），保持干净。
2. 英雄行：单行横排头像（官方头像，40px 左右，沿用 `HeroPortrait` 现有样式），**每人下面最多跟一行 16px 官方装备小图标（≤3 个）**；不写英雄名（文字再少一点；若觉得太秃可在头像下加 9–10px 名字小字，二者只留一个）。
3. 羁绊行：横排或换行，仅显示已激活（激活数 > 0）的羁绊，按激活档位降序；每项 = 官方羁绊图标（约 28px）+ 激活数（金色加粗）+ 档位刻度（如 2 4 6，当前生效档高亮、其余灰）。不写羁绊全名。
4. **删掉棋盘**（`Board` 不再用），删掉旧的「棋盘下重复英雄排」和「纯图标羁绊排」。

### 窗口与页面
- 窗口属性沿用现有（id `overlay`、floating、无边框、透明、`focusable:false`、`activate:false`、`resizable:false`、taskbar:false），尺寸改紧凑：宽约 480–560，高按内容（约 190–230）；默认位置沿用现状（主屏右上，右边 24 / 顶部 80）。
- `src/overlay.ts` 的注册热键、来源（强势/收藏）、上下套、圆点计数逻辑不动；只改内容与尺寸。
- `OverlayPage`：保留开关、来源切换、上一套/下一套、热键提示、1:1 预览；预览尺寸同步新尺寸。不写说明段落。
- 羁绊的激活数/档位字段先看 `CompDetail` 的数据结构（`comp().traits` 里有什么就用什么）。

### 测试（Overlay.test.tsx，更新原有）
- 预览断言：阵容名、英雄头像、装备小图标、激活羁绊（图标 + 激活数）出现；不再断言棋盘；开关可点、来源切换、上下套切换不崩；无头环境不抛错。
- 可选 1 条截图用例落 `tmp/overlay-r2.png` 自己看。

---

## 合并后主控验证（我负责）

- 合 main 前各自 `nsh check` / 单文件测试输出；合并后 `nsh check`、`nsh build`、定向测试。
- 派子代理审查 diff，再交付用户；`nsh run` 真机看悬浮窗、截图自查。
- 删 worktree 与临时分支。
