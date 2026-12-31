# 金铲铲助手（golden-cc）功能调研：竞品功能 / 新增建议 / 外挂原理

- 日期：2026-12-31（Asia/Shanghai）
- 对象：`desktop/` 金铲铲助手 v0.3.0 + `jcc` CLI + `jcc-mcp`
- 方法：桌面应用 README/源码盘点 + 竞品官网/App Store/GitHub README 抓取 + Riot 官方公告与开发者文章 + 社区数学分析；外部说法按「已验证 / 未验证 / 已证伪」标注
- 说明：本报告只做调研与建议，未改动任何功能代码；最终做哪些由你决定

## 0. 结论先行

1. **竞品已经不只是「数据站」**：海外产品把「阵容梯队 + 检索器 + 阵容工坊 + 局内悬浮窗 + 战绩复盘 + AI」做成一条链；国服同类（铲奕局、JCC-Assistant、TDE、JinChanChanTool）在「阵容工坊 / 自动拿牌 / OCR 悬浮窗」上卷得很重。
2. **golden-cc 的差异化位置**：桌面原生 + CLI + MCP，数据口径（dataj / 官方 / maomi）和 NSH 原生界面已经比较完整；真正缺的是 3 类**静态工具**：
   - 概率类：抽卡/D 牌概率计算器、散件需求计算；
   - 构筑类：阵容工坊/模拟器、羁绊计算、阵容码导入、阵容对比；
   - 信息类：版本变动解读、个人战绩深化、数据新鲜度/离线快照。
3. **不建议做**：局内实时识别推荐、自动拿牌/自动 D 牌、牌库透视、未来商店/掉落预测。Riot 官方规则明确把「预测未来商店 / 基于当前对局状态的动态信息 / 自动推荐当前决策」列为禁止能力，且 2026-10-06 起默认阻止未知第三方应用读取游戏内存；2026-12-30 Riot 又对「对局内用 AI 代打」发出封禁警告。国服反作弊细则未公开核实，但风险方向一致。
4. **关于「洗牌外挂」**：没有找到可信技术证据表明外挂能预测或篡改下一次商店；广告里的「洗牌/牌浪/概率优化」更可能是：① 自动刷新商店 + 自动拿牌（OCR/点击脚本）被叫成「洗牌」；② 改本地显示/骗局。**伪随机 ≠ 有可预测规律**：伪随机只是「种子确定则序列确定」，而 seed/state 不在玩家手里，客户端也没有可见的预生成牌序；「牌浪」的社区数学分析只发现极小且不可利用的效应（见 5.2）。
5. **建议首期（P0）**：抽卡概率计算器、阵容对比、版本变动/公告解读、个人数据深化、数据新鲜度与离线快照（外加自动同步）。**二期（P1）**：阵容工坊、散件规划、赛季机制工具箱（S19 史密奇/琴女等）、静态海克斯决策、分享图、桌面托盘/快捷键/自动更新、赛前赛后 AI 教练。

## 1. 现有能力盘点（v0.3.0）

| 模块 | 已有 |
|---|---|
| 总览 | 赛季横幅、强势阵容、资料 Top5、最新公告、快捷入口、刷新全部 |
| 阵容 | 梯队榜（卡片/表格、筛选、搜索、排序）、阵容详情（4×7 站位、羁绊、名次分布、阵容码、英雄统计、海克斯、装备、阶段构筑、趋势） |
| 检索 | 英雄/装备/羁绊/海克斯多选 AND 检索 |
| 官方阵容 | 49 套官方阵容、阶段站位、海克斯推荐/可替换、运营攻略、阵容码复制 |
| 公告 | 列表/正文/搜索 |
| 收藏 | 阵容与官方阵容收藏（本地 Storage 持久化） |
| 资料库 | 英雄/装备/海克斯/羁绊统计、详情、合成路径、档位、B 站视频讲解 |
| 我的数据 | 微信扫码登录、角色绑定、段位/场次/吃鸡/前四/名次分布/最近约 35 局 |
| AI | 6 张提示词卡片（复制）、MCP 配置页（15 个工具） |
| CLI/MCP | `jcc` 命令与 `jcc-mcp` 15 个工具、缓存、JSON 契约 |

## 2. 竞品功能地图

### 2.1 海外 / 英文产品

| 产品 | 形态 | 已核实功能（官方页面） | 来源 |
|---|---|---|---|
| tactics.tools | 网站 | 阵容梯队与统计；Explorer 按英雄/羁绊/海克斯/装备组合过滤对比；Team Builder 阵容规划 | tactics.tools/tc/explorer、/tc/team-builder、/team-compositions |
| MetaTFT | 网站 + 桌面 App（Overwolf 或独立） | 阵容与统计；局内 overlay；Lobby Scouting、Win Chance、Matchmaking Tracking、Detailed Match Histories、App-only 数据（前期阵容、细分战绩）、Interactive Comp Tracker（勾选已收集棋子、固定常用阵容） | metatft.com/download、metatft.com/guides/how-to-use-the-metatft-app |
| Blitz.gg | 桌面 overlay | 阵容/装备信息、海克斯梯度、升级节奏计算、对手交手记录（Matchup Tracking）、Comps/Leveling/Augment/Matchup overlay | blitz.gg/overlays/tft |
| Mobalytics | 网站 + 桌面 overlay | 自动海克斯建议、每日更新精选阵容、前期/中期/吃鸡攻略、商店核心牌高亮、装备速查表、Lobby Scouting、社区阵容导入 | mobalytics.gg/tft/glp/app-download、/tft/comp-builder |
| TFTCalculator | 本地桌面工具 | 最多 4 个目标的抽卡概率精确/近似计算、不同等级对比；明确声明不读游戏数据、不输入游戏 | github.com/StarscapeTFT/TFTCalculator |
| NoxuTFT | 订阅网站/工具（厂商自述） | 自称：牌库实时计数、按阵容评分的海克斯、棋盘站位箭头、自动站位；页面同时承认「改概率/看隐藏信息」是骗局或被检测（厂商自述，未独立验证） | noxutft.com/tft-cheats、/zh/pricing |
| TFT Compass（2026） | Windows 浮窗（厂商自述） | 声称读取真实对局状态（棋盘/备战席/商店/金币/海克斯/全部对手）、实时牌池计数、海克斯评分、商店 BUY/CONSIDER/SKIP、自动 D 牌（F5）、一键站位、阵容构建、对手侦察、胜率估计；Pro $24.99/月 | tftcompass.gg |
| TFTSense（2026） | Windows 浮窗（厂商自述） | 声称纯 CV 读自己屏幕、无内存/注入/输入自动化；实时教练、商店建议、经济节奏、站位、装备、分阶段海克斯、大厅侦察、复盘分析、计算器、自动更新 | tftsense.gg/features |

### 2.2 国服 / 开源工具

| 产品 | 形态 | 功能要点 | 来源 |
|---|---|---|---|
| 铲奕局（jcc-helper） | Web/PWA + Android WebView | 官方阵容库与搜索、阵容详情（阶段站位/羁绊/运营/海克斯/追三/替换/阵容码复制）、智能推荐（输入阶段/等级/金币/血量/英雄/装备/海克斯，输出匹配分/理由/缺口/拿牌优先级）、**阵容对比（≤3 套）**、图鉴与装备合成、公告版本解读、收藏/账号/消息/反馈、Canvas 分享图、PWA 离线外壳 | github.com/mikey0253z-spec/jcc-helper |
| JCC-Assistant | Windows 桌面（Tauri） | 阵容工坊（4×7 六边形站位、拖拽、装备、海克斯、羁绊统计、变阵、阵容码导入）、局内悬浮阵容面板（穿透点击）、OCR+头像识别、**自动拿牌/自动 D 牌**、海克斯卡片评分高亮、全局热键、多种输入设备（README 自述 WinAPI 在 PC 端会被检测） | github.com/Guyu3418/JCC-Assistant |
| TDE（TFT_Decision_Engine） | Windows 桌面（纯本地视觉） | 云/铲双端；OCR/OpenCV 读商店/金币/血量/羁绊/海克斯/装备；Top3 阵容推荐、站位、锁阵；S19 史密奇 9 羁绊 Beam Search、琴女合奏池、解锁表；MetaTFT 分档位榜/DataJ；本地对局历史复盘看板；阵容码互导；静默轮询+悬浮窗 | github.com/Nekodake/TFT_Decision_Engine |
| JinChanChanTool | Windows 桌面 | OCR 识别商店 → 匹配目标英雄 → 模拟点击；自动拿牌/自动刷新；阵容管理（3 变阵）；商店高亮；多赛季/多语言/GPU 推理 | github.com/XJYdemons/JinChanChanTool |
| 掌上英雄联盟（掌盟） | 官方 App | 金铲铲专区：国服数据、阵容与阵容码、个人战绩、好友列表/状态、英雄资料、资讯 | App Store 页面 |
| 云顶攻略助手 / 铲铲阵容助手 | 移动 App | 热门阵容/评级/站位/过渡、智能推荐（按场上英雄装备）、英雄/装备/羁绊/海克斯资料、装备合成、站位模拟 | App Store 页面 |
| TFT-Copilot（2026） | Windows/Python | 截图（上传/粘贴）→ 视觉服务识别盘面 → 阵容规划/海克斯/roll 决策/站位/agent 教练；FastAPI 后端；无 MCP | github.com/ZhongliangGuo/TFT-Copilot |
| tftclarity（2026） | Web + Windows 小窗 | 自然语言查询、装备/阵容分析、图鉴/公告、战绩与 AI 复盘（带证据账本）、玩家池（1–15 人、分享码、双池对比）、MetaTFT 对局 MCP 与 B 站视频 MCP；明确不做实时读屏/自动操作 | github.com/Chencc7002/tftclarity |
| tft-mcp 系列（第三方 MCP） | MCP 服务 | 提供 TFT 数据/战绩类 MCP 工具；目前无官方 MCP | github.com/MrBridgeHQ/tft-mcp、github.com/GeLi2001/tft-mcp-server |

### 2.3 功能矩阵（只列对 golden-cc 有参考意义的项）

| 功能 | tactics | MetaTFT | Blitz | Mobalytics | 铲奕局 | JCC-Assistant | TDE | 掌盟 | golden-cc 现状 |
|---|---|---|---|---|---|---|---|---|---|
| 梯队/统计/检索 | ✓ | ✓ | ✓ | ✓ | ✓ | 部分 | ✓ | ✓ | ✓ |
| 阵容工坊/站位编辑 | 规划器 | 阵容跟踪 | — | ✓ | — | ✓ | ✓ | 阵容码 | ✗ |
| 阵容对比 | — | — | — | — | ✓ | — | — | — | ✗ |
| 抽卡/牌池概率计算 | — | 牌池表 | — | — | — | — | 部分 | — | ✗ |
| 牌库计数/对手侦察 | 未确认 | Lobby Scouting（对手） | — | Lobby Scouting | — | OCR | OCR 读取 | — | ✗（也不建议做实时版） |
| 局内悬浮窗 | — | ✓ | ✓ | ✓ | — | ✓ | ✓ | — | ✗ |
| 自动操作（拿牌/D 牌） | — | — | — | — | — | ✓ | — | — | ✗（不做） |
| 个人战绩/复盘 | — | ✓ | — | — | — | — | 本地看板 | ✓ | ✓（较基础） |
| 公告/版本解读 | — | — | — | — | ✓ | — | — | ✓ | 公告有，解读无 |
| 账号/收藏/社区 | — | — | — | 社区阵容 | ✓ | — | 分享码 | ✓ | 本地收藏 |
| 分享图/深链 | — | — | — | — | ✓ | — | 分享码 | — | ✗ |
| AI 教练/对话 | — | — | — | 海克斯建议 | — | — | 规则推荐 | — | 提示词卡片（非对话） |
| MCP/API | — | — | — | — | — | — | — | — | ✓ |

> 2026 年新工具（TFT Compass、TFTSense、NoxuTFT、tftclarity、TFT-Copilot）另见 2.1/2.2；它们的「安全/合规」表述均为厂商自述，与 Riot 第 5 节规则存在冲突点。

### 2.4 2026 趋势

- **局内 overlay 已经是海外标配**（MetaTFT / Blitz / Mobalytics），但 Riot 2026 起收紧内存读取，只允许走官方 API；纯 OCR 路线（TDE）继续存在。
- **2026 新工具的卖点转向「实时牌池计数 + 屏幕视觉 + AI 对话」**：NoxuTFT、TFT Compass、TFTSense 都把实时剩余张数/牌池计数放在首页；TFT-Copilot/tftclarity 用 LLM agent 做规划与复盘；TFTSense/TDE 明确「不读内存、不自动输入」，TFT Compass 则声称自动 D 牌/自动买牌。
- **AI 从 ML 胜率升级到 LLM 教练**：MetaTFT 仍是神经网络胜率预测（非对话）；第三方开源工具已支持用户自带 Key 的对话与证据约束复盘；主流数据站尚未提供官方对话教练（未确认）。
- **MCP 仍是第三方自发**：已有 TFT 数据/战绩类 MCP 服务（MrBridgeHQ/tft-mcp、GeLi2001/tft-mcp-server），主流数据站未公布官方 MCP（未确认）。
- **自动化分两派**：JCC-Assistant/JinChanChanTool 保留自动拿牌/自动 D 牌；TDE/TFTSense 明确拒绝输入自动化；TFT Compass 声称自动操作——后者与 Riot 规则冲突，且国服封号风险高。
- **分档位榜单、自定义推荐池、阵容码互导、复盘看板**成为国服开源工具的新增点（TDE v2.1.x）。
- **赛季机制求解器**（史密奇 9 羁绊、琴女合奏池）是高价值差异化，且不涉及局内读取。
- **AI 相关**：Riot 2026-12-30 明确警告「对局内用 AI 代打会被处理」；赛前/赛后的数据分析工具仍有空间。
- 厂商页面宣称的「牌库实时计数 / 概率提升 / 自动站位」需谨慎看待：一部分与 Riot 第三方工具规则冲突，且未独立验证。

## 3. 新增功能建议（按优先级）

规模：S ≈ 1–2 天，M ≈ 3–7 天，L ≈ 1–3 周（单人、熟悉代码库后的粗估）。

| 编号 | 功能 | 价值 | 形态 | 规模 | 风险/备注 |
|---|---|---|---|---|---|
| F1 | **抽卡/D 牌概率计算器** | 高：每次 D 牌都用得上；纯数学、可离线、合规 | CLI `jcc odds` + MCP 工具 + 桌面页 | S–M | 无合规风险；需支持同费多目标、已有张数、等级概率、金币/刷新次数、期望值；国服牌池数量需与数据源核对（当前只核实到云顶 S19：30/25/18/10/9） |
| F2 | **阵容对比**（2–3 套） | 高：已有收藏/详情数据，可直接拼 | 桌面页 + CLI/MCP | S | 对比指标、英雄/装备差异、羁绊、站位、运营节奏 |
| F3 | **版本变动/公告解读** | 高：公告已有，缺结构化「哪些英雄/装备/羁绊/海克斯改了」 | 桌面 + CLI | M | 解析官方公告的准确率需逐条验证；可先人工/半自动标签 |
| F4 | **全局搜索 + 拼音/首字母 + 保存筛选** | 中：资料库/阵容/检索器分散 | 桌面 | S | 可复用现有检索与 Combobox |
| F5 | **个人数据深化** | 中高：最近 35 局基础上加段位/胜点曲线、按赛季/模式筛选、常用阵容与吃鸡率、导出 | 桌面 + CLI | M | 非公开接口有失效/下线风险，界面需明确「非官方」；不要新增敏感权限 |
| F6 | **数据新鲜度 + 离线快照 + 自动同步/更新提醒** | 中高：当前按需缓存，无「数据截止时间」与离线兜底 | CLI/MCP/桌面 | M | dataj SSR 易变；加 fixture 测试、失败降级、数据时间显示 |
| F7 | **阵容工坊/模拟器** | 高：竞品标配，且能衔接收藏/阵容码/检索 | 桌面 + CLI/MCP | L | 复用 `Board`、`statInfo`；需要羁绊计算（含纹章/召唤物/特殊人口）、装备分配、变阵、阵容码导入导出 |
| F8 | **散件/装备规划** | 中高：给定阵容算散件需求、已有散件对比、选秀优先级 | 桌面 + CLI | S–M | 依赖 F7 或至少阵容数据结构 |
| F9 | **赛季机制工具箱** | 中高（差异化）：S19 史密奇 9 羁绊求解、琴女合奏池、解锁表 | 桌面 + CLI | M–L | 赛季专属，版本一换会贬值；纯静态、无合规风险；可复用 TDE 公开思路（注意许可） |
| F10 | **静态海克斯决策** | 中：按阶段/阵容/已有海克斯筛选与对比；不做局内实时 | 桌面 + CLI | S–M | 与 F7 联动；不要做对局内 OCR 推荐 |
| F11 | **分享图/深链** | 中：用 Canvas 生成阵容卡；复制链接/阵容码 | 桌面 | S | 无 |
| F12 | **桌面体验：托盘/最小化/快捷键/自动更新/系统通知** | 中：竞品已有；当前应用无托盘、自动更新 | 桌面 | S–M | NSH 能力需核实；通知只在有新公告/新版本时 |
| F13 | **AI 教练（仅赛前/赛后）+ MCP 扩展** | 中：把 15 个工具真正接成对话；加入 F1/F2/F3/F9 工具 | 桌面/MCP | M | 不在对局内运行；需 BYO API Key 或本地模型；Riot 对局内 AI 警告 |
| F14 | 局内悬浮窗 / 牌库透视 / 自动操作 / 抽牌预测 | 高（但） | — | L | **不建议**：与 Riot 规则冲突、国服封号风险、无法验证「预测」；见第 5 节 |
| F15 | 伤害/战斗模拟器 | 中（硬核） | 桌面 | L+ | 需要完整战斗公式与数据，非当前数据源能支撑 |
| F16 | 账号/云同步/社区评价/评论 | 中（若公开运营） | 服务端 | L+ | 需要后端、审核、隐私合规；当前定位可先不做 |

## 4. 现有功能完善清单

| 模块 | 缺口/问题 | 建议 |
|---|---|---|
| 数据源 | dataj SSR 依赖 `initialRows` 结构；无离线快照；无「数据截止时间」 | 增加解析 fixture 测试与降级提示；本地快照；UI 显示数据时间；datatft 仍风控不接 |
| 版本口径 | dataj `19.2d` 与官方 `19.19.4 S20` 混用时用户易困惑 | 桌面 UI 并列展示两个口径并标注来源口径；不要强行映射 |
| 检索器 | 仅 AND；不支持排除条件、保存条件、分享结果 | 增加 exclude、保存筛选、结果导出、从结果直接对比 |
| 详情 | 阵容码只能复制不能导入；无散件需求；无分享图；阶段仅有官方阵容有完整数据 | 与 F7/F8/F11 衔接；阵容码解析；展示缺失字段而不是空 |
| 资料库 | 搜索/排序有，但缺拼音；视频源依赖 B 站 | 拼音/首字母搜索；视频结果缓存与失败兜底；条目内对比（如装备 × 英雄） |
| 我的数据 | 仅最近约 35 局、无段位趋势/筛选/同角色切换；非官方登录可能顶号 | 增加筛选/曲线/导出；登录前明示风险；多角色/会话过期处理；不做绕过风控 |
| AI/MCP | 提示词只能复制；MCP 15 个工具无资源/提示词 | 新增工具（odds/compare/patch-diff/team-validate）；MCP prompts/resources；与桌面 AI 页联动 |
| 工程 | 无自动更新/托盘；`DESIGN.md` 还写着「不做 UI」，与现状不符 | 更新设计文档；检查更新/自动更新；托盘/快捷键；错误详情写本地日志但不暴露给用户 |
| 测试 | 新增功能需 fixture/截图测试 | 每个新数据解析加离线 fixture；沿用 headless live 截图验收 |

## 5. 外挂调研：原理、品类与「洗牌」

> 只做机制说明，不提供实现细节；不下载、不运行外挂。

### 5.1 品类表

| 类型 | 名义功能 | 技术手法（概念） | 现实约束 |
|---|---|---|---|
| 内存读取/修改 | 看对手棋盘、金币、牌库；改金币/商店 | 读游戏进程内存（PC：CE/pyMeow；安卓：root + GG/Frida 等） | Riot 2026-10-06 起默认阻止未知第三方应用访问游戏内存，2027-04 后覆盖全部应用；内存数据多为客户端展示值，改本地不等于改服务端 |
| 注入/Hook | 拦截抽取逻辑、伪造结果 | DLL 注入、hook 函数、替换客户端逻辑 | 反作弊检测；服务端校验；高风险 |
| 封包截获/改包 | 提前拿到结果、改请求 | 中间人/抓包/重放 | 加密与校验；修改请求易被服务端拒绝；封号 |
| OCR + 模拟输入 | 自动拿牌、自动 D 牌、海克斯高亮 | 截屏/OCR/模板匹配 → 匹配目标 → 模拟鼠标键盘/ADB | 不读内存但仍是自动化；Riot 规则禁止「代替玩家操作」；行为检测、封号 |
| 记牌器/牌池显示 | 显示各英雄剩余张数 | 读内存或 OCR 可见信息 + 本地计数 | Riot 2019 规则禁止「基于全场当前棋子计算抽中概率」等动态状态信息；国服规则未公开核实 |
| 「洗牌/牌浪/概率优化」 | 预测下一刷、指定概率提升 | 宣称利用 PRNG 规律或改概率 | 无可信证据；多与自动 D 牌混淆或为引流/骗局；Riot 明确把「精确预测未来抽牌/未来装备」列为禁止能力 |
| 挂机/多开 Bot | 自动整局、刷代币 | 脚本 + 图像识别 + 自动排队 | Riot 处罚可至永久封禁；开源 TFT-Bot README 已警告用户被封 |

### 5.2 抽牌机制与「洗牌」为何不可预测

1. **商店生成**（社区/工具站整理，官方未逐行公开；国服金铲铲仅见中文社区同构说明，未见腾讯逐条文档）：每个商店 5 格，先按等级概率决定每格费用，再从该费用、仍在共享牌池中的英雄里随机抽；8 名玩家共用一个牌池，买走移除、卖出/淘汰归还；商店里展示但还没买的牌在刷新前也临时占着牌池。云顶 S19 牌池基数（每英雄）为 1/2/3/4/5 费 = 30/25/18/10/9（MetaTFT、esportstales、tftflow 三处一致；金铲铲国服是否一致未核实）。
2. **伪随机的含义**：PRNG 是「种子 + 算法 → 序列」的确定性函数；只有 seed/state 已知时才可推演。TFT 客户端没有可见的预生成牌序，公开 API 不提供 seed 或未来结果；Riot 未公开逐字实现，但规则、反作弊口径与社区技术共识都指向「服务端生成当前结果、每次从共享计数池按等级概率抽」，观察到的「连出」不能反推下一抽。Riot 也没有公布过「连续不中后提升概率」的保底/牌浪机制。可确证的是第三方规则、处罚与内存封锁，不是服务端代码细节。
3. **官方口径**：Riot 2019-10-11 开发者角《Our Approach to Teamfight Tactics Third-Party Tools》明确禁止三类能力：预测未来抽牌/未来装备掉落（「RNG godmodes」）、基于当前对局状态的动态信息（全场牌数、对手棋盘/经济等）、按当前状态自动推荐决策；2020-05-08 官方 /dev 文章再次重申（静态赛前推荐可以，实时随对局调整的推荐不可以）。2026-09-29 公告、2026-10-06 起对未知第三方应用默认阻止读取游戏内存；已知/批准工具有宽限至 2027-04，之后必须迁到官方 API；公告明确该变更本身不导致封号，但脚本/作弊仍按既有规则处罚。
4. **「牌浪」**：社区数学分析（Reddit CompetitiveTFT 1ivx5vs）给出：看到 2 张 vs 0 张目标牌时，其他店 0 张的后验概率为 46.9% vs 39.2%，但找一张 4 费的期望成本只从 19.1 金降到 18.8 金；另一份分析约为多 0.07 张 / 0.02% / 约 1428 次双 roll 才多 1 张 → 不应改变决策，更不能预测下一店。这些是社区分析，不是官方数据。
5. **可合法计算的部分**：给定等级概率、牌池数量、已持有/已见张数，算「N 次刷新内至少出 1 张」的概率与期望金币——这是静态计算器（如 TFTCalculator），不读取游戏、不预测未来。
6. **「洗牌」最可能的指向**：中文广告里「洗牌/无限 D」常指自动刷新商店（D 牌）+ 自动拿牌的脚本，而不是操纵 RNG；「概率优化/指定概率提升」则是营销话术或改本地显示。未找到可信技术证据证明存在可预测/可篡改下一刷的外挂；相关产品无法验证真实实现。

### 5.3 判定表

| 说法 | 判定 | 依据 |
|---|---|---|
| 商店按等级概率+共享牌池生成 | 已验证（TFT；社区/工具站口径，官方未逐行公开；金铲铲仅社区同构证据） | tftips.app/en/specs/shop；tft.ninja、MetaTFT shop odds 表 |
| S19 云顶牌池 30/25/18/10/9 | 已验证（三源一致） | metatft.com/tables/shop-odds；esportstales；tftflow |
| 外挂可预测/篡改下一刷 | 未验证（仅广告宣称；未找到可复现案例） | GitHub/Reddit/安全研究/新闻检索；中文辅助站仅广告 |
| 「牌浪」可利用 | 已证伪（社区数学分析：效应可忽略） | Reddit CompetitiveTFT 1ivx5vs、1is5btp |
| Riot 禁止预测未来抽牌等能力 | 已验证（2019-10-11；2020-05-08 重申） | Riot 开发者角（archive.runeterra.net）；leagueoflegends.com/dev/dev-anti-cheat-in-lol-more |
| Riot 2026-10-06 起阻止未知第三方读内存 | 已验证（公告 2026-09-29；宽限至 2027-04；官方 API 唯一允许机制；本身不导致封号） | Riot Support《Game Memory Access Removed for Third Party Apps》 |
| 脚本/自动化可被永久封禁 | 已验证 | Riot Support《Third Party Applications》 |
| 封包截获作为 TFT 外挂 | 未验证（无公开可信案例） | 检索未见公开可复现案例 |
| Riot 2026-12-30 警告对局内 AI | 已验证 | InvenGlobal 报道（Bryce Blum / Alex 的 X 帖） |
| 国服金铲铲反作弊细则与处罚力度 | 未验证（腾讯未公开细则） | 无可靠公开来源 |

### 5.4 合规红线（建议写进项目约束）

- 不读取/修改游戏内存，不注入、不 Hook、不抓包；
- 不做自动拿牌/自动 D 牌/自动站位/挂机；
- 不做基于实时对局状态的动态推荐/牌库透视；
- 不做「预测下一刷/掉落」功能；
- 若未来做 OCR 悬浮窗，只做静态阵容展示（不识别对局状态、不推荐操作），并先评估腾讯与 Riot 的规则——即便如此仍有风险，建议默认不做。

## 6. 待你定夺（建议清单）

| 选择 | 包含 | 预期 |
|---|---|---|
| 方案 A（推荐）| F1 + F2 + F3 + F5 + F6 | 2 周内可交付一批高频、低风险功能：概率计算、阵容对比、版本解读、战绩深化、数据可靠性 |
| 方案 B | A + F7 + F8 + F9 + F10 | 再加 2–4 周，补齐竞品最显眼的构筑/赛季机制能力 |
| 方案 C | B + F11 + F12 + F13 | 体验与 AI 化，适合准备长期运营/公开分发 |
| 不做 | F14 + F15 + F16 | 合规风险高 / 数据不足 / 需要后端 |

你圈定编号后，我再给出拆分到文件与接口的实现排期。

## 7. 来源

- Riot K3o,《Our Approach to Teamfight Tactics Third-Party Tools》, 2019-10-11：https://boards.na.leagueoflegends.com/en/c/developer-corner/YvAMskwh-our-approach-to-teamfight-tactics-third-party-tools（存档：https://web.archive.org/web/20200314091618/https://boards.na.leagueoflegends.com/en/c/developer-corner/YvAMskwh-our-approach-to-teamfight-tactics-third-party-tools）
- Riot,《Dev: Anti-Cheat in LoL and More》, 2020-05-08：https://www.leagueoflegends.com/en-us/news/dev/dev-anti-cheat-in-lol-more/
- Riot TFT 开发者文章《TFT Set 1 Learnings》：https://teamfighttactics.leagueoflegends.com/en-us/news/dev/dev-tft-set-1-learnings/
- Riot Support,《Third Party Applications》：https://support.riotgames.com/en-us/riot/events/third-party-applications
- Riot Support,《Game Memory Access Removed for Third Party Apps》：https://support.riotgames.com/en-us/riot/performance/game-memory-access-removed-for-third-party-apps
- Riot Community Pact：https://riotgames.com/en/community-pact
- InvenGlobal,《"Expect heavy punishment": Riot's TFT esports head warns over AI play》, 2026-12-30：https://invenglobal.com/articles/30667/expect-heavy-punishment-riots-tft-esports-head-warns-over-ai-play
- TF Tips, Shop specs：https://tftips.app/en/specs/shop
- TFT Ninja, The Shop：https://tft.ninja/guides/game-mechanics/the-shop
- Reddit, Proving and debunking "Lucky Waves"：https://reddit.com/r/CompetitiveTFT/comments/1ivx5vs/proving_and_debunking_both_lucky_waves_with
- Reddit, 另一份「牌浪」代码验证：https://reddit.com/r/CompetitiveTFT/comments/1is5btp/i_write_a_code_to_disprove_card_wave_do_i_have_to
- Blitz, What is wave theory：https://blitz.gg/tft/articles/what-is-wave-theory
- Reddit, TFT shop rolls（第二刷是否已注定）：https://reddit.com/r/TeamfightTactics/comments/1ihbrz4/tft_shop_rolls_second_shop_determined
- MetaTFT shop odds：https://metatft.com/tables/shop-odds
- esportstales, champion pool size and draw chances：https://esportstales.com/teamfight-tactics/champion-pool-size-and-draw-chances
- TFT Flow, Set 19 shop odds/pool size：https://tftflow.com/tables/set19/shop-odds-pool-size-xp-table
- tactics.tools Explorer / Team Builder / Team Compositions：https://tactics.tools/tc/explorer、https://tactics.tools/tc/team-builder、https://tactics.tools/team-compositions
- MetaTFT App：https://metatft.com/download、https://metatft.com/guides/how-to-use-the-metatft-app
- Blitz TFT Overlays：https://blitz.gg/overlays/tft
- Mobalytics TFT App：https://mobalytics.gg/tft/glp/app-download、https://mobalytics.gg/tft/comp-builder
- TFTCalculator：https://github.com/StarscapeTFT/TFTCalculator
- NoxuTFT（厂商自述）：https://noxutft.com/tft-cheats
- TFT Compass（厂商自述）：https://tftcompass.gg
- TFTSense（厂商自述）：https://tftsense.gg/features
- TFT-Copilot：https://github.com/ZhongliangGuo/TFT-Copilot
- tftclarity：https://github.com/Chencc7002/tftclarity
- tft-mcp：https://github.com/MrBridgeHQ/tft-mcp、https://github.com/GeLi2001/tft-mcp-server
- 铲奕局（jcc-helper）：https://github.com/mikey0253z-spec/jcc-helper
- JCC-Assistant：https://github.com/Guyu3418/JCC-Assistant
- TFT_Decision_Engine：https://github.com/Nekodake/TFT_Decision_Engine
- JinChanChanTool：https://github.com/XJYdemons/JinChanChanTool
- TFT-Bot：https://github.com/fittwitt/TFT-Bot
- 掌上英雄联盟 App Store：https://apps.apple.com/cn/app/id475666808
- 云顶攻略助手 App Store：https://apps.apple.com/us/app/id1554801875
- 铲铲阵容助手 App Store：https://apps.apple.com/cn/app/id6761166866
- 项目内文档：README.md、DESIGN.md、desktop/README.md、research/ai-origin/REPORT.md
