# DESIGN.md — jcc-cli 设计

## 目标

把金铲铲之战国服「能公开、免登录拿到」的数据源合成一个可被 Agent 调用的入口：
同一个核心服务层，同时暴露 CLI（`jcc`）和 MCP（`jcc-mcp`）。不做 UI，不做落库聚合，不做原始对局采集。

## 架构

```
jcc_cli/
  cli.py            Click 命令行（渲染表格/JSON；全局 --json/--cache-*）
  mcp.py            stdio MCP 服务器（JSON-RPC 2.0，工具定义/HANDLERS）
  service.py        CLI/MCP 共用业务函数（统一返回 JSON 化 dict）
  cache.py          文件缓存（sha1(key).json + ts，TTL）
  http.py           urllib 封装（UA、gzip、重试 429/5xx/网络错误）
  formatting.py     表格（中文宽度对齐）、数字格式化、HTML→文本
  sources/
    dataj.py        dataj.cc 适配（JSON API + SSR initialRows）
    official.py     腾讯官方公开源适配（basicConfig/version/season/lineup/news）
    maomi.py        maomitft 静态页适配（/jcc/ 表格与公告）
```

数据流：`CLI/MCP → service → sources → http(+cache) → 上游`。
每个 service 函数返回带 `source`（及 `setId/gameVersion` 或 `officialVersion`）的 dict；
CLI 成功包装 `{"ok": true, ...}`，失败 `{"ok": false, "error": "..."}`（退出码 1）；MCP 把同样 JSON 放进 tool result 的 text 字段。

## 数据源与关键决策

### dataj.cc

- Base：`https://www.dataj.cc/api/web`。无鉴权、CORS `*`。
- 端点：`/gamedata/gameVersion`、`/gamedata`、`/comp/rank`、`/comp/{id}`、`/comp/{id}/{heroes|hexes|equips|battle-builds|trend}`、`POST /explorer/query`。
- 版本：`gameVersion` 用于 comp 类接口，`version` 用于 explorer；缺省从 `/gamedata/gameVersion` 取 `startTime` 最大的一版（当前 `19.2d`）。`setId` 默认 19（`JCC_SET` 可覆盖）。
- 响应契约：业务码 `code=200`；explorer 返回 HTTP 201（body 仍 `code=200`），不能只看 HTTP 状态码。
- 统计页（`/hero`、`/equip`、`/hex`、`/trait`）**没有 JSON API**（已探测 `/api/web/hero/rank` 等均 404），解析 Next.js RSC payload 的 `initialRows`（`extract_initial_rows`）。
- 检索器规则：`{type,targetId,targetName,starCount,equipCount,hexRound,equipCarry,nameMatch,enable,exclude}`，`targetId` 必填；`filter={"combinator":"and","rules":[...]}`。按名称解析 ID 时用对应统计页取 `heroId/equipId/traitTierId/hexId`，同名多行取 `sampleCount` 最大者；数字输入直通。
- 同名歧义：dataj 里娑娜有 6 个 `heroId`（7553–7559，不同形态/装备口径）。CLI 用样例最多的一行；精确指定请传数字 ID。

### 腾讯官方公开源

- `basicConfig.js`：正则解析 `var mode/season/id/channel` 与 `lineup_url` 模板；`lineup_url` 用 `${channel}` 占位。
- `versiondataconfig.js`：JSON 数组；按 `mode` 过滤，优先 `is_newest_version=1`，否则版本号数字最大。当前 mode 19 → `19.19.4 S20`（2026-12-23）。
- 赛季数据：`herourl/equipurl/hexurl/traiturl` 拼 `GTIMG_JS_BASE`，响应 `data` 是 dict（id→对象），服务层转成列表。
- 官方阵容库：`lineup_detail_total.json`，`detail` 是 JSON 字符串，内含 `shareCode` 与站位/阶段信息；49 套里 16 套有 shareCode（2026-12-30 实测）。
- 公告：列表 `apps.game.qq.com/cmc/cross`（serviceId=283, source=JK_gw, tagids=116054）；正文 `complexDetail`，需要 `sign=md5("JK_gw"+"JK_gw"+"283"+unix_ts)`。正文转纯文本输出（同时保留 html 字段）。

### maomitft.com（仅静态页）

- 只用 robots 允许的 `/jcc/`：`/jcc/comp/index.html`（`<table>` 解析阵容）、`/jcc/updates/index.html`（公告索引）、`/jcc/updates/<slug>.html`（正文转文本）。
- 需要浏览器 UA（裸 curl 会 403）；robots 明确禁止 `/api/ /data/ /live/ /output/`，代码层只暴露 `/jcc/` 前缀。
- 交互端统计（检索器/趋势/阵容码）不在范围内。

### 不接入

- **datatft**：探测触发 IP 风控（`code:42000`，提示约 1h56m 解封），且需 `App-Platform: jcc` 与可能的客户端签名；不纳入首版。
- **goldenspatula.fun / jinchanchan.fun**：主域 DNS 无记录/Cloudflare 403、robots 禁 `/api/`，不可靠。
- **掌盟战绩/单局接口**：需要账号登录态，非公开；本项目不碰用户凭据。

## 缓存

- key 用 `"GET "+url` 或 `"POST "+url+" "+json(payload,sort_keys)` 的 sha1 作文件名，值为 `{key,ts,value}`。
- 默认 TTL 3600 秒；`--cache-ttl` 改 TTL；`--no-cache`/`JCC_NO_CACHE` 禁读写；`--refresh` 只写不读。
- 缓存只存 service 原始响应（JSON/列表/字典/HTML 字符串），测试/本地可用 `JCC_CACHE_DIR` 指向临时目录。
- 官方公告正文签名带时间戳，但缓存 key 只用公告 id（`official:news_detail:<id>`），避免每次翻页重新请求。

## 出口契约

- CLI 文本输出对齐按东亚全角宽度计算（`display_width`）。
- CLI JSON：顶层 `ok` + service 字段（`source/setId/gameVersion/count/...`）。
- MCP：15 个工具名 `jcc_*`；`inputSchema` 均 JSON Schema；工具内部异常不抛 JSON-RPC error，而是 `isError:true` + 文本 `错误: ...`；未知工具返回 JSON-RPC `-32602`，未知方法 `-32601`。
- MCP `initialize` 回显客户端 `protocolVersion`（缺省 `2024-11-05`），声明 `capabilities.tools`，`serverInfo={jcc,0.1.0}`。

## 已知限制

- 无逐局原始明细；所有数据是聚合统计/攻略文本，口径为第三方样本或官方静态资料。
- dataj SSR 解析对页面结构变更敏感（靠 `self.__next_f.push` 与 `initialRows` 标记），变更时抛明确错误。
- 官方版本号与 dataj 版本号不同源，不做映射合并。
- 无后台定时同步；缓存按需刷新。
- 仅实测 Windows + Python 3.12；代码为跨平台 stdlib + Click。
