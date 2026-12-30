# 金铲铲助手 v2

NSH 原生桌面应用（TSX + `nsh-ui`），面向金铲铲之战国服：dataj.cc 阵容/统计 + 腾讯官方阵容库，以真实英雄头像、装备/羁绊/海克斯图标、4×7 棋盘、指标卡和图表作为界面主体，替代旧版「两页文字表」。

- 应用 id：`com.liangxiaorui.jccdesktop`
- 版本：`0.2.0`
- 窗口：默认 1280×820，最小 1024×680，`appearance: "system"`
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
> `nsh run` 的真实窗口在本机此前会话有隐藏现象，本轮未以真实窗口逐页人工验收；验收截图来自 Win32 测试宿主。

## 页面与功能

### 1. 阵容排行（默认页）
- dataj 当前版本梯队榜（本次实测 35 套，`tier` 可能为 `null`）。
- 卡片 / 表格双视图，梯队筛选（自动生成，含“未定级”）、搜索（阵容名 / 英雄名 / 羁绊名）、排序（均排 / 前四 / 登顶 / 出场 / 样本）、刷新。
- 卡片主体：梯度徽章、阵容名、样本、平均排名、7 个六边形英雄头像（主C优先，费用描边、星级点、装备角标）、羁绊图标、前四/登顶/出场率。
- 表格同样带头像、装备角标与羁绊图标。
- 加载卡片骨架、错误重试、空态“清除筛选”。

### 2. 阵容详情
- 返回、阵容名、梯度、版本与样本。
- 5 个指标卡：平均排名、前四率、登顶率、出场率、样本场次。
- 4×7 站位棋盘（真实 `row,col`，前排在上） + 头像 / 装备角标 / hover 提示。
- 羁绊图标 + 名称、名次分布条形图（第 1–8 名）、可选中阵容码 + 复制。
- 英雄与装备小卡：头像、费用、星级、主C/副C、装备图标与名称。
- 补充数据：`/heroes` 英雄统计表、`/hexes` 海克斯推荐、`/equips` 装备排行、`/battle-builds` 阶段构筑、`/trend` 趋势柱图。每个区块独立加载/失败/重试，不阻塞主内容。

### 3. 官方阵容库 / 官方阵容详情
- 一次取回官方 lineup JSON，卡片直接展示英雄头像 + 装备角标、名称、作者、时间、赞、shareCode；当前实测 49 套。
- 详情展示 4~9 级阶段站位（ToggleGroup 切换 4×7 棋盘）、海克斯推荐 / 可替换、官方阵容码（可复制）、作者信息，以及四块运营攻略（前期过渡 / 运营节奏 / 站位与对位 / 海克斯与装备）。
- 不编造英雄星级；官方数据没有的字段不显示。

### 4. 资料库
英雄 / 装备 / 海克斯 / 羁绊四个页面，共用 `StatsPage`，本次实测 110 / 139 / 299 / 97 条：
- 真实图片：英雄头像、装备图标、海克斯图标、羁绊图（白色线稿放在深色方块上，浅色/深色都清晰）。
- 英雄行显示推荐装备图标，装备行显示推荐英雄头像。
- 搜索 + 排序（均排 / 前四 / 登顶 / 出场 / 样本）。
- 列表使用 NSH `List` 虚拟化，行高固定，适合长列表。
- 加载骨架、错误重试、空态清除搜索。

> 加分项未做：数据检索器（Explorer）、首页总览、收藏。当前先把必做页面与数据完整度做满。

## 数据源

| 来源 | 用途 | 地址/说明 |
| --- | --- | --- |
| dataj | 版本、梯队、阵容详情、阵容补充数据 | `https://www.dataj.cc/api/web`，`setId=19` |
| dataj SSR | 英雄/装备/海克斯/羁绊统计 | `https://www.dataj.cc/{hero,equip,hex,trait}?setId=19&gameVersion=...`，解析 Next.js RSC 里的 `"initialRows"` |
| 腾讯官方 | 当前赛季英雄/装备/羁绊/海克斯图标与名称 | `basicConfig.js` → `versiondataconfig.js` → `chess.js` / `equip.js` / `trait.js` / `hex.js` |
| 腾讯官方 | 官方阵容库（49 套） | `lineup_urls` 的 `Mode19_S20` 模板替换 `${channel}` |

实现要点：
- 所有请求在 TSX 内完成：UI → `src/data/*` → `fetch` → 解析/映射 → 视图；没有独立服务器。
- `http.ts` 对 429/5xx/网络错误退避重试，并响应 `AbortSignal`。
- 版本信息、官方赛季资料、官方阵容库做模块级缓存；阵容排行和统计页可在页内重新请求。
- dataj 百分比字段本身已是百分数，不再 ×100。
- `tier: null` 显示“未定级”，不崩溃、不丢行。
- `initialRows` 使用字符串 + 括号扫描 raw decode，不用整段 `JSON.parse`。
- 官方数据中英雄 id 以 `1` 开头（如 dataj `7553` ↔ 官方 `17553`）；官方 lineup `hero_id` 已经是官方 id。

## Capabilities

`nsh.json` 中声明：

```json
"capabilities": {
  "network": {
    "hosts": ["www.dataj.cc", "jcc.qq.com", "game.gtimg.cn"]
  },
  "clipboard": true,
  "windows": true
}
```

- `network`：覆盖 API、SSR 页面、官方配置/资料/阵容 JSON 和所有 gtimg 图片。
- `clipboard`：阵容码复制。
- `windows`：使用 `Window` 必需。

## 项目结构

```
desktop/
  App.tsx                     # 窗口、路由、全局中文翻译、Toaster
  App.test.tsx                # 行为测试（桩数据）
  screenshots.test.tsx        # live 网络截图（浅色/深色）
  test-fixtures.ts            # 真实响应形状夹具（含 tier:null）
  theme-nsh.json              # NSH 官方预设 + 游戏语义 token
  nsh.json                    # 应用清单/capabilities
  src/
    store.ts                  # 路由与跨页筛选状态
    format.ts
    data/
      http.ts
      dataj.ts                # API、SSR initialRows、四个统计页
      official.ts             # 官方赛季资料与官方阵容
      types.ts
    ui/                       # Panel/PageHeader/MetricTile/骨架等组合层
    components/               # HeroPortrait/Board/TierBadge/... 领域组件
    pages/                    # CompList/CompDetail/OfficialLineups/.../StatsPage
  shots/                      # 最终验收截图
  DESIGN.md                   # 信息架构、视觉体系、动效清单
```

## 验证记录（2026-12-30）

### 命令结果

```text
$ nsh check
✓ No type errors in .

$ nsh build
✓ Built App.tsx into .nsh\out (149.2 KB js, 630.2 KB bytecode, 42ms)

$ nsh test --target windows --headless
✓ App.test.tsx › 阵容排行：加载、梯队筛选（含未定级）、搜索空态与清除、视图切换、刷新 (6.4s)
✓ App.test.tsx › 阵容详情：站位、关键指标、名次分布、阵容码与补充数据，返回列表 (2.0s)
✓ App.test.tsx › 官方阵容：列表 → 详情 → 切换阶段 → 复制阵容码 → 返回 (3.7s)
✓ App.test.tsx › 四个资料库：逐个打开、搜索并排序 (5.5s)
✓ App.test.tsx › 加载失败显示错误，重试后恢复 (813ms)
✓ Screenshots.test.tsx › live screenshots: light (28.3s)
✓ Screenshots.test.tsx › live screenshots: dark (28.0s)
✓ 7 tests: 7 passed, 0 failed (1m 14s)
```

`nsh check` 输出中 nsh-ui 的 “ships no API record” 是库的提示，不是类型错误；`nsh build` 无警告。

### Live 网络冒烟（真实上游）

临时 live smoke 测试（验证后已删除测试文件，保留截图）：

```text
✓ Live-smoke.test.tsx › live smoke: all data sources (26.8s)
✓ 1 test: 1 passed, 0 failed (27.1s)
```

实测计数：
- 阵容排行：`dataj 19.2d · 共 35 套阵容 · 赛季 19 · 官方 19.19.4`
- 英雄：110 条
- 装备：139 条
- 海克斯：299 条
- 羁绊：97 条
- 官方阵容：`腾讯官方 · 共 49 套 · 赛季 棱彩音乐盛典 · 官方 19.19.4`
- 官方阵容详情：首个阵容的阶段站位、海克斯推荐、阵容码、运营攻略均加载成功
- 所有 live 页均观察到真实头像/图标渲染，非首字占位。

### 1024 宽专项（单独跑过一次，当前已从默认截图测试中移除，截图保留）

```text
✓ Screenshots.test.tsx › live screenshots: 1024 wide light (20.3s)
✓ 1 test: 1 passed, 0 failed (20.5s)
```

1024 宽下：阵容排行自动单列（卡片最小宽度 420px）；阵容详情棋盘 + 侧栏仍成立；英雄资料库、官方阵容库、官方阵容详情均无横向溢出。

### Lead 复核（2026-12-30）

- 独立复跑 `nsh check`、`nsh build`、`nsh test --target windows --headless`：7 passed, 0 failed（1m 8s）。
- 另跑临时 live 测试（`verify-extra.test.tsx`，1 passed / 16.5s，已删除），用高窗口核对默认截图看不到的部分：阵容表格视图、阵容详情下半部（英雄与装备及之后区块）、官方详情运营攻略。

### 截图

- 浅色/深色：`shots/comp-list-{light,dark}.png`、`shots/comp-detail-{light,dark}.png`、`shots/stats-hero-{light,dark}.png`、`shots/stats-trait-{light,dark}.png`、`shots/official-list-{light,dark}.png`、`shots/official-detail-{light,dark}.png`
- 资料库补充：`shots/stats-equip-light.png`、`shots/stats-hex-light.png`
- 1024 宽：`shots/comp-list-1024.png`、`shots/comp-detail-1024.png`、`shots/stats-hero-1024.png`、`shots/official-list-1024.png`、`shots/official-detail-1024.png`
- Lead 复核补充：`shots/verify-list-table.png`（阵容表格视图）、`shots/verify-comp-detail-tall.png`（阵容详情下半部）、`shots/verify-official-detail-tall.png`（官方详情运营攻略）

截图均为 `nsh test --target windows --headless` 的 Win32 宿主离屏截图（1920×1230 为 150% 缩放下的 1280×820 窗口）。

## 未验证 / 已知限制

- 未在真实 `nsh run` 窗口逐页人工查看（本机此前存在窗口隐藏现象）；未验证窗口拖拽、缩放、字体的真机交互手感。
- 未进行屏幕阅读器人工朗读测试；通过语义 Button/Select/ToggleGroup、`accessibilityLabel` 和测试选择器做基础保障。
- 移动端、TUI、macOS/Linux 不在本次目标内。
- 第三方数据会变化：官方阵容数量/tag/图片、dataj 版本号和统计数字会更新；当前记录是 2026-12-30 的快照。
- dataj 统计页没有 JSON API，依赖 SSR `initialRows` 解析；页面改版会导致失效（有明确错误提示）。
- 官方 lineup 的某些套没有 `shareCode` 或没有某等级站位，页面如实显示“无阵容码”/空态，不伪造。
- 应用使用系统标题栏，未自绘标题栏；原因是本次功能/视觉范围集中在内容区。
- 未实现加分项：Explorer 数据检索、首页概览、收藏。

## 参考手册与文件（实际读过）

Skills：
- `E:\Skills_Server\personal\nsh-entry\SKILL.md`
- `E:\Skills_Server\personal\nsh\SKILL.md`
- `E:\Skills_Server\personal\nsh\references\tsx.md`
- `E:\Skills_Server\personal\nsh-ui\SKILL.md`
- `E:\Skills_Server\personal\nsh-ui\references\components.md`、`button.md`、`select.md`、`tabs.md`、`badge.md`、`card.md`、`alert.md`、`empty.md`、`skeleton.md`、`toggle-group.md`
- `E:\Skills_Server\personal\nsh-design-guides\SKILL.md`
- `E:\Skills_Server\personal\nsh-design-guides\references\design-guides.md`（Design thesis、Establish the design system、Visual language、Interaction states、Motion、Designing data-heavy interfaces、Interface language、Accessibility and keyboard、Finishing checklist、Design review checklist 等章节）
- `E:\Skills_Server\personal\nsh-runtime\SKILL.md`、`refs\local-windows-notes.md`
- `E:\Skills_Server\personal\golden-cc\SKILL.md`
- `E:\Skills_Server\projects\tft-companion\tft-companion\SKILL.md`

参考项目（只读）：
- `E:\workspace\golden-cc\tmp\reference\tft-companion\apps\web\src\pages\TierListPage.tsx`、`CompDetailPage.tsx`、`ChampionsPage.tsx`、`TraitsPage.tsx`
- 同项目 `components\CompRow.tsx`、`UnitHex.tsx`、`SiteNav.tsx`
- 同项目 `apps\web\src\index.css`、`README.md`
- `E:\workspace\golden-cc\src\jcc_cli\sources\dataj.py`、`official.py`、`service.py`（作为接口与解析逻辑参考）
- 用户要求原话（“太丑太简陋…全是文字堆砌…多用图、多用表…直接用美术资源介绍…”）已作为本轮视觉与功能底线执行。
