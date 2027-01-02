# jcc-cli — 金铲铲之战（国服）数据 CLI + MCP

一个核心库 + 命令行 `jcc` + stdio MCP 服务器 `jcc-mcp`。三个公开数据源（无需登录）：

| 数据源 | 提供什么 | 拿法 |
|---|---|---|
| **dataj.cc** | 阵容梯队/详情、英雄/装备/羁绊/海克斯统计（含分阶段）、检索器、趋势、阵容码、站位 | `GET /api/web/*`（部分参数 `setId=19&gameVersion=19.2d`）；统计页走 SSR `initialRows` |
| **腾讯官方公开源** | 当前赛季/版本配置、官方阵容库（49 套，16 套带 shareCode）、公告列表与正文、英雄/装备/羁绊/海克斯资料 | `jcc.qq.com`、`game.gtimg.cn`、`apps.game.qq.com` 公开 GET；公告正文 md5 签名 |
| **maomitft.com** | 静态页：31 套阵容排行、93 弈子/173 装备/49 羁绊/分阶段强化符文、更新公告 | 仅 `/jcc/**/*.html`（遵守 robots；不碰其 API/数据包） |

> 不提供逐局原始对局明细；datatft 未接入（探测期间触发过 IP 风控）。数据站都是「公开样本」口径，不等于全服结果。

> 仓库同时包含 `desktop/`：**金铲铲助手** NSH 原生桌面应用（v0.3.0，自绘窗口标题栏；总览、阵容排行、数据检索、推荐阵容、公告、我的收藏、资料库、登录与我的数据、AI Skills/MCP 与关于），详见 [desktop/README.md](desktop/README.md)。

> 另有独立包 `src/tft_cli`：**云顶之弈（国服）数据 CLI `tft` + MCP `tft-mcp`**（与 jcc 互不 import），详见本文下方「tft-cli」段。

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

> 抽牌规律（F17）：`jcc draw-log` 只做记录与统计检验，不承诺上线、不提供预测；真实游戏数据尚未采集，不能据此判断游戏有/无偏差。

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

安装 `pip install -e .` 后可直接用命令 `jcc-mcp`。共 16 个工具：

`jcc_info`, `jcc_status`, `jcc_comps`, `jcc_comp`, `jcc_stats`, `jcc_explorer`, `jcc_official_season`, `jcc_official_lineups`, `jcc_official_lineup`, `jcc_official_news`, `jcc_official_news_detail`, `jcc_official_data`, `jcc_maomi_comps`, `jcc_maomi_updates`, `jcc_maomi_update`, `jcc_changes`。

## 合规与限流

- dataj：公开 JSON API，robots 允许；避开 `/comp/*/single-image`。请保持缓存、低频访问。
- maomi：只读 robots 允许的 `/jcc/` 静态页；其 `/api/ /data/ /live/` 明确禁止，代码层不提供入口。
- 官方：公开静态资料/公告；保留「腾讯金铲铲之战官方公开资料」来源说明，不声称官方合作。
- datatft：本工具不接入（风控期间会返回 `code:42000`）。
- 输出是数据站样本口径的参考，不保证收益，也不替代游戏内信息。

## 开发

```bash
# 211 条离线测试

python -X utf8 scripts/gen_cli_reference.py       # 重新生成 CLI-REFERENCE.md
```

依赖：Python 3.11+、`click>=8.1`（运行）；测试用 `pytest`。

---

# tft-cli — 云顶之弈（国服）数据 CLI + MCP

同一个仓库里另有一个**独立包** `src/tft_cli`（不复用 `jcc_cli` 的任何文件），提供命令 `tft` 与 stdio MCP 服务器 `tft-mcp`。两个数据源，均无需登录：

| 数据源 | 提供什么 | 拿法 |
|---|---|---|
| **掌盟统计代理** | 统计版本、对局概览、阵容排行/阵容详情/站位、阵容分组、英雄/装备/羁绊排行与趋势 | `POST https://mlol.qt.qq.com/go/exploit/proxy`（`req_alias` + `version_id` + `req_params`） |
| **腾讯官方静态素材** | 赛季版本配置、弈子/装备/强化符文/羁绊静态表（ID → 中文名、价格、羁绊） | `game.gtimg.cn` 公开 `*.js` / `versionconfig.json`，免鉴权 |

> 口径：掌盟统计是「公开样本」口径，不等于全服。静态表只用于把 `DA_Ahri` 这类 ID 翻成中文名，拿不到名字就回退原 ID，不编造。

## 快速开始

```bash
cd /e/workspace/golden-cc
./tft.cmd status
./tft.cmd comps --limit 5
./tft.cmd comp --champions 100601,100609 --traits "10518,6" --carry 100601 --minors "10523,2" --tier 2
./tft.cmd groups --tier 2 --limit 3
./tft.cmd hero 阿狸
./tft.cmd equip 石像鬼
./tft.cmd trait --limit 5
./tft.cmd static champions --search 阿狸
./tft.cmd overview
```

或：`PYTHONPATH=src python -X utf8 -m tft_cli <命令>`；`pip install -e .` 后直接用 `tft` / `tft-mcp`（`~/.local/bin` 下另有 `tft` / `tft-mcp` shim）。

## 命令一览

| 命令 | 对应接口 | 用途 |
|---|---|---|
| `tft status` | — | 探测统计源与静态源可用性、最新统计版本 |
| `tft info` | — | 版本、段位档枚举、缓存目录、数据源（不联网） |
| `tft versions` | `tft_recent_versions` | 统计版本与统计区间（`start_time/end_time` 为 `YYYYMMDDHH`） |
| `tft overview [--version --date --tier]` | `tft_match_overview` | 对局概览：场次、前四/登顶率、均排均级、名次与等级分布 |
| `tft comps [--limit --min-sample --tier --date --version]` | `tft_lineup_rank` | 阵容排行，每行附可直接喂给 `tft comp` 的 `params` 行 |
| `tft comp --champions --traits --carry --minors [--tier --position]` | `tft_lineup_all_detail`（+`tft_lineup_position`） | 阵容详情：升级节奏、强化符文、核心弈子与装备推荐 |
| `tft groups [--tier --limit --full]` | `tft_lineup_group_list` | 全量阵容分组（响应约 1.4MB，默认只显示前 10 组并标注已截断） |
| `tft hero [名称] [--limit]` | `tft_hero_rank`（+`tft_hero_ranking`） | 英雄排行；命中唯一英雄时附近 10 日趋势 |
| `tft equip [名称] [--limit]` | `tft_equip_rank`（+`tft_equip_ranking`） | 装备排行；命中唯一装备时附趋势 |
| `tft trait [名称] [--limit]` | `tft_trait_rank` | 羁绊排行 |
| `tft augment [--limit --date --version --refresh]` | 自算：`tft_match_overview` + `augment` 筛选 | 强化符文排行：按 `hex.js` 的每个强化符文 key 逐个查对局概览，均排升序；首次约 9 分钟，带断点续跑与 24 小时缓存 |
| `tft static champions/equips/hexes/traits [--search --limit]` | `chess.js` / `equip.js` / `hex.js` / `job.js`+`race.js` | 官方静态表 |
| `tft mcp` | — | 启动 stdio MCP 服务器（同 `tft-mcp`） |

全局选项（写在子命令前）：`--json`、`--no-cache`、`--refresh`、`--cache-ttl N`。

## 限制与口径

- **B 组统计接口的 `tier` 只接受空值**（等于全部段位）：`overview/comps/hero/equip/trait` 的 `--tier` 只允许空（或 `all` / `255`），其它值直接报错而不是静默返回全部。按段位过滤请用 A 组的 `tier_part`：`groups` 与 `comp` 的 `--tier`（`255` 全部 / `0` 大师+ / `1` 钻石+ / `2` 黄金铂金翡翠 / `3` 黄金以下）。
- **`tft_augment_rank` 官方接口恒 101**（`not in white list`）：不伪造数据，改为自算（见下节「强化符文排行（自算）」）。`service.augment_stats` 保留为官方接口的受限探测，CLI 与 MCP 走 `service.augment_rank`。
- **`tft comp` 四项参数必须同时给出**（`--champions` / `--traits` / `--carry` / `--minors`，即 `champion_content_id` / `main_traits_id` / `mc_champion_id` / `minor_traits_id`）。缺任一项会报错，不做猜测；最省事的用法是从 `tft comps` / `tft groups` 输出的 `params` 行直接拷贝。
- **日期与版本**：`--date` 为 `YYYY-MM-DD`，默认当天；`--version` 缺省取最新统计版本。显式指定的日期若不在该版本区间内直接报错；**什么都不指定且当天不在任何版本区间时**，回退到最新版本的 `endDate`，并在文本输出首行打印 `提示: …`、JSON/MCP 里带 `note` 字段。
- **缓存与节流**：默认缓存 `%LOCALAPPDATA%\tft-cli\cache`（`TFT_CACHE_DIR` 覆盖，`TFT_NO_CACHE=1` 关闭），写盘走临时文件 + `os.replace`；`--no-cache` 不读不写，`--refresh` 忽略旧值重新请求，`--cache-ttl N` 对各条目的固定 TTL 取较小值（`0` 等于每次都重新请求）。同进程两次请求间隔 ≥1s（`TFT_MIN_INTERVAL` 可调），失败按 429/5xx 与网络错误重试 2 次。
- 未接入 `tft_trait_strength_trend` 与 `tft_excessive_lineup_matchup`（响应语义未确认）。

## 强化符文排行（自算）

`tft_augment_rank` 官方接口匿名恒 `101`，所以改用已有观测口径自算：

1. 读 `hex.js` 拿到当前赛季全部 `DA_*` 强化符文（s19 共 361 个，带中文名、品质 `type`、图标 `imgUrl`）；
2. 先查一次**无筛选**的同窗口 `tft_match_overview`，`total_games` 作为全量分母；
3. 再按每个强化符文 key 逐个查同窗口 `tft_match_overview`，`req_params.filterOptions` 传 `[{"type":"augment","key":"DA_XXXX"}]`；
4. 行动字段对齐官方 `augment_rank`：`augment_id`、`aug_s`（= 该符文的 `total_games`）、`top4_rate`（= `top4_cnt/aug_s`）、`top1_rate`（= `top1_cnt/aug_s`）、`avg_rank`、`aug_rate`（= `aug_s/全量 total_games`），另加 `name` / `rarity` / `icon`；均排升序，`aug_s=0` 的行过滤掉。

```bash
./tft.cmd augment --limit 10              # 首次会联网扫描，约 9 分钟
./tft.cmd --json augment --limit 0        # 全部行（JSON 走 stdout，进度走 stderr）
./tft.cmd augment --refresh --date 2027-01-01   # 强制重建
```

文本输出样例：

```
版本 19.2.6202275 日期 2027-01-01 强化符文排行（自算） | 全量样本 417839 | 扫描 361 个 | 有效 … 个 | 显示 10 个
#  强化符文    品质  均排   前四率  登顶率  登场率  样本
-  ----------  ----  -----  ------  ------  ------  -----
1  高级贷款    2     4.289  54.3%   14.2%   1.28%   5348
```

（示意：`全量样本 417839` 与 `高级贷款` 那一行的 `aug_s=5348`、`avg_rank=4.289`、`aug_rate=5348/417839≈1.28%` 取自真实接口的单点冒烟；`有效 … 个` 是完整扫描跑完才有的计数。）

- **耗时与进度**：单个 key 响应约 370B、间隔 ≥1s（沿用 `http.py` 的统一节流与重试），361 个约 9 分钟。构建过程每 20 个在 stderr 打一行 `进度 40/361` 并落盘一次；异常中断也会先把已取到的部分写盘。
- **断点续跑**：部分结果落在缓存目录的 `augment\<版本>-<日期>.json`（`TFT_CACHE_DIR` 下），键是强化符文 key。中断后重跑自动跳过已取的 key，进度从已完成处继续；整个文件 24 小时内有效（每次落盘都会刷新时间戳），过期或 `--refresh` 则重建。
- **MCP 的慢处理**：`tft_augment_stats` 默认**只读本地缓存**（`build=false`），命中就秒回，默认最多 50 行（`limit` 可调，`0` 为全部）；缓存缺失或没构建完时直接返回错误并提示先跑 `tft augment`，不在工具调用里闷头跑 9 分钟。要重建必须显式传 `refresh=true`（会真的联网扫描全部 361 个，慎用）。

## MCP（tft）

stdio、换行分隔 JSON-RPC 2.0（无第三方依赖）。共 15 个工具：

`tft_info`, `tft_status`, `tft_versions`, `tft_overview`, `tft_comps`, `tft_comp`, `tft_groups`, `tft_hero_stats`, `tft_equip_stats`, `tft_trait_stats`, `tft_augment_stats`, `tft_champions`, `tft_equips`, `tft_hexes`, `tft_traits`。

```json
{
  "mcpServers": {
    "tft": {
      "command": "python",
      "args": ["-X", "utf8", "-m", "tft_cli.mcp"],
      "env": { "PYTHONPATH": "E:\\workspace\\golden-cc\\src" }
    }
  }
}
```

`tools/call` 前按 `inputSchema` 校验参数：缺必填项、类型不符、布尔值不是 `true/false`（或 `1/0`、`yes/no`）都直接返回 `isError: true` 并以文本说明；`tft_comp` 的四项参数同样是必需的。工具内部异常一律转成 `isError: true` 文本，不让进程退出。

`tft_augment_stats` 是自算的强化符文排行（`version` / `date` / `limit` 默认 50 / `refresh`）：默认只读 `tft augment` 构建好的本地缓存，缓存没有就返回「请先运行 `tft augment`」的错误文本，不会在工具调用里跑 9 分钟；只有显式 `refresh=true` 才会联网重建。
