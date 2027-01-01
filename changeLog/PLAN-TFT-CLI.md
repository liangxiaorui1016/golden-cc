# PLAN — 云顶之弈（TFT）数据 CLI + MCP（全新独立，不动 jcc_cli）

## 目标

从零新建 `src/tft_cli/`（与 `src/jcc_cli/` 完全独立，不 import、不修改 jcc_cli），
提供命令 `tft`（CLI）与 `tft-mcp`（stdio MCP），数据全部来自腾讯公开源、免登录。

## 数据源（已实测 2027-01-01）

### 1. 统计：掌上英雄联盟代理

`POST https://mlol.qt.qq.com/go/exploit/proxy`，`Content-Type: application/json`，零 Cookie、无鉴权。
外层 body：`{"req_alias":"<别名>","is_return_source":0,"version_id":"<见下>","req_params":{...}}`
响应：`{"result":0, "data": ...}`；非 0 视为失败（100 = 参数错/版本不对，101 = 访问受限）。

B 组（外层 `version_id:"v1"`，版本写进 `req_params.version`，日期 `YYYY-MM-DD` 且须落在该版本 start_time~end_time 内）：
公共 req_params：
`{"queueId":"[\"1100\"]","version":"19.2.6202275","stime":"2027-01-01","etime":"2027-01-01","tier":"","level":"","threeStarCount":"","artifactCount":"","emblemCount":"","radiantCount":"","filterOptions":""}`

| 别名 | 追加 req_params | 关键字段 |
|---|---|---|
| `tft_recent_versions` | req_params `{"env":"0"}`，外层 v1 | 版本列表：version_id + start_time/end_time（YYYYMMDDHH） |
| `tft_match_overview` | — | total_games / top4_cnt / top1_cnt / avg_rank / avg_level / rank_dist / level_dist |
| `tft_lineup_rank` | `minSampleSize:"10"`, `limit:"100"` | tier / avg_rank / comp_rate / comp_s / top4_cnt / top1_cnt / total / score / lineup_tag / lineup / main_c_chess_equip / assist_chess_equip / second_assist_chess_equip |
| `tft_hero_rank` | `limit:"100"` | unit_id / unit_rate / unit_s / avg_rank / tier / top4_cnt / top1_cnt / total |
| `tft_equip_rank` | `limit:"100"`（可加 `ShowHero:"1"`） | item_id / build_rate / build_s / avg_rank / tier |
| `tft_trait_rank` | `limit:"100"` | trait_id / trait_rate / trait_s / avg_rank / tier |
| `tft_augment_rank` | `limit:"100"` | 恒 result:101 访问受限 → 明确报错，不伪造 |

A 组（外层 `version_id:"v1"`，按分段+时间类型，`time_type`: `d` 日 / `v` 周）：

| 别名 | req_params | 说明 |
|---|---|---|
| `tft_hero_ranking` | `{"tier_part":"255","base_price":"255","iqueue_id":"1100","time_type":"d"}` | details[hero_id] + list[cycle,use_rate,top_4_rate,top_1_rate,avg_rank] |
| `tft_equip_ranking` | `{"tier_part":"255","itemtype":"-1","iqueue_id":"1100","time_type":"d"}` | equip_id + list + hero_list/top_2_hero/top_3_hero |
| `tft_trait_strength_trend` | `{"tier_part":"255","battletype":"1100"}` | main_buff_data 50 条 |
| `tft_lineup_group_list` | 外层 `version_id:"dgroup_v5"` + `{"queue_id":"1100","tier_part":"255","time_type":"d_grouping_v5"}` | 全量阵容排行（~1.4MB）：main_traits_data / transfer_traits_data，每条含 lineup、core_chess、装备、use_num/use_rate/top_4_rate/top_1_rate/avg_rank、rune_id_group、lineup_rank |
| `tft_lineup_all_detail` | `{"champion_content_id":"...","main_traits_id":"10518,6;10536,3","mc_champion_id":"100601","minor_traits_id":"10523,2;10529,1;10553,1","queue_id":"1100","tier_part":"2","time_type":"d_grouping_v3"}` | augment_data / equip_data / key_champion_data / level_data / lineup_data / more_lineup_data / level_change_lineup_data |
| `tft_lineup_position` | 同 detail 参数 | content_pos_data / final_pos_data / excessive_content_data |
| `tft_key_equip_recommend_chess` | `{"main_traits_id":"10518,6","mc_champion_id":"100601","queue_id":"1100","tier_part":"2","time_type":"d_grouping_v3"}` | equip_data |
| `tft_excessive_lineup_matchup` | `{"queue_id":"1100","level":"8","self_content_id":"...","enemy_content_id":"255"}` | round_rate_list[].pos_data |

枚举：`tier_part` 255 全部 / 0 大师+ / 1 钻石+ / 2 黄金铂金翡翠 / 3 黄金以下；队列 1100 为当前排位。

### 2. 静态素材：腾讯官方云顶数据（`game.gtimg.cn`，ACAO:*，免鉴权）

- `https://game.gtimg.cn/images/lol/tfth5lib/v1/versionconfig.json`（28 赛季，当前 s19 / 16.24）
- `https://game.gtimg.cn/images/lol/act/img/tft/js/chess.js`（弈子）
- `https://game.gtimg.cn/images/lol/act/img/tft/js/equip.js`（装备）
- `https://game.gtimg.cn/images/lol/act/img/tft/js/hex.js`（强化符文/海克斯）
- `https://game.gtimg.cn/images/lol/act/img/tft/js/job.js`、`race.js`（职业/种族羁绊）

## 模块布局（全部新建）

```
src/tft_cli/
  __init__.py  __main__.py  config.py  http.py  cache.py  errors.py
  stat.py       掌盟 exploit/proxy 客户端（别名常量 + 参数构造 + 响应校验 + 归一化）
  static.py     腾讯官方云顶静态数据（versionconfig / chess / equip / hex / job / race）
  service.py    业务函数：versions / overview / comps / comp_detail / hero_stats / equip_stats / trait_stats / group_list
  cli.py        click CLI：tft
  mcp.py        stdio MCP：tft-mcp
tests/          针对 tft_cli 的 pytest（解析/参数构造/归一化，夹具落盘）
tft.cmd         与 jcc.cmd 同款启动脚本
```

- 不写任何代码注释。
- 缓存：`%LOCALAPPDATA%\tft-cli\cache`，可用 `TFT_CACHE_DIR` 覆盖；默认 TTL 3600s；`--no-cache/--refresh/--cache-ttl`。
- 网络 UA 用 Chrome UA；请求间隔 ≥1s（同进程内节流），lineup_group_list 结果本地缓存。
- 错误统一为 `TftError`，不得把原始上游地址暴露给 MCP 输出以外的地方。

## CLI 命令（`tft`）

| 命令 | 说明 |
|---|---|
| `tft status` | 探测统计源与静态源可用性 |
| `tft info` | 版本与内置信息 |
| `tft versions` | 版本列表（tft_recent_versions） |
| `tft overview [--version V --date D --tier T]` | 对局概览 |
| `tft comps [--tier T --date D --limit N]` | 阵容排行（tft_lineup_rank） |
| `tft comp <id 或参数> [--tier]` | 阵容详情（all_detail / position，需 --champions/--traits/--carry 参数） |
| `tft groups [--tier T]` | 全量阵容分组（lineup_group_list） |
| `tft hero [name|id]` / `tft equip [name|id]` / `tft trait [name|id]` | 排行榜 + 单条查询 |
| `tft static champions|equips|hexes|traits [--search X]` | 官方静态数据 |
| `tft mcp` | 启动 stdio MCP |

全局选项：`--json`、`--no-cache`、`--refresh`、`--cache-ttl N`。

## MCP 工具（`tft-mcp`，stdio，16 个左右）

`tft_info`, `tft_status`, `tft_versions`, `tft_overview`, `tft_comps`, `tft_comp`, `tft_groups`,
`tft_hero_stats`, `tft_equip_stats`, `tft_trait_stats`, `tft_champions`, `tft_equips`,
`tft_hexes`, `tft_traits`
（JSON-RPC 换行分隔，initialize/tools/list/tools/call；错误走 isError:true + 文本）

## 交付清单

1. `src/tft_cli/*` + `tft.cmd` + tests（pytest 全过，无网络也可跑）
2. `pyproject.toml` 增 `tft` / `tft-mcp` 入口（不改 jcc 的）
3. `~/.local/bin/tft`、`tft-mcp` shim（照 jcc 的写法）
4. `.venv` 安装后 `tft status` 实跑通过
5. `README.md` 增云顶 CLI 段
6. magpie library 注册 MCP server `tft`（照 jcc 的方式）
7. 新 skill：`E:\Skills_Server\personal\tft-get-data\SKILL.md`（按 skill-spec）
8. git commit + push
