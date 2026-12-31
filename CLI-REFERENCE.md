# CLI-REFERENCE — jcc 作业手册（SOP）

> 由 `scripts/gen_cli_reference.py` 从 Click 命令树内省生成命令表；改 CLI 后重跑本脚本。

## 1. 入口与安装

- 免安装运行：`./jcc.cmd <命令>`（仓库根，自动设置 `PYTHONPATH=src`）
- 或：`PYTHONPATH=src python -X utf8 -m jcc_cli <命令>`
- 安装后（可选）：`pip install -e .` → `jcc <命令>` 与 `jcc-mcp`

## 2. 全局契约

- 全局选项必须放在子命令前：`jcc --json comps --limit 3`
- JSON 成功：`{"ok": true, ...service 字段}`；失败：`{"ok": false, "error": "..."}`
- 退出码：`0` 成功；`1` 上游/数据错误（JccError）；`2` 用法错误（Click）
- 缓存：默认写入 `%LOCALAPPDATA%\jcc-cli\cache`（可用 `JCC_CACHE_DIR` 改）；`--no-cache` 禁用、`--refresh` 强制刷新、`--cache-ttl N` 设置有效期；`JCC_NO_CACHE` 等价禁用
- 默认赛季：`JCC_SET` 环境变量，缺省 19；`--set N` 覆盖
- 版本口径：dataj `19.2d` 与官方 `19.19.4 S20` 分开返回，不合并

## 3. 全部命令（内省自代码）

### `jcc`

金铲铲之战（国服）数据 CLI / MCP：dataj 统计 + 腾讯官方公开源 + maomi 静态页。

    示例:
      jcc status
      jcc comps --limit 5
      jcc comp 150 --full
      jcc hero 娑娜 --limit 5
      jcc --json official lineups --limit 5
      jcc maomi comps --limit 5

| 参数 | 类型 | 默认 | 说明 |
|---|---|---|---|
| `--json` | flag | false | 以 JSON 输出（机器可读，全局选项放在子命令前） |
| `--no-cache` | flag | false | 本次不读写本地缓存 |
| `--refresh` | flag | false | 忽略已有缓存，强制重新请求 |
| `--cache-ttl` integer | integer | 3600 | 缓存有效期（秒） |

### `jcc changes`

两个官方版本之间的结构化变动：新增/移除/数值调整（不做解读、摘要或玩法建议）。省略版本时比较当前官方版本与上一版本；只给一个版本时视为 TO。

| 参数 | 类型 | 默认 | 说明 |
|---|---|---|---|
| `[FROM]` | text | — |  |
| `[TO]` | text | — |  |
| `--category` choice | choice | Sentinel.UNSET | 筛选类别（英雄/装备/羁绊/海克斯/机制），可重复 |
| `--keyword` text | text | — | 按名称或调整内容包含过滤 |
| `--only` choice | choice | — | 仅看增强或削弱（按属性语义与数值方向判定，方向不明的条目不计入） |

### `jcc comp`

单套阵容详情（加 --full 拉取统计明细/走势/构筑）

| 参数 | 类型 | 默认 | 说明 |
|---|---|---|---|
| `comp_id` | text | 必填 |  |
| `--set` N | integer | — | 赛季 setId（默认取环境变量 JCC_SET，否则 19） |
| `--version` text | text | — | 游戏版本（默认自动取最新） |
| `--full` | flag | false | 附带英雄/海克斯/装备统计、走势、人口构筑 |

### `jcc comps`

阵容梯队（dataj /comp/rank）

| 参数 | 类型 | 默认 | 说明 |
|---|---|---|---|
| `--set` N | integer | — | 赛季 setId（默认取环境变量 JCC_SET，否则 19） |
| `--version` text | text | — | 游戏版本（默认自动取最新） |
| `--tier` text | text | — | 按梯队过滤，如 S / A |
| `--limit` integer | integer | 20 | 最多显示条数 |

### `jcc draw-log`

抽牌研究日志：手动记录/CSV 导入商店序列；只读统计检验，不预测下一刷

### `jcc draw-log add`

手动追加一条商店记录（5 格，带来源/时间）；只写本地 JSONL

| 参数 | 类型 | 默认 | 说明 |
|---|---|---|---|
| `--file` text | text | — | JSONL 数据文件；默认 JCC_DRAW_LOG 或 %LOCALAPPDATA%/jcc-cli/draw-log.jsonl |
| `--session` text | text | Sentinel.UNSET | 会话 ID（同一局/同一段连续刷新） |
| `--level` integer | integer | Sentinel.UNSET | 当前等级 1–10 |
| `--slots` text | text | Sentinel.UNSET | 5 格商店，如 "娑娜:5\|盖伦:1\|..."；也可只写费用 "4\|2\|..." |
| `--seq` integer | integer | — | 商店序号（默认按会话自动递增） |
| `--source` choice | choice | manual | 采集来源 |
| `--recorded-at` text | text | — | 采集时间（ISO8601，默认当前时间） |
| `--evidence` text | text | — | 截图/证据路径或标识（可选） |
| `--notes` text | text | — | 备注（可选） |
| `--set-id` integer | integer | — | 赛季 setId（可选） |
| `--game-version` text | text | — | 游戏版本（可选） |

### `jcc draw-log analyze`

只读统计检验：费用分布/序列相关/周期/保底；不预测下一刷

| 参数 | 类型 | 默认 | 说明 |
|---|---|---|---|
| `--file` text | text | — | JSONL/JSON/CSV 数据文件；默认 JCC_DRAW_LOG 或 %LOCALAPPDATA%/jcc-cli/draw-log.jsonl |
| `--event` text | text | cost>=4 | 命中事件：cost>=4 / cost:4 / name:英雄名 |
| `--focus-level` integer | integer | — | 序列/槽位/保底检验固定等级（默认出现最多的等级） |
| `--alpha` float | float | 0.05 | 显著性水平；族内 Holm + 全局 Holm 校正 |
| `--permutations` integer | integer | 1000 | lag 置换次数（≥19；建议≥500） |
| `--seed` integer | integer | 20261231 | 置换随机种子 |
| `--max-lag` integer | integer | 10 | 最大 lag |

### `jcc draw-log import`

导入 CSV 到 JSONL 存储（拒绝重复 session+seq）；不改 CSV

| 参数 | 类型 | 默认 | 说明 |
|---|---|---|---|
| `csv_path` | file | 必填 |  |
| `--file` text | text | — | JSONL 数据文件；默认 JCC_DRAW_LOG 或 %LOCALAPPDATA%/jcc-cli/draw-log.jsonl |
| `--source` choice | choice | csv | CSV 行未写 source 列时使用的来源 |

### `jcc equip`

装备统计（dataj /equip）

| 参数 | 类型 | 默认 | 说明 |
|---|---|---|---|
| `query` | text | — |  |
| `--set` N | integer | — | 赛季 setId（默认取环境变量 JCC_SET，否则 19） |
| `--version` text | text | — | 游戏版本（默认自动取最新） |
| `--sort` text | text | — | 排序字段：avgPlacement(默认)/top4Rate/topRate/playRate/sampleCount/name |
| `--limit` integer | integer | 20 | 最多显示条数 |

### `jcc explorer`

数据检索器：按英雄/装备/羁绊/海克斯组合过滤

| 参数 | 类型 | 默认 | 说明 |
|---|---|---|---|
| `--hero` text | text | Sentinel.UNSET | 英雄名或 ID，可重复 |
| `--equip` text | text | Sentinel.UNSET | 装备名或 ID，可重复 |
| `--trait` text | text | Sentinel.UNSET | 羁绊名或 ID，可重复 |
| `--hex` text | text | Sentinel.UNSET | 海克斯名或 ID，可重复 |
| `--set` N | integer | — | 赛季 setId（默认取环境变量 JCC_SET，否则 19） |
| `--version` text | text | — | 游戏版本（默认自动取最新） |

### `jcc hero`

英雄统计（dataj /hero）

| 参数 | 类型 | 默认 | 说明 |
|---|---|---|---|
| `query` | text | — |  |
| `--set` N | integer | — | 赛季 setId（默认取环境变量 JCC_SET，否则 19） |
| `--version` text | text | — | 游戏版本（默认自动取最新） |
| `--sort` text | text | — | 排序字段：avgPlacement(默认)/top4Rate/topRate/playRate/sampleCount/name |
| `--limit` integer | integer | 20 | 最多显示条数 |

### `jcc hex`

海克斯/强化符文统计（dataj /hex）

| 参数 | 类型 | 默认 | 说明 |
|---|---|---|---|
| `query` | text | — |  |
| `--set` N | integer | — | 赛季 setId（默认取环境变量 JCC_SET，否则 19） |
| `--version` text | text | — | 游戏版本（默认自动取最新） |
| `--sort` text | text | — | 排序字段：avgPlacement(默认)/top4Rate/topRate/playRate/sampleCount/name |
| `--limit` integer | integer | 20 | 最多显示条数 |

### `jcc info`

显示工具版本与内置信息（不联网）

### `jcc maomi`

maomitft.com 静态页（仅 /jcc/，遵守 robots）

### `jcc maomi comps`

maomi 静态阵容表

| 参数 | 类型 | 默认 | 说明 |
|---|---|---|---|
| `--tier` text | text | — | 按梯队过滤，如 T0 |
| `--search` text | text | — | 按名称包含过滤 |
| `--limit` integer | integer | 20 | 最多显示条数 |

### `jcc maomi update`

maomi 更新公告正文（slug，如 19-2d）

| 参数 | 类型 | 默认 | 说明 |
|---|---|---|---|
| `slug` | text | 必填 |  |

### `jcc maomi updates`

maomi 更新公告索引

### `jcc mcp`

以 stdio 方式启动 MCP 服务器（等价于 jcc-mcp）

### `jcc odds`

抽卡概率计算器（纯数学，不读取游戏）：当前商店/刷新 N 次命中率、期望刷新与金币

| 参数 | 类型 | 默认 | 说明 |
|---|---|---|---|
| `--level` integer | integer | Sentinel.UNSET | 等级 1–10 |
| `--target` text | text | Sentinel.UNSET | 目标：名称:费用[:已移除张数]，如 娑娜:5:2；也可 费用:已移除 |
| `--gold` integer | integer | — | 当前金币（可选） |
| `--rolls` integer | integer | 1 | 刷新次数 |
| `--roll-cost` integer | integer | 2 | 每次刷新金币 |
| `--shop-size` integer | integer | 5 | 商店格数 |
| `--pool` text | text | — | 每英雄牌池基数：30,25,18,10,9 |
| `--counts` text | text | — | 各费英雄数：15,18,16,22,19 |
| `--pool-removed` text | text | — | 其他英雄已移除张数：1:0,2:0 |
| `--odds` text | text | — | 覆盖本等级费用概率：19,30,35,15,1 |

### `jcc official`

腾讯官方公开源：赛季/阵容库/公告/资料

### `jcc official data`

官方资料原始数据：champions/items/augments/traits

| 参数 | 类型 | 默认 | 说明 |
|---|---|---|---|
| `kind` | choice | 必填 |  |
| `query` | text | — |  |
| `--limit` integer | integer | 20 | 最多显示条数 |

### `jcc official lineup`

官方阵容详情

| 参数 | 类型 | 默认 | 说明 |
|---|---|---|---|
| `lineup_id` | text | 必填 |  |

### `jcc official lineups`

官方阵容库列表

| 参数 | 类型 | 默认 | 说明 |
|---|---|---|---|
| `--search` text | text | — | 按名称包含过滤 |
| `--share-code-only` | flag | false | 只要带掌盟 shareCode 的 |
| `--limit` integer | integer | 20 | 最多显示条数 |

### `jcc official news`

官方公告列表

| 参数 | 类型 | 默认 | 说明 |
|---|---|---|---|
| `--start` integer | integer | 0 | 起始偏移 |
| `--limit` integer | integer | 10 | 条数 |

### `jcc official news-detail`

官方公告正文（纯文本）

| 参数 | 类型 | 默认 | 说明 |
|---|---|---|---|
| `doc_id` | text | 必填 |  |

### `jcc official season`

当前赛季/最新官方版本/数据地址

### `jcc status`

探测三个数据源可用性与最新版本

### `jcc trait`

羁绊统计（dataj /trait）

| 参数 | 类型 | 默认 | 说明 |
|---|---|---|---|
| `query` | text | — |  |
| `--set` N | integer | — | 赛季 setId（默认取环境变量 JCC_SET，否则 19） |
| `--version` text | text | — | 游戏版本（默认自动取最新） |
| `--sort` text | text | — | 排序字段：avgPlacement(默认)/top4Rate/topRate/playRate/sampleCount/name |
| `--limit` integer | integer | 20 | 最多显示条数 |

## 4. 场景 SOP

### S1 确认环境可用
- 触发：开工前、报错后先核对数据源。
- 步骤：`jcc status` → 看三行状态；失败行看说明。
- 判据：dataj 与 official 为 OK 即可用；maomi 失败不影响前两者，也可能是 UA/风控（稍后重试）。

### S2 找当前版本强势阵容
- 触发：想知道版本梯度或抄阵容。
- 步骤：`jcc comps --limit 10` → 记下 S 级阵容 ID → `jcc comp <ID> --full`。
- 判据：输出含 均排/前四/登顶/出场/样本、阵容码、核心海克斯/装备表。

### S3 按手里棋子/装备反查阵容
- 触发：已有主C或核心装，想找可转型阵容。
- 步骤：`jcc explorer --hero 娑娜 --equip 蓝霸符`（可重复多个 `--hero/--equip/--trait/--hex`）。
- 判据：输出 `样本/均排/前四/登顶` 与阵容表；结果太少时减少过滤条件或改用数字 ID。

### S4 查官方阵容库与公告
- 触发：需要官方阵容码/运营原文/版本改了什么。
- 步骤：`jcc official lineups --share-code-only --limit 10` → `jcc official lineup <ID>`；
  `jcc official news --limit 5` → `jcc official news-detail <iDocID>`；
  `jcc official data champions 金克丝`（或 items/augments/traits）。
- 判据：lineup 输出含 shareCode 与 hero_location/levelMap；公告正文为非空纯文本；
  官方版本为 `19.19.4`（S20）。

### S5 对照 maomi 静态页（分阶段海克斯/更新公告）
- 触发：需要 maomi 视角的阵容排行或公告原文。
- 步骤：`jcc maomi comps --tier T0`；`jcc maomi updates`；`jcc maomi update 19-2d`。
- 判据：31 套阵容；9 条公告；正文含版本改动项。注意：只走 robots 允许的 `/jcc/` 静态页。

### S6 给 AI 助手接入（MCP）
- 触发：要让其他 AI/客户端调用这些数据。
- 步骤：配置 stdio MCP 命令 `python -X utf8 -m jcc_cli.mcp`（需 `PYTHONPATH=仓库\src`）或安装后直接用 `jcc-mcp`。
- 判据：`initialize` 返回 `serverInfo.name=jcc`；`tools/list` 返回 17 个 `jcc_*` 工具；`tools/call jcc_status` 返回 `isError:false` 且含三个 source 状态。

### S7 机器可读输出
- 触发：脚本/pipeline 消费。
- 步骤：一律 `jcc --json <命令>`，用 `jq` 或 Python 解析。
- 判据：成功 `ok=true`，失败退出码 1 且 `ok=false`。

### S8 看两个版本改了什么
- 触发：版本更新后想结构化核对英雄/装备/羁绊/海克斯/机制的新增、移除与数值调整。
- 步骤：`jcc changes`（当前版 vs 上一版）或 `jcc changes <FROM> <TO>`；按需加 `--category hero --keyword 安妮 --only nerf`。
- 判据：每条带公告 id/版本数据与日期；方向/解析不确定的标「待确认」；公告无调整章节或缺失时输出「解析提示」，不生成解读/摘要/玩法建议。

### S9 抽牌规律研究（只读，不预测）
- 触发：要手动记录/导入商店序列并做统计检验；**不是**预测下一刷。
- 步骤：`jcc draw-log add --session s1 --level 7 --slots "A:4|B:1|C:2|D:3|E:2"`（写 JSONL）；`jcc draw-log import <csv>`；`jcc --json draw-log analyze --file <数据>`。
- 判据：输出含证据状态、样本量、多重检验与结论；合成数据只验证流程；真实样本未采集时不写有/无偏差结论。协议见 `research/draw-pattern/REPORT.md`。

## 5. 错误码速查

| 现象 | 含义 / 处置 |
|---|---|
| `HTTP 404: ...` | 资源/ID 不存在（如 comp 999999）或上游路径变了 |
| `dataj 业务错误 code=...` | dataj 业务码非 200；重试或看 message |
| `dataj 页面响应里没有 initialRows` | dataj 页面结构变更，需更新 `extract_initial_rows` |
| `网络错误 ...` | 超时/连接失败，已自动重试 2 次；检查网络或稍后再试 |
| `maomi 只允许访问 /jcc/ 静态页` | 违反 robots 的路径被代码层拦截 |
| MCP `-32601` | method 不存在；`-32602` | 工具名/参数错误；工具执行失败看 `result.isError=true` |
| MCP 工具返回 `错误: ...` | 上游失败，按对应 CLI 命令同样排查 |

## 6. 坑表

- dataj `comp` 类接口缺 `gameVersion` 会 400；explorer 用 `version` 字段。
- dataj 检索器返回 HTTP 201 但 body `code=200`，不要按 HTTP 200 判断成功。
- dataj 的 `/hero`、`/equip`、`/hex`、`/trait` 统计没有 JSON API，只能解析 SSR `initialRows`。
- 同名英雄在 dataj 可能有多行（如娑娜 6 个 heroId）；按名字过滤时工具取 sampleCount 最大的一行，要精确指定请传数字 ID。
- maomi 需要浏览器 UA；裸 curl 会 403。
- datatft 未接入（探测期间触发 IP 风控，提示约 1h56m 解封）。

