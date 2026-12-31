# jcc-cli — 金铲铲之战（国服）数据 CLI + MCP

一个核心库 + 命令行 `jcc` + stdio MCP 服务器 `jcc-mcp`。三个公开数据源（无需登录）：

| 数据源 | 提供什么 | 拿法 |
|---|---|---|
| **dataj.cc** | 阵容梯队/详情、英雄/装备/羁绊/海克斯统计（含分阶段）、检索器、趋势、阵容码、站位 | `GET /api/web/*`（部分参数 `setId=19&gameVersion=19.2d`）；统计页走 SSR `initialRows` |
| **腾讯官方公开源** | 当前赛季/版本配置、官方阵容库（49 套，16 套带 shareCode）、公告列表与正文、英雄/装备/羁绊/海克斯资料 | `jcc.qq.com`、`game.gtimg.cn`、`apps.game.qq.com` 公开 GET；公告正文 md5 签名 |
| **maomitft.com** | 静态页：31 套阵容排行、93 弈子/173 装备/49 羁绊/分阶段强化符文、更新公告 | 仅 `/jcc/**/*.html`（遵守 robots；不碰其 API/数据包） |

> 不提供逐局原始对局明细；datatft 未接入（探测期间触发过 IP 风控）。数据站都是「公开样本」口径，不等于全服结果。

> 仓库同时包含 `desktop/`：**金铲铲助手** NSH 原生桌面应用（v0.3.0，自绘窗口标题栏；总览、阵容排行、数据检索、推荐阵容、公告、我的收藏、资料库、登录与我的数据、AI Skills/MCP 与关于），详见 [desktop/README.md](desktop/README.md)。

## 快速开始（免安装）

Git Bash：

```bash
cd /e/workspace/golden-cc
export JCC_CACHE_DIR="$(cygpath -w /tmp/jcc_cache)"   # 可选，指定缓存目录
./jcc.cmd status
./jcc.cmd comps --limit 5
./jcc.cmd comp 150 --full
./jcc.cmd hero 娑娜 --limit 5
./jcc.cmd explorer --hero 娑娜
./jcc.cmd official season
./jcc.cmd official lineups --share-code-only --limit 5
./jcc.cmd official news --limit 3
./jcc.cmd changes
./jcc.cmd maomi comps --tier T0
```

或者：`PYTHONPATH=src python -X utf8 -m jcc_cli <命令>`。

可选安装（获得 `jcc` 与 `jcc-mcp` 两个命令）：

```bash
python -m pip install -e .
jcc status
```

## 命令一览

| 命令 | 用途 |
|---|---|
| `jcc status` | 探测三个数据源可用性与最新版本 |
| `jcc comps [--tier S] [--limit N]` | 阵容梯队榜（dataj） |
| `jcc comp <ID> [--full]` | 阵容详情；`--full` 附带海克斯/装备/英雄统计、趋势、人口构筑 |
| `jcc hero/equip/hex/trait [名称] [--sort] [--limit]` | 英雄/装备/海克斯/羁绊统计 |
| `jcc explorer --hero 娑娜 --equip 蓝霸符` | 检索器：按名称或 ID 组合过滤（AND） |
| `jcc official season` | 官方当前赛季/版本/数据地址 |
| `jcc official lineups [--share-code-only] [--search]` | 官方阵容库列表 |
| `jcc official lineup <ID>` | 官方阵容详情（含 shareCode、站位、运营原文） |
| `jcc official news [--start --limit]` / `news-detail <ID>` | 官方公告列表/正文 |
| `jcc changes [FROM] [TO] [--category] [--keyword] [--only]` | 两个官方版本之间的结构化变动（新增/移除/数值调整，不做解读）；缺省为当前版 vs 上一版 |
| `jcc official data champions/items/augments/traits [名称]` | 官方资料原始数据 |
| `jcc maomi comps [--tier T0]` / `updates` / `update <slug>` | maomi 静态页 |
| `jcc draw-log add/import/analyze` | 抽牌研究：手动记录/CSV 导入商店序列；只读统计检验（**不预测下一刷**） |
| `jcc mcp` | 启动 stdio MCP 服务器 |

完整参数、SOP 与错误码见 [CLI-REFERENCE.md](CLI-REFERENCE.md)。设计与架构见 [DESIGN.md](DESIGN.md)，测试见 [TEST.md](TEST.md)。

> 抽牌规律研究（F17）：`jcc draw-log` 只做记录与统计检验，不承诺上线、不提供预测；采集协议、合成数据集与证据状态见 [research/draw-pattern/REPORT.md](research/draw-pattern/REPORT.md)。真实游戏数据尚未采集，不能据此判断游戏有/无偏差。

## 全局选项与 JSON 契约

- `--json`：机器可读输出（全局选项放在子命令前）。成功：`{"ok": true, ...}`；失败：`{"ok": false, "error": "..."}`，退出码 1。
- `--no-cache` / `--refresh` / `--cache-ttl N`：缓存控制；默认缓存目录 `%LOCALAPPDATA%\jcc-cli\cache`，可用 `JCC_CACHE_DIR` 覆盖。
- `--set N`（或 `JCC_SET`）：赛季 setId，默认 19；`--version` 指定 dataj 游戏版本，缺省自动取最新（当前 `19.2d`）。
- 版本口径：dataj `19.2d` 与官方 `19.19.4 S20` 是两套编号，分开返回，不合并。

## MCP

stdio、换行分隔 JSON-RPC 2.0（无第三方依赖）。配置示例（把 `PYTHONPATH` 改成你的仓库 `src` 绝对路径）：

```json
{
  "mcpServers": {
    "jcc": {
      "command": "python",
      "args": ["-X", "utf8", "-m", "jcc_cli.mcp"],
      "env": { "PYTHONPATH": "E:\\workspace\\golden-cc\\src" }
    }
  }
}
```

安装 `pip install -e .` 后可直接用命令 `jcc-mcp`。共 17 个工具：

`jcc_info`, `jcc_status`, `jcc_comps`, `jcc_comp`, `jcc_stats`, `jcc_explorer`, `jcc_official_season`, `jcc_official_lineups`, `jcc_official_lineup`, `jcc_official_news`, `jcc_official_news_detail`, `jcc_official_data`, `jcc_maomi_comps`, `jcc_maomi_updates`, `jcc_maomi_update`, `jcc_odds`, `jcc_changes`。

## 合规与限流

- dataj：公开 JSON API，robots 允许；避开 `/comp/*/single-image`。请保持缓存、低频访问。
- maomi：只读 robots 允许的 `/jcc/` 静态页；其 `/api/ /data/ /live/` 明确禁止，代码层不提供入口。
- 官方：公开静态资料/公告；保留「腾讯金铲铲之战官方公开资料」来源说明，不声称官方合作。
- datatft：本工具不接入（风控期间会返回 `code:42000`）。
- 输出是数据站样本口径的参考，不保证收益，也不替代游戏内信息。

## 开发

```bash
# 77 条离线测试

python -X utf8 scripts/gen_cli_reference.py       # 重新生成 CLI-REFERENCE.md
```

依赖：Python 3.11+、`click>=8.1`（运行）；测试用 `pytest`。实网探测记录见 `research/sites/REPORT.md`、`research/ai-origin/REPORT.md`。
