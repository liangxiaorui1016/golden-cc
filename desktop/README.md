# 金铲铲助手 v3

NSH 原生桌面应用（TSX + `nsh-ui`），面向金铲铲之战国服：阵容/统计/检索 + 推荐阵容/公告 + 个人数据，以真实英雄头像、装备/羁绊/海克斯图标、4×7 棋盘、指标卡和图表作为界面主体。

界面不展示数据源、来源、标注名字或上游版本等字样；错误提示也不暴露上游地址与原始报错。开发用来源信息只保留在本文档与代码内部。左侧底部有「登录」入口：微信扫码后可查看个人区服、段位、场次与近况图表。

- 应用 id：`com.liangxiaorui.jccdesktop`
- 版本：`0.3.0`
- 窗口：默认 1280×820，最小 1024×680，`appearance: "system"`
- 标题栏：隐藏系统标题栏（`titleBar: { style: "hidden", height: 40, controls: "app" }`，`nsh.json` 首帧默认 + `<Window>` 属性），应用自绘品牌区与最小化/最大化/关闭按钮，可拖动与双击最大化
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
- 赛季概览：赛季名、阵容数、英雄数、装备数。
- 快捷入口：数据检索、推荐阵容、公告、我的收藏（显示已收藏数量）。
- 当前版本强势阵容：按梯队（S→D，未定级最后）与平均排名排序，卡片直接进详情。
- 资料榜单：英雄 / 装备 / 海克斯 / 羁绊各 Top 5（按出场率），头像/图标 + 前四率 + 出场率，“全部”进入对应资料库。
- 最新公告：最新 4 条，点击进正文。
- 每个区块独立加载/错误/重试；“刷新全部”一次重取。

### 2. 阵容排行（默认页）
- 当前版本梯队榜（实测 35 套，`tier` 可能为 `null`）。
- 卡片 / 表格双视图，梯队筛选（自动生成，含“未定级”）、搜索（阵容名 / 英雄名 / 羁绊名）、排序（均排 / 前四 / 登顶 / 出场 / 样本）、刷新。
- 卡片主体：梯度徽章、阵容名、样本、平均排名、7 个六边形英雄头像（主C优先，费用描边、星级点、装备角标）、羁绊图标、前四/登顶/出场率。
- 表格同样带头像、装备角标与羁绊图标。
- 加载卡片骨架、错误重试、空态“清除筛选”。

### 3. 阵容详情
- 返回、阵容名、梯度与样本；右上角「复制阵容码 / 收藏 / 已收藏」，底部阵容码面板也自带复制按钮。
- 5 个指标卡：平均排名、前四率、登顶率、出场率、样本场次。
- 4×7 站位棋盘（真实 `row,col`，前排在上） + 头像 / 装备角标 / hover 提示。
- 羁绊图标 + 名称、名次分布条形图（第 1–8 名）、可选中阵容码（面板内复制按钮）。
- 英雄与装备小卡：头像、费用、星级、主C/副C、装备图标与名称。
- 补充数据：`/heroes` 英雄统计表、`/hexes` 海克斯推荐、`/equips` 装备排行、`/battle-builds` 阶段构筑、`/trend` 趋势柱图。每个区块独立加载/失败/重试，不阻塞主内容。

### 4. 数据检索（新增）
- 四个可搜索多选 Combobox：英雄 / 装备 / 羁绊 / 海克斯；同名条目按样本量最大的一行（与 CLI 名称解析口径一致）。
- 条件按 AND 提交 `POST /api/web/explorer/query`（`version`、`setId=19`、`filter: {combinator:"and", rules}`），支持清空条件、加载/错误/重试/空态。
- 结果：命中阵容数、相关对局、平均排名、前四率、登顶率 5 个指标 + 阵容卡片（可进详情）。

### 5. 推荐阵容 / 推荐阵容详情
- 一次取回 lineup JSON，卡片直接展示英雄头像 + 装备角标、名称、时间、赞、shareCode；当前实测 49 套。
- 详情展示 4~9 级阶段站位（ToggleGroup 切换 4×7 棋盘）、海克斯推荐 / 可替换、阵容码（页头与阵容码面板均可复制），以及四块运营攻略（前期过渡 / 运营节奏 / 站位与对位 / 海克斯与装备）。
- 详情右上角「复制阵容码 / 收藏 / 已收藏」；不编造英雄星级；上游没有的字段不显示。

### 6. 公告 / 公告详情（新增）
- 列表：`apps.game.qq.com/cmc/cross`（serviceId=283、source=JK_gw、tagids=116054），搜索标题、刷新、错误重试、空态。
- 详情：`complexDetail`（md5 签名 `md5("JK_gw"+"JK_gw"+"283"+unix_ts)`），HTML 转纯文本按段落阅读，带返回/重试/加载态。
- 公告内图片不渲染，只展示文本（不额外放开图片域名）。

### 7. 我的收藏（新增）
- 阵容收藏与推荐阵容收藏两组，条目可回看详情或取消收藏；空态说明如何收藏。
- 通过 NSH `Storage` 持久化（key `golden-cc.favorites.v1`，JSON 字符串），跨次启动保留。

### 8. 资料库
英雄 / 装备 / 海克斯 / 羁绊四个页面，共用 `StatsPage`，本次实测约 110 / 139 / 299 / 97 条：
- 真实图片：英雄头像、装备图标、海克斯图标、羁绊图（白色线稿放在深色方块上，浅色/深色都清晰）。
- 英雄行显示推荐装备图标，装备行显示推荐英雄头像。
- 装备 / 海克斯 / 羁绊的图片支持鼠标悬浮预览（HoverCard：大图 + 一句说明 + 均排/前四/出场三个数字），预览锚定在图片右侧；点击整行进入详情页。
- 羁绊详情按官方档位门槛拆分每一档的说明；有的羁绊把全部档位写在同一段文字里（如 K/DA），也会逐档显示，不再出现只有第一个档位有文字的情况。
- 装备详情：大图、基础属性与效果说明、合成路径（两件组件图 + 成品图）、推荐英雄头像网格（样本量条）、核心指标卡 + 前四/登顶/出场率条图。
- 海克斯详情：大图、效果说明、强化等级、适用阶段柱图（各阶段前四率与样本）与核心指标条图。
- 羁绊详情：大图、效果说明、激活档位（门槛数字 + 每档效果）、所属英雄头像网格（官方英雄 class/species 对应）与核心指标条图。
- 搜索 + 排序（均排 / 前四 / 登顶 / 出场 / 样本）；加载骨架、错误重试、空态清除搜索。
- 列表使用 NSH `List` 虚拟化，行高固定，适合长列表；统计结果在会话内缓存 5 分钟（总览/资料库/检索器共用）。

### 9. 我的数据（新增）
- 左侧底部「登录」按钮进入；未登录时显示微信扫码登录（二维码 + 扫码状态 + 刷新/取消），不需要内置浏览器。
- 登录成功后自动读取当前账号的角色；没有角色时可输入账号 ID 或完整游戏昵称搜索并选择角色；会话与角色绑定只存本机。
- 个人页（图表 + 图片为主）：头像/区服/等级/段位与成就图标；总场次 / 吃鸡 / 前四 / 前四率 / 吃鸡率指标卡；名次分布条形图、最近 24 局名次柱状图、常用英雄头像网格与出场条、胜率条、最近 10 局名次与英雄头像列表。
- 数据范围：区服、昵称、段位、等级、成就；当前赛季总场次、吃鸡、前四（吃鸡率/前四率由计数计算）；最近约 35 局（名次、模式、赛季、开局时间、胜点变化、英雄与星级）。不显示单局详情、好友、隐藏分。
- 登录使用非官方客户端协议；登录可能使手机同账号下线，搜索接口有限流；退出登录会清除本机会话与角色绑定。界面只显示简短错误提示，不暴露接口或地址。

## 数据源

| 来源 | 用途 | 地址/说明 |
| --- | --- | --- |
| dataj | 版本、梯队、阵容详情、阵容补充数据、检索器 | `https://www.dataj.cc/api/web`，`setId=19`；检索器 `POST /explorer/query`（`version` 字段，HTTP 201、body `code=200`） |
| dataj SSR | 英雄/装备/海克斯/羁绊统计 | `https://www.dataj.cc/{hero,equip,hex,trait}?setId=19&gameVersion=...`，解析 Next.js RSC 里的 `"initialRows"` |
| 腾讯官方 | 当前赛季英雄/装备/羁绊/海克斯图标与名称 | `basicConfig.js` → `versiondataconfig.js` → `chess.js` / `equip.js` / `trait.js` / `hex.js` |
| 腾讯官方 | 官方阵容库（49 套） | `lineup_urls` 的 `Mode19_S20` 模板替换 `${channel}` |
| 腾讯官方 | 官方公告列表与正文 | `apps.game.qq.com/cmc/cross` 与 `complexDetail`（md5 签名） |
| 个人数据 | 微信扫码登录、个人角色、段位、赛季统计与最近对局 | `mlol.qt.qq.com` 非公开接口；扫码 SDK `open.weixin.qq.com` / `long.open.weixin.qq.com` |

实现要点：
- 所有请求在 TSX 内完成：UI → `src/data/*` → `fetch` → 解析/映射 → 视图；没有独立服务器。
- `http.ts` 对 429/5xx/网络错误退避重试，并响应 `AbortSignal`。
- 版本信息、官方赛季资料、官方阵容库做模块级缓存；统计页结果 5 分钟模块级缓存；阵容排行和公告列表可在页内重新请求。
- dataj 百分比字段本身已是百分数，不再 ×100。
- `tier: null` 显示“未定级”，不崩溃、不丢行。
- `initialRows` 使用字符串 + 括号扫描 raw decode，不用整段 `JSON.parse`。
- 官方数据中英雄 id 以 `1` 开头（如 dataj `7553` ↔ 官方 `17553`）；官方 lineup `hero_id` 已经是官方 id。
- 公告正文签名使用 `crypto.createHash("md5")`；HTML 去标签/实体解码为段落文本。
- 登录：`get_sdk_ticket` → 微信扫码签名 → 长轮询 → `login_by_wechat` → `get_web_ticket` 校验；会话按有效期 80% 提前刷新；个人接口使用会话 Cookie，过期（1001）清会话并要求重新扫码。
- 个人数据调研报告与证据：[../research/login-personal/REPORT.md](../research/login-personal/REPORT.md)（包含扫码链路实测、接口字段与未验证项）。

## Capabilities 与存储

`nsh.json` 中声明：

```json
"capabilities": {
  "network": {
      "hosts": ["www.dataj.cc", "jcc.qq.com", "game.gtimg.cn", "apps.game.qq.com", "*.gtimg.cn", "q.qlogo.cn", "mlol.qt.qq.com", "open.weixin.qq.com", "long.open.weixin.qq.com"]
  },
  "clipboard": true,
  "windows": true,
  "application": true
}
```

- `network`：覆盖 API、SSR 页面、官方配置/资料/阵容/公告 JSON、gtimg/qlogo 图片、登录与个人接口。
- `clipboard`：阵容码复制；`windows`：`Window` 与 `desktop` 窗口属性；`application`：标准菜单/托盘等应用能力。
- 收藏与登录会话持久化使用 NSH 核心模块 `Storage`（`nsh.json` 无需额外权限声明）。

## 项目结构

```
desktop/
  App.tsx                     # 窗口（隐藏系统标题栏）、自绘标题栏、路由、全局中文翻译、Toaster、收藏与登录状态加载
  App.test.tsx                # 行为测试（桩数据）12 条（含登录与角色绑定）
  screenshots.test.tsx        # live 网络截图（浅色/深色）+ 桩数据个人页截图
  test-fixtures.ts            # 真实响应形状夹具（含 tier:null、检索器、公告）
  theme-nsh.json              # NSH 官方预设 + 游戏语义 token
  nsh.json                    # 应用清单/capabilities/窗口首帧默认
  src/
    store.ts                  # 路由与跨页筛选状态
    favorites.ts              # 收藏（Storage 持久化）
    profile.ts                # 登录、角色绑定、个人数据状态
    format.ts
    data/
      http.ts
      dataj.ts                # API、SSR initialRows、统计缓存、检索器
      official.ts             # 官方赛季资料、官方阵容、官方公告
      statInfo.ts             # 装备/海克斯/羁绊说明、合成、档位与所属英雄
      zm.ts                   # 微信扫码登录、会话刷新、个人对局接口
      types.ts
    ui/                       # Panel/PageHeader/MetricTile/骨架等组合层
    components/               # AppTitleBar/HeroPortrait/Board/TierBadge/StatsPreview/StatsDetail/RateBars/... 领域组件
    pages/                    # Home/CompList/CompDetail/Explorer/OfficialLineups/.../Favorites/StatsPage/ProfilePage
  shots/                      # 本地验收截图（gitignore，由 nsh test 重新生成）
  DESIGN.md                   # 信息架构、视觉体系、动效清单
```

## 验证记录（2026-12-30，v0.3.0）

### 命令结果

```text
$ nsh check
→ nsh-ui 0.2.1 ships no API record: nsh.json's requirement on it is not checked against what the app uses
✓ No type errors in .

$ nsh build
✓ Built App.tsx into .nsh\out (279.6 KB js, 1.2 MB bytecode, 71ms)

$ nsh test --target windows --headless
✓ 15 tests: 15 passed, 0 failed (3m 35s)（12 条行为测试 + 3 条截图：2 条 live 浅/深 + 1 条桩数据个人页浅/深）
```

以上为界面清理、登录与个人数据、资料库详情，以及第二轮悬浮预览与视觉打磨后的最终复跑结果（2026-12-30）。

Python 侧（CLI/MCP）本轮未改动；`pytest` 34 条通过（推送前已跑）。

### 新增功能验收

- 行为测试（桩数据）12 条：除既有阵容/资料库/总览/检索/公告/收藏外，新增资料库悬浮简介与详情（装备合成/推荐英雄、海克斯阶段、羁绊档位/所属英雄）、登录（扫码桩 → 指标/图表 → 退出）与未自动识别角色的搜索绑定；阵容排行与总览仍有“界面无 dataj / 腾讯 / 数据源 / 官方字样”断言。
- live 截图：新增 `shots/stats-equip-hover-{light,dark}.png`、`shots/stats-equip-detail-{light,dark}.png`、`shots/stats-hex-detail-{light,dark}.png`、`shots/stats-trait-detail-{light,dark}.png`；既有阵容/资料库/推荐阵容截图重拍以确认自绘标题栏与左侧登录入口。
- 个人数据截图（桩数据）：`shots/profile-login-{light,dark}.png`、`shots/profile-{light,dark}.png`。
- 第二轮界面打磨：悬浮预览改为锚定图片右侧、内容宽度跟随卡片（不溢出边框）；指标统一为 `StatStrip` 分隔条；公告改为单卡分组行；阵容/推荐阵容卡片去掉重复的“查看详情/查看阶段站位”底行；装备/海克斯/羁绊详情页头加图标、指标独立成条、栏目用分隔线；海克斯阶段柱图改为柱高=前四率并在下方显示样本。
- 羁绊档位修复：按官方文案里的档位标记（`（3）…（5）…`）拆出每一档效果，K/DA 这类把全部档位写在同一段的条目不再只有第一档有文字（行为测试夹具覆盖 3/5/7 三档）。
- 界面清理：侧边栏底部页脚移除，导航改为「推荐阵容 / 公告」，页头与卡片去掉来源、上游版本等标注；错误提示统一为简短的网络提示，不暴露上游地址。阵容详情页头与阵容码面板各有一个复制按钮（测试分别按 `复制阵容码` 与 `label:复制文本区阵容码` 验证）。
- 自绘标题栏：窗口以 hidden title bar + app 控件运行；截图顶部为应用自己的 40px 标题栏（侧边栏同色品牌区 + 右侧窗口按钮），无双层标题栏。

### 截图

- 浅色/深色：`shots/comp-list-{light,dark}.png`、`shots/comp-detail-{light,dark}.png`、`shots/stats-hero-{light,dark}.png`、`shots/stats-trait-{light,dark}.png`、`shots/official-list-{light,dark}.png`、`shots/official-detail-{light,dark}.png`、`shots/home-{light,dark}.png`、`shots/explorer-{light,dark}.png`、`shots/news-{light,dark}.png`
- 资料库新交互（live）：`shots/stats-equip-hover-{light,dark}.png`、`shots/stats-equip-detail-{light,dark}.png`、`shots/stats-hex-detail-{light,dark}.png`、`shots/stats-trait-detail-{light,dark}.png`
- 个人数据（桩数据）：`shots/profile-login-{light,dark}.png`、`shots/profile-{light,dark}.png`
- 1024 宽：`shots/comp-list-1024.png`、`shots/comp-detail-1024.png`、`shots/stats-hero-1024.png`、`shots/official-list-1024.png`、`shots/official-detail-1024.png`
- 截图均为 `nsh test --target windows --headless` 的 Win32 宿主离屏截图（1920×1230 为 150% 缩放下的 1280×820 窗口）。`shots/` 不入库，运行截图测试即可重新生成。

## 未验证 / 已知限制

- 未在真实 `nsh run` 窗口逐页人工查看（本机此前存在窗口隐藏现象）；未验证真实窗口拖拽、贴边分屏、缩放与字体的真机交互手感（标题栏拖动/双击由 NSH `TitleBar` 原生处理，窗口按钮使用 `windowControl`）。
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
- 未实现：maomi 静态页、数据源状态页、Explorer 高级规则编排、阵容对比、个人单局详情/好友排行。

## 参考手册与文件（实际读过）

Skills：
- `E:\Skills_Server\personal\nsh-entry\SKILL.md`
- `E:\Skills_Server\personal\nsh\SKILL.md`、`references/tsx.md`
- `E:\Skills_Server\personal\nsh-ui\SKILL.md`、`references/combobox.md`、`references/components.md`
- `E:\Skills_Server\personal\nsh-design-guides\SKILL.md`、`references/design-guides.md`
- `E:\Skills_Server\personal\nsh-runtime\SKILL.md`、`refs\local-windows-notes.md`
- `E:\Skills_Server\personal\golden-cc\SKILL.md`
- `E:\Skills_Server\projects\tft-companion\tft-companion\SKILL.md`

在线文档（按需读取）：
- `https://nsh.dev/modules/nsh-desktop.md`（窗口属性、自绘标题栏、windowControl、nsh.json window）
- `https://nsh.dev/elements/title-bar.md`（`TitleBar` 元素）
- `https://nsh.dev/docs/testing-and-trace.md`（网络桩、Storage、选择器）
- `https://nsh.dev/modules/nsh.md`（Storage API）
- `https://nsh.dev/modules/standard-modules.md`（crypto `createHash`）

参考项目（只读）：
- `E:\workspace\golden-cc\src\jcc_cli\sources\dataj.py`、`official.py`、`service.py`（检索器规则与公告签名参考）
- `E:\workspace\golden-cc\src\jcc_cli\formatting.py`（html_to_text 参考）
