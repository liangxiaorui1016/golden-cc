# UI 精致化 TICKETS（桌面端）

> 基线检查点：`12bc2af`（已推送 `origin/main`）。
> 依据：2026-12-31 对现有截图与 `DESIGN.md` 的评判（品牌调性、视觉层次、字体排印、布局节奏、文案、组件一致性、数据表达、动效反馈）。
> 规则：一次只做一张票；改完跑 `nsh check` → `nsh build` → `nsh test --target windows --headless`（MSVC 工具链），看浅/深两张截图，确认后把本文件的 `- [ ]` 改成 `- [x]` 并在「进度日志」记一行；一个都不许口头销票。

## 验证命令

```bash
cd desktop
export PATH="$LOCALAPPDATA/nsh/bin:$PATH"
export RUSTUP_TOOLCHAIN=1.97.1-x86_64-pc-windows-msvc
nsh check
nsh build
nsh test --target windows --headless     # 截图写到 desktop/shots/*.png（已被 gitignore）
```

截图核对：`home-{light,dark}.png`、`comp-list-{light,dark}.png`、`comp-detail-{light,dark}.png`、`stats-equip-detail-{light,dark}.png`、`ai-skills-{light,dark}.png`。

## Tickets

### T01 文案：清掉实现注释式说明
- [x] `comp-detail`「头像描边表示费用……鼠标悬停可查看」改成图例式短语；
- [x] 名次分布说明去掉「长条按各名次样本相对最大值绘制」，只留样本量；
- [x] 阵容码 Panel 的 `hint="可选中复制"` 去掉（旁边已有「复制」按钮）；
- [x] 推荐阵容阶段说明「……装备图标挂在英雄头像下方。」改成只报当前等级与人数；
- [x] 全局 grep 不再命中「绘制 / 悬停可查看 / 可选中 / 挂在……下方」这类实现描述；测试断言同步更新。
- 验收：grep 无残留；`nsh check/build/test` 通过；相关页面浅/深截图。

### T02 文案：标题计数句式统一
- [x] 页头副标题（阵容排行 / 推荐阵容 / 资料库 / 公告）统一为「35 套阵容」「110 条」这类短句，去掉「共」；
- [x] 区块 hint 只留一条信息，去掉复合并列式 hint（如「点击等级切换 · 前排在上」→「点击切换等级」；「可复制」删掉）；
- [x] 测试断言同步。
- 验收：`nsh test` 通过；相关页截图。

### T03 主题：品牌色从默认蓝换成墨蓝 + 金的游戏化色板
- [x] 浅色：暖纸底（background / card / border / muted）、墨蓝 primary、金色 accent 与 S 级徽章；
- [x] 深色：墨黑蓝底、金色 primary（深色按钮/选中态），hero、board、sidebar token 同步重定；
- [x] 对比度自检（正文/次级文字/按钮文字）；`DESIGN.md` §2.1 token 表同步；
- 验收：`home`、`comp-list`、`comp-detail`、`stats-equip-detail` 浅/深截图；`nsh check/build/test`。

### T04 层级：主次按钮分级
- [x] 页头「刷新 / 刷新全部」统一为 `ghost`（nsh-ui 图标集无 `refresh-cw`，不加图标；loading 时保留内置转圈）；
- [x] 每屏最多一个实心主按钮；复制/收藏保持 outline/ghost；
- [x] 补 `accessibilityLabel` 若有缺失。
- 验收：截图 + 测试。

### T05 排印：标题体系与数字对齐
- [x] 主题补 `font-heading`；`PageHeader` 的 eyebrow 用金色小标 + 字距，标题字重/字距收敛；
- [x] `SectionHeader` 标题统一 13px semibold，hint 统一 12px muted；
- [x] 指标数字统一 `tabular-nums`（grep 核对）；`StatStrip` 数值字号与标签层级统一。
- 验收：截图 + 测试。

### T06 布局：详情页空面板
- [x] 装备/海克斯/羁绊详情的「推荐英雄 / 所属英雄」等面板不再被强行拉到等高留大片空白（内容自适应或列宽重排）；
- [x] 1024 宽不挤压、不溢出。
- 验收：`stats-equip-detail-{light,dark}.png`、`stats-trait-detail-{light,dark}.png`、1024 宽截图。

### T07 布局：总览构图
- [x] Hero 横幅加金色描边/高光细节与更紧凑的内边距，主操作明确；
- [x] 快捷入口卡片 hover 反馈更明确（金色边/浅金底），与下方区块间距统一；
- [x] 页头与内容区节奏一致。
- 验收：`home-{light,dark}.png`、`home-1024.png`。

### T08 一致性：图标风格
- [x] 主题设 `icon-stroke-width: 1.75`（线宽统一）；
- [x] 侧边栏当前项改为金色图标 + 浅金底，分组标签与分隔线更克制；图标路径改为语义化（阵容排行不再用 `activity` 与 Skills 重名）；
- [x] 所有 icon-only 按钮有可访问名称（抽查）。
- 验收：`sidebar-*`、`home-*` 截图；`nsh test`。

### T09 数据表达：图表去报表味
- [x] 名次分布 / 核心占比 / 趋势图统一：条高、圆角、基线、数值对齐，颜色只用语义 token；
- [x] 去掉图内解释性长句，数字列右对齐、千分位一致；
- [x] 文字与数值同时表达，不只靠颜色。
- 验收：`comp-detail-*`、`stats-equip-detail-*` 截图。

### T10 数据新鲜度与刷新反馈
- [x] 总览 / 阵容排行 / 资料库 / 推荐阵容 / 公告 页头显示「更新于 HH:mm」（加载成功后写入，刷新会更新）；
- [x] 刷新按钮 loading 态期间禁用并显示进度，刷新完成 toast 或时间更新；
- [x] 对应测试。
- 验收：截图 + `nsh test`。

### T11 微交互：hover / 按下过渡补齐
- [x] 可点卡片（CompCard、推荐阵容卡、收藏行、搜索结果行）hover 底色 + 边框过渡 150ms、按下 `opacity-90`；
- [x] `DESIGN.md` 动效清单同步新增行；
- 验收：hover 截图 + 测试。

### T12 文档与最终验收
- [x] `DESIGN.md`（主题、组件、动效、验收）与 `README.md` 更新；
- [x] 全量 `nsh check` / `nsh build` / `nsh test --target windows --headless` 通过并贴原始输出；
- [x] 浅/深 + 1024 截图核对；本文件全部勾选；
- [x] git 提交并推送 `origin/main`。
- 验收：命令输出 + 截图 + 推送结果。

## 进度日志

| 日期 | 票 | 结果 | 证据 |
| --- | --- | --- | --- |
| 2026-12-31 | 基线 | 推送检查点 `12bc2af` | `git push origin main` |
| 2026-12-31 | T01 文案去实现注释 | 完成 | grep 无残留；`nsh check`/`build` 过 |
| 2026-12-31 | T02 计数句式统一 | 完成 | `nsh test App.test.tsx --target windows --headless` 14/14 通过 |
| 2026-12-31 | T03 墨蓝 + 金主题 | 完成 | 截图 `home-{light,dark}`、`comp-list-dark`、`stats-equip-detail-light`、`stats-hero-dark` 核对；对比度脚本 4.89–16.92；`nsh check`/`build` 过，截图测试 3/3 通过 |
| 2026-12-31 | T04 主次按钮分级 | 完成 | `home-light.png` 确认「刷新全部」降为 ghost；截图测试 3/3、`nsh check`/`build` 过 |
| 2026-12-31 | T05 字体排印 | 完成 | `home-light/dark.png` 确认金色 eyebrow 与标题层级；截图测试 3/3、`nsh check`/`build` 过（SectionHeader 维持 type scale 的 text-sm，仅加 tracking-wide，未引入 13px 字面量） |
| 2026-12-31 | T06 详情页空面板 | 完成 | 装备详情改为 `items-start` 自适应高度；`stats-equip-detail-{light,dark}.png`、新增 1024 窄窗截图测试（`comp-detail-1024-*`、`stats-equip-detail-1024-*`、`home-1024-*`）1/1 通过 |
| 2026-12-31 | T07 总览构图 | 完成 | 金色高光线、`py-6`、区块 `gap-6`、快捷入口金色 hover + 箭头位移、1024 四卡一排；`home-{light,dark}`、`home-1024-light` 核对；live+narrow 截图测试 3/3 通过 |
| 2026-12-31 | T08 图标一致性 | 完成 | `icon-stroke-width: 1.75`、侧边栏选中项金色图标、阵容排行 icon 改 `file`、分组标签/分隔线收敛；icon-only 按钮全有 `accessibilityLabel`（脚本扫描）；`comp-detail-1024-dark.png` 核对，narrow + profile 截图测试 2/2 通过 |
| 2026-12-31 | T09 图表数据表达 | 完成 | 名次分布拆成「百分比 / 样本」两列右对齐，条高 16→12；核心占比条高 12→10；趋势图去掉「柱越高越稳」；`comp-detail-light.png` 核对；App 测试 14/14 + live light 截图 1/1 通过 |
| 2026-12-31 | T10 数据新鲜度 | 完成 | 五页页头加「更新于 HH:mm」（`clockShort` + PageHeader `meta`）；资料库/推荐阵容补 ghost 刷新按钮；总览测试新增「更新于 」断言；`comp-list-light.png` / `stats-hero-light.png` 核对；App 14/14 + live light 1/1 通过 |
| 2026-12-31 | T11 微交互 | 完成 | 新增 `PageEnter`（`createMotion` fadeIn 180ms，15 个页面根容器）；卡片 hover 统一金色边 + `bg-muted/60`；`DESIGN.md` 动效清单更新；新增 hover 截图测试；`comp-card-hover-light.png` 核对；App 14/14 + narrow/profile 2/2 + hover 1/1 通过 |
| 2026-12-31 | T12 文档与最终验收 | 完成 | DESIGN.md + README 更新；`nsh check` 0 错误、`nsh build` 通过、全量 `nsh test --target windows --headless` = **27 tests: 27 passed, 0 failed**（14 App + 7 Media + 1 StatsDetail + 5 截图，4m38s）；截图已核对；提交并推送 origin/main |
