# TEST.md — 测试计划

## 范围

- 离线单测：缓存、HTTP 错误包装（间接）、解析器、service 过滤/排序、CLI、MCP。
- 不依赖网络：所有单测用合成数据或 monkeypatch 替换 `service` 函数。
- 实网冒烟单独执行（见下），不计入 pytest。

## 文件与用例

| 文件 | 内容 |
|---|---|
| `tests/test_cache.py` | 缓存读写、TTL 过期、refresh/禁用、`cached()` 回退 |
| `tests/test_formatting.py` | 表格对齐（中文全角宽度）、数值格式化、HTML→文本 |
| `tests/test_dataj_parsers.py` | RSC `initialRows` 提取（正常/缺失/多 chunk 拼接）、`resolve_version` 取最新、`stats` 搜索/排序/limit、`comps` tier/limit、explorer 目标名→ID 解析与规则体 |
| `tests/test_official_parsers.py` | basicConfig 变量与 lineup_url 解析、公告 md5 签名、官方阵容 detail JSON 解析、maomi 阵容表格与公告索引解析 |
| `tests/test_changes.py` | 版本公告调整章节解析、版本数据差异、来源合并、方向判定、版本匹配、service 筛选与错误提示 |
| `tests/test_cli.py` | `--json` 契约、错误退出码、子命令参数传递（monkeypatch service） |
| `tests/test_mcp.py` | handle_message 协议（initialize/tools/list/tools/call/未知工具/未知方法）、子进程 stdio 冒烟 |
| `tests/test_drawstats.py` | 卡方/非中心卡方、Wilson/Newcombe 区间、Fisher 精确、Holm、游程、趋势、样本量/功效函数 |
| `tests/test_drawlog.py` | 抽牌记录解析与校验、JSONL 追加/序号/重复、CSV 导入、只读分析、合成公平/植入偏差检测、`draw-log` CLI |

## 端到端 / 实网冒烟（手动跑，已在本轮验证）

```bash
export PYTHONPATH=src JCC_CACHE_DIR="$(cygpath -w /tmp/jcc_cache)"
python -X utf8 -m jcc_cli status
python -X utf8 -m jcc_cli comps --limit 3
python -X utf8 -m jcc_cli comp 150 --full
python -X utf8 -m jcc_cli hero 娑娜 --limit 3
python -X utf8 -m jcc_cli explorer --hero 娑娜
python -X utf8 -m jcc_cli official season
python -X utf8 -m jcc_cli official lineups --limit 3
python -X utf8 -m jcc_cli official news --limit 3
python -X utf8 -m jcc_cli official news-detail 5258702461095106342
python -X utf8 -m jcc_cli changes 19.19.3 19.19.4
python -X utf8 -m jcc_cli maomi comps --limit 3
python -X utf8 -m jcc_cli --json info

# F17 抽牌研究（合成数据流程验证；只读分析）
python -X utf8 research/draw-pattern/run_analysis.py
PYTHONPATH=src python -X utf8 -m jcc_cli draw-log analyze \
  --file research/draw-pattern/data/synthetic-fair.jsonl --permutations 1000
```

判据：均退出 0；dataj 给出 35 套阵容/版本 19.2d；官方版本 19.19.4 S20、49 套阵容、619 条公告；
maomi 31 套静态阵容；explorer 返回 `overview` 与 comps。MCP 用脚本发
`initialize`→`tools/list`→`tools/call jcc_info`→`tools/call jcc_comps`，返回 17 个工具且结果 `ok:true`。
版本变动用 `jcc changes 19.19.3 19.19.4` 核对官方 19.2d 公告：明确条目带公告 id/日期，
无法识别的条目显示「待确认」或「方向待确认」。

## 已知限制

- datatft 未接入（探测期间触发 IP 风控）。
- maomi 只读 `/jcc/` 静态页，不调其 API/数据包。
- dataj 统计页无 JSON API，走 SSR `initialRows` 解析，页面结构变更时会报错并提示。
- 官方版本号（19.19.4 S20）与 dataj 游戏版本（19.2d）是两套口径，不做合并。
- F17 只有合成数据流程验证；真实抽牌样本尚未采集，报告中的合成数字不是游戏结论。
