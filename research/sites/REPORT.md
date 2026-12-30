# 金铲铲之战（国服）第三方聚合站 + 官方公开源 实测侦察报告

- 侦察时间：2026-12-30 16:37–16:53 CST（UTC+8；响应 Date 头对应 08:37–08:51 UTC）
- 侦察范围：`www.dataj.cc`、`jcc.datatft.com`、`maomitft.com/jcc`、`goldenspatula.fun`（及其同运营 `jinchanchan.fun`）；附带官方公开源
- 方法：`curl -sL --compressed`（真实浏览器 UA）、页面 JS bundle 静态分析、`gh api` 读取提示中的开源实现、`ai-search` MCP 抓取（仅 goldenspatula/jinchanchan 直连失败时使用）
- 约束执行：未登录/未注册；未绕过任何验证码或 Cloudflare；未对 maomitft 的 robots 禁止路径（`/api/`、`/data/`、`/live/`、`/output/`）发起请求；datatft 触发 IP 风控后已停止探测；REA 未调用。
- 证据目录：`E:\workspace\golden-cc\research\sites\raw\<site>\`（原始响应、headers、JS 片段、DNS 结果）
- 状态标签：**已验证**（本轮有实测输出）、**未验证**（未实测或缺证据）、**已证伪**（实测与说法相反）

---

## 1. 总结判定表

| 站点 | 能拿到什么（已验证范围） | 怎么拿 | 稳定性 / 难度 | 合规风险 | 结论 |
|---|---|---|---|---|---|
| **dataj.cc** | 35 套阵容排行/详情（胜率、前四、登顶、出场、均排、样本、阵容码、站位、名次分布、战斗构筑、推荐海克斯/装备/羁绊）；110 英雄、105 羁绊、145 装备、341 海克斯（含分阶段 roundStats）；检索器（hero/trait/equip/hex 过滤）；阵容每日趋势；gamedata 全量目录。**无公告、无官方阵容、无逐局明细** | 同源 JSON API：`GET https://www.dataj.cc/api/web/...`；部分接口须 `gameVersion=19.2d`；POST 检索器。无需 cookie/登录，CORS `*` | **高 / 低**（JSON 结构清晰；SSR RSC 可作兜底） | **低**（robots 允许，除 `/comp/*/single-image`；未见服务条款） | **首选主数据源** |
| **jcc.datatft.com（DataTFT）** | JCC 阵容梯度榜 31 套（tier/id/标题/核心英雄/装备代码）；阵容详情（出场率、前四、登顶/吃鸡率、均排、运营攻略、装备、强化符文、**JCC 阵容码**、加密棋盘 teamUrl）；站点有英雄/装备/羁绊/海克斯/检索器页（端点已定位，因触发风控未全部实测）；**无逐局明细** | `POST https://api.datatft.com/...`，JSON；必须带 `App-Platform: jcc`（否则返回 TFT 数据）；前端还会带 `t/did/nonce/signature` 头 | **中 / 中**（API 可取，但连续请求触发 IP 风控，实测提示 1h56m 解封） | **中**（robots 基本全允许；站点未见明确条款；有风控/签名，不宜高频抓取） | **次选：攻略/阵容码补充，必须限速缓存** |
| **maomitft.com/jcc** | 静态资料库：阵容梯度榜与详情（均排/前四/登顶/登场占比/样本）、93 弈子、173 装备、49 羁绊、强化符文（含 2-1/3-2/4-2 分阶段胜率）、版本更新公告；日期与数据 generation 明确。交互榜还含检索器/趋势/统计/阵容码，但走 `api.maomitft.com` | 静态页 `GET https://maomitft.com/jcc/**\/*.html`（SSR HTML，可直接解析）；交互数据端点仅从 `jcc_app.js` 确认存在，**未实测** | **高 / 低（静态页）；交互 API 因政策不测** | **中–高**：robots 明确 `Disallow: /api/ /data/ /live/ /output/`，并屏蔽多类 AI/归档爬虫；静态 `/jcc/` 允许 | **仅用允许的静态页作补充；不要接其交互 API** |
| **goldenspatula.fun / jinchanchan.fun** | 间接看到的页面：阵容 37 套、英雄图鉴、羁绊/装备/海克斯百科、阵容模拟器；about 自称阵容来自腾讯官方接口、AI 生成攻略；页面未见胜率/前四/站位/阵容码。WebMCP 是页内 AI 工具（未验证细节） | 直连：`goldenspatula.fun` **DNS 无 A/AAAA 记录**、TLS 失败；`jinchanchan.fun` 可解析但 Cloudflare 403。仅经第三方抓取服务拿到缓存/摘要。**未发现公开 REST API** | **低 / 高（当前不可直连）** | **高**：`jinchanchan.fun` robots `Disallow: /api/ /_next/`；Cloudflare；无公开条款 | **不选型；不可作为 CLI 数据源** |
| **腾讯官方公开源** | `basicConfig.js`（当前 mode 19 / S20 / channel 11）、`versiondataconfig.js`（最新 19.19.4-S20）、赛季 `chess/equip/hex/trait.js`、`tag.json`、**官方阵容库 49 套**（其中 16 套带 shareCode；含站位、装备、海克斯、运营思路、levelMap）、**官方公告**列表与正文（619 条列表，正文需 md5 签名） | 公开 GET；公告正文按开源实现公式生成 `sign=md5("JK_gw"+"JK_gw"+"283"+unix_ts)`。无需登录 | **高 / 低–中**（数据文件为 JS/JSON；公告需签名） | **低**（官网公开静态资料；仍应限速并保留来源声明） | **官方资料/阵容/公告的基准源** |

**总判断**：
1. **可程序化、无需登录且结构最友好的，是 dataj.cc 的同源 JSON API**（此前只看 SSR 是低估了它）；其次是 datatft 的 `/team/*` POST API（但遭风控）。
2. **maomitft 的静态 `/jcc/` 页是合法可抓的优质补充**（尤其分阶段海克斯数据与公告），但其交互 API 被 robots 明确禁止。
3. **goldenspatula.fun 当前不可作为稳定数据源**：`goldenspatula.fun` 主域无 A/AAAA 记录，`jinchanchan.fun` 有 Cloudflare 403 且 robots 禁 `/api/`；只能依赖第三方缓存。
4. **无一家可公开拿到逐局原始对局明细**（已验证的 dataj/datatft/maomitft 均只有聚合统计或攻略文本；dataj 的 battle-builds 是聚合构筑组合，不是逐局记录；goldenspatula 未验证）。
5. **官方公开源全部仍可用**，且是唯一能给出官方阵容库 + 版本公告 + 赛季基础数据的合法来源。

---

## 2. 端点目录（完整 URL / 方法 / 参数 / 鉴权）

### 2.1 dataj.cc

**Base**：`https://www.dataj.cc/api/web`（从页面 JS 的 axios `baseUrl:"/api/web"` 找到，浏览器同源调用，实测可直接请求）
**鉴权**：无（无 cookie、无 token）；普通浏览器 UA + `Accept: application/json` 即可；响应含 `Access-Control-Allow-Origin: *`、`X-Powered-By: Express`。
**通用参数**：`setId=19`（当前赛季）；`gameVersion=19.2d`（**comp 类接口必填**，缺省返回 HTTP 400 `"gameVersion should not be empty；gameVersion must be a string"`）；`version=19.2d`（**explorer 接口必填**）。`setId` 常与 `gameVersion` 同时传。

| 方法 | 路径 | 参数 / Body | 实测 | 说明 |
|---|---|---|---|---|
| GET | `/gamedata/gameVersion` | `setId=19` | **已验证** 200 / 535 B | 返回 `[{setId,gameVersion,startTime,battleCount}]`，当前含 19.2d（battleCount 137070）等 |
| GET | `/gamedata` | `setId=19` | **已验证** 200 / 993,218 B | `hero/trait/equip/hex/heroUnlock/adventure/searchAlias` 全量目录 |
| GET | `/comp/rank` | `setId=19&gameVersion=19.2d` | **已验证** 200 / 79,195 B | 35 套阵容；字段 `compId,name,heroes,traits,equips,conditions,top4Rate,topRate,pickRate,avgPlacement,sampleCount,tier,dataMode` |
| GET | `/comp/recommended` | `setId=19` | **已验证** 200 / 60,891 B | 推荐阵容列表（无需 gameVersion） |
| GET | `/comp/{compId}` | `setId=19&gameVersion=19.2d` | **已验证** 200 / 3,063 B（compId=150） | 详情：`gameCode`、`heroes[].position`、`traits`、`equips`、`placementDistribution`、`tier` 等 |
| GET | `/comp/{compId}/heroes` | 同上 | **已验证** 200 / 47,366 B | 该阵容 61 条英雄统计：`starBreakdown`、`equipCountBreakdown`、`playRate`、`top4Rate`、`avgPlacement` |
| GET | `/comp/{compId}/hexes` | 同上 | **已验证** 200 / 39,885 B | 78 条海克斯统计；含 `rounds`、`roundStats`（分阶段）、`placementDelta`、`tier` |
| GET | `/comp/{compId}/equips` | 同上 | **已验证** 200 / 15,990 B | 69 条装备统计 |
| GET | `/comp/{compId}/battle-builds` | 同上 | **已验证** 200 / 9,316 B | 按 `peopleNum` 分组，`builds[]` 含 `sampleCount,winRate,heroes[{heroId,heroStarNum,position}],rank` |
| GET | `/comp/{compId}/trend` | 仅 compId | **已验证** 200 / 841 B | `{compId,trend:[{date,playRate,avgPlacement,top4Rate,topRate,sampleCount}]}` 每日趋势 |
| GET | `/comp/{compId}/equip-heroes` | `setId&gameVersion` | **bundle 发现，未测** | 从 JS 端点清单确认 |
| GET | `/comp/{compId}/hero-equips` | `setId&gameVersion` | **bundle 发现，未测** | 同上 |
| GET | `/comp/{compId}/recommended-hexes` | `setId&gameVersion` | **bundle 发现，未测** | 同上 |
| GET | `/comp/{compId}/single-image` | 同上 | **bundle 发现，未测** | **robots 明确 Disallow `/comp/*/single-image`，不要抓** |
| GET | `/live/status` | 无 | **已验证** 200 / 386 B | 主播直播状态（非核心数据） |
| POST | `/explorer/query` | JSON `{setId:19, version:"19.2d", filter}` | **已验证** HTTP 201 / 215,412 B（body `code:200`） | 检索器；无 filter 可用 `null`，或 `{"combinator":"and"|"or","rules":[...]}`。规则类型 `hero/trait/equip/hex`，字段样例 `{type,targetId,targetName,starCount,equipCount,hexRound,equipCarry,nameMatch,enable,exclude}`；支持分组嵌套，但每层须 `combinator`。过滤样例（hero 娑娜 7553）返回 5 套阵容/42 英雄/overview battleCount 16 |
| POST | `/feedback` | — | **bundle 发现，未测** | 反馈提交，与数据无关 |

**SSR 兜底**：`/comp`、`/comp/{id}`、`/hero`、`/equip`、`/hex`、`/explorer`、`/three-star-hero` 等 HTML 内嵌 `self.__next_f.push([1,"..."])`，解码后可取 `initialRows/initialComp/initialHeroes/initialRecommendedHexes/initialBattleBuilds` 等。实测 `/comp` 解压后 486,300 B，`/comp/150` 297,028 B。首选 JSON API，不必解析 RSC。

**样例字段（API）**
```json
// GET /comp/150?setId=19&gameVersion=19.2d -> data
{"compId":"150","name":"琴女17","gameCode":"【阵容码】#琴女17#MjIwMDY3MzAyODc5ODA4NTYxNzk2Mjc1NDM3NDI5",
 "heroes":[{"heroName":"娑娜","isCarry":true,"isCore":true,"price":5,"position":"4,7"}, ...],
 "top4Rate":60.7,"topRate":42.27,"pickRate":0.26,"avgPlacement":3.7,"sampleCount":4471,
 "placementDistribution":[{"ranking":1,"count":1890}, ...]}
// SSR 页面 /hero 内嵌 initialRows[0]（RSC 解码）
{"heroId":3558,"name":"奎桑提","sampleCount":55045,"playRate":3.21,"avgPlacement":4.39,
 "top4Rate":52.73,"topRate":12.84,"threeStarRate":0.43,"recommendedEquips":[{"equipId":2032,"name":"薄暮法袍","sampleCount":2460}, ...]}
// SSR 页面 /hex 内嵌 initialRows[0]（RSC 解码）
{"hexId":20855,"name":"四喜临门","sampleCount":9720,"avgPlacement":4.89,"top4Rate":41.9,"topRate":10.45,
 "rounds":["3-2","4-2"],"roundStats":[{"roundLabel":"3-2","sampleCount":142,"avgPlacement":5.27}, ...]}
// POST /explorer/query -> data（数组为条目数）
{"overview":{"battleCount":137070,"avgPlacement":4.5,"top4Rate":50.05,"topRate":12.52},
 "comps":35,"heroes":110,"traits":105,"equips":145,"hexes":341,"heroEquips":[...],"hero2Equips":[...],"hero3Equips":[...]}
```
**数据形态**：JS 渲染/SSR 混合，但 API 纯 JSON；无原始对局明细（名次分布、构筑、趋势均为聚合）。

---

### 2.2 jcc.datatft.com（DataTFT 金铲铲）

**Base**：`https://api.datatft.com`（从 `http-C9o6c5hn.js` 读出 `b.defaults.baseURL="https://api.datatft.com"`；前端 axios interceptor 还会加签名头）
**鉴权**：无登录、无 cookie 必需；**必须 `App-Platform: jcc`** 才能拿到金铲铲数据集（实测不带该头时 `/team/rank` 返回 TFT 阵容 `DA_Renegade19`，带该头返回 JCC `DA_Jazz19`）。
**浏览器实际发送的头**（JS 原文）：`t=Date.now()`、`did`、`nonce`（16 位随机）、`signature=md5(t+nonce+did+"koTefnFEdaYDuLFmXyzt")`、`Browser-Language`、`Accept-Language`、`App-Platform`，以及 `Origin/Referer: https://jcc.datatft.com/`、`Content-Type: application/json`。
**签名是否强制**：本轮 `/team/rank`、`/team/strategy`、`/team/comps` 未带签名也返回 200，说明这 3 个端点不强制验签（**已验证**）；其他端点**未验证**。

| 方法 | 路径 | Body | 实测 | 说明 |
|---|---|---|---|---|
| POST | `/team/rank` | `{"season":"19"}` | **已验证** 200 / 20,746 B | JCC 31 套；`data.updateTime=2026-12-25T05:12:57, version=19.2d`；item：`{equipId,heros:[{id,key,tftEquips}],tier,heroId,id,titleApi,title}` |
| POST | `/team/rank2` | `{}` | **未验证**（bundle 发现） | 社区阵容（community）分支 |
| POST | `/team/comps` | `{"season":"19"}` | **已验证** 200 / 4,601 B | 31 套 `{equipId,ext,tier,heroId,id,titleApi,title}` |
| POST | `/team/strategy` | `{"id":16402}` | **已验证** 200 / 3,314 B | 详情字段见下；含 `jccCode`、`teamUrl`、`earlyTeamUrl`、`conditions` |
| POST | `/team/list` | `{"version":"jcc_19.2d","season":"19","tier":"grandmaster","time":"","includeRosterGroups":true}`（从代码推断） | **未验证（触发风控）** | 详细阵容列表；JCC 版本值应为 `jcc_19.2d`，默认段位 `grandmaster` |
| POST | `/team/home` | `{version,season,tier,time,gamePlatform}` | **未验证**（bundle 发现） | 首页聚合 |
| POST | `/team/findGuides` | `{}` | **未验证**（bundle 发现） | 攻略列表 |
| POST | `/data/explore/list` | `{"version":"jcc_19.2d","tier":"grandmaster","filterTargetType":"hero"|"equip"|...}`（从代码推断） | **未验证（触发 IP 风控）** | 英雄/装备/海克斯等统计页数据；版本用 `jcc_*` 前缀 |
| POST | `/data/explore` | 探索/统计参数 | **未验证**（bundle 发现） | `http` helper 中定义 |
| POST | `/data/explore/counterAgg` | 计数/克制聚合参数 | **未验证**（bundle 发现） | 检索器 counter 聚合 |
| POST/SSE | `/ai/chat` | `question,token,did,strategyId,lang` | **未验证**（bundle 发现，需登录 token） | AI 问答，不在数据源选型内 |

**JCC 站点页面**（`sitemap.xml` 43 条）：`/`、`/comps`、`/comps/tier`、`/comps/rank`、`/augment/tier`、`/item/tier`、`/explorer`、`/hero`、`/equip`、`/trait`、`/team-builder`、`/tip`，以及 `/comps/tier/{id-slug}` 等。`/comps/tier` 页面实际调用 `/team/comps` + `/team/strategy`（CompTierView 源码已读）。`/match/*` 只出现在前端路由枚举中，**sitemap 无 JCC 对局页**，JCC 逐局明细**未验证/未发现**。

**样例字段**
```json
// POST /team/rank {"season":"19"}
{"code":1,"data":{"version":"19.2d","updateTime":"2026-12-25T05:12:57",
  "list":[{"id":16402,"equipId":"DA_Jazz19","tier":"S","heroId":"919010",
    "title":"爵士乐凯尔","titleApi":["DA_Jazz19","DA_Kayle19"],
    "heros":[{"id":"919010","key":"DA_Kayle19","tftEquips":["DA_GiantSlayer", ...]}]}]}}
// POST /team/strategy {"id":16402} -> data（节选）
{"id":16402,"playRate":1.22,"won":11.0,"top4":50.4,"place":4.4603,
 "title":"爵士乐凯尔","heroId":"919010","difficulty":2,"tags":["速升8级"],
 "jccCode":"【阵容码】#爵士乐凯尔#MjIwMDIzMzU0MTU0ODE0MTIxNzk2MzMwMjE5OTU1",
 "teamUrl":"https://jcc.datatft.com/team-builder/DVf3Bw...","earlyTeamUrl":"...",
 "equips":[{"heroId":"919010","equips":[["521","539","565"], ...]}],
 "core":"主C凯尔...","open":"开局条件...","earlyDesc":"...","midDesc":"...","finalDesc":"...",
 "conditions":{"filterOptionResults":[...]},"tips":[],"updateTime":"2026-12-24T18:42:54"}
```
**注意**：`teamUrl/earlyTeamUrl` 是加密棋盘/海克斯编码，不是明文站位；开源 `Nekodake/TFT_Decision_Engine` 的 `tft_assistant/jcc_data.py` 有解码实现（本轮已读取源码，未运行验证）。`jccCode` 为可直接展示的阵容码字符串。

---

### 2.3 maomitft.com/jcc

**公开可抓（robots 允许）**：静态资料页，均为 `GET`、无需登录/cookie，HTML 内直接有数据（SSR/预渲染），无需执行 JS。

| 路径 | 实测 | 页面数据 |
|---|---|---|
| `/jcc/`、`/jcc/index.html` | 200 / 15,003 B（传输 4,939 B） | 资料库入口；交互榜 |
| `/jcc/comp/index.html` | 200 / 17,927 B（5,419 gzip） | T0/T1 阵容表：均排、前四率、登顶率、登场占比、核心弈子、阵容链接 |
| `/jcc/comp/{slug}.html`（如 `sona-smeech-leona-210d7bc3`） | 200 / 16,655 B（5,235 gzip） | 阵容详情：T 度、均排/前四/登顶/登场、样本、成员星级、首选装备（携带率/均排）、推荐出装、羁绊、推荐强化、同类阵容 |
| `/jcc/champion/index.html`、`/jcc/champion/{slug}.html` | 200 / 25,068 B、11,373 B | 93 弈子胜率榜与详情（均排/前四/登顶/登场/样本 + 技能 + 推荐出装 + 相关阵容） |
| `/jcc/item/index.html`、`/jcc/item/item-{id}.html` | 200 / 22,885 B、9,102 B | 173 装备合成与详情（胜率 + 合成公式 + 携带阵容） |
| `/jcc/trait/index.html`、`/jcc/trait/{slug}.html` | 200 / 12,112 B、9,942 B | 49 羁绊与各层级胜率 |
| `/jcc/augment/index.html`、`/jcc/augment/{slug}.html` | 200 / 53,942 B、9,780 B | 强化符文评级 + **分阶段 2-1/3-2/4-2 胜率**（均排/前四/登顶/选取率/样本） |
| `/jcc/updates/index.html`、`/jcc/updates/19-2d.html` | 200 / 18,483 B、17,181 B | 官方版本公告汇总/详情（19.2d 共 20 项改动，时间戳 2026-12-23T19:00:00+08:00） |
| `/jcc/guide/index.html` | 200 / 8,813 B（传输 3,124 B） | 攻略（未逐项提取） |
| `/about.html`、`/terms.html` | 200 / 3,029 B、3,504 B | 站点声明与条款 |

**交互榜（`https://maomitft.com/`，加载 `jcc_app.js`）中发现的端点，按 robots 政策未调用**：
- `GET https://api.maomitft.com/live/jcc/current.json`
- `GET https://api.maomitft.com/live/jcc/generations/{generation}/jcc_stats_snapshot.json`
- `GET https://api.maomitft.com/live/jcc/generations/{generation}/unit_equip.json?generation={hex32}`
- `GET https://api.maomitft.com/live/jcc/jcc_patch_notes.json`（或 `current.json` 的 `patch_notes` 指向路径）
- `GET https://api.maomitft.com/api/jcc/team-codes?season=s19`（**阵容码**；前端 `credentials:"omit"`，公开无登录）
- 主域回退：`/data/jcc_team_codes.json`、`/data/s19/comp_insights_v4.json`
- 另见主域 `/api/analytics`、`/api/analytics/meta`、`/api/guides/public`
- `api.maomitft.com/robots.txt` 返回 404，但主站 robots 注释明确“**禁止抓取原始数据包与内部接口**”，路径覆盖 `/live/ /output/ /data/ /api/`；因此**不作为可抓数据源**。

**交互榜路由（`JCC_PAGES`，从 `jcc_app.js` 读出）**：`comps`、`overview`、`explorer`、`assistant`、`stats-units`、`stats-traits`、`stats-items`、`stats-trends`、`augment-rank`、`artifact-fit`、`updates`。即：检索器、趋势、英雄/羁绊/装备统计只在交互端，静态页不提供；**阵容码也只在交互端**。

**样例字段（静态页文本）**
```text
comp detail: "T0 梯队 平均排名 3.68 前四率 60.2% 登顶率 40.9% 成型人口 9 难度 较难"
             "基于近 7 天高分环境 4222 场样本参考"
             "娑娜 5费 1.7★ 鬼索的狂暴之刃（70% / 均排3.57） 推荐：鬼索的狂暴之刃、适应性头盔、蓝霸符"
augment 34time1: "四分之三拍 白银 平均排名 4.36、前四率 54.0%、评级 A ... 样本 1211"
             "2-1 回合 A 4.37 53.9% 11.3% 0.81% 1175；全阶段汇总 A 4.36 54.0% 11.6% 0.84% 1211"
champion ahri: "4费 平均排名 4.48 前四率 50.8% 登顶率 13.2% 登场率 15.00% 27859"
item 1001: "暴风之剑 基础装备 均排 4.75 前四 46.2% 登顶 9.8% 样本 5680"
updates 19.2d: "共 20 项改动 2026-12-23T19:00:00+08:00；护卫(6)护甲和魔抗 105→100..."
```

---

### 2.4 goldenspatula.fun / jinchanchan.fun

**直连结果（2026-12-30）**
- `https://goldenspatula.fun/robots.txt` 与首页：HTTP `000`，TLS 握手失败（本机 DNS 解析到 `198.18.0.142`，疑似本机代理 fake-ip）。
- Google DoH（`dns.google`）：`A` 与 `AAAA` 均为 `Status 0` 但**无 Answer**（仅 SOA，NODATA）；`www.goldenspatula.fun` 为 NXDOMAIN。→ **已证伪“goldenspatula.fun 当前可直连抓取”**。
- `https://jinchanchan.fun/`：DNS A `104.21.61.208` / `172.67.214.141`，直连 `curl` 返回 **403**（Cloudflare）。
- 同运营关系：goldenspatula 页面页脚（搜索结果摘要）写 `© 2026 Golden Spatula Assistant (jinchanchan.fun)`；jinchanchan.fun 为中文主站。
- 第三方 `ai-search`（Keenable）在 16:40 左右仍能返回 `goldenspatula.fun/en`、`/en/about` 的内容；16:50 后改由 Parallel 抓取同一 URL 返回 `connect_error`。说明前者可能命中缓存/不同出口，不能当作稳定直连能力。

**robots（jinchanchan.fun，经 MCP 抓取，原文已存 `raw/jinchanchan/robots.txt`）**：
```
User-Agent: *
Allow: /
Disallow: /admin/
Disallow: /api/
Disallow: /login
Disallow: /register
Disallow: /forgot-password
Disallow: /auth-error
Disallow: /_next/
Disallow: /private/
... (GPTBot / PerplexityBot / ClaudeBot / Google-Extended 均同样 Disallow /api/、/_next/ 等)
Sitemap: https://jinchanchan.fun/sitemap.xml
```
→ **API 与 `_next` JS 明确禁止抓取**；goldenspatula.fun 自身 robots 无法取得。

**发现的页面/内容（仅间接摘要）**：
- `/zh`、`/en`：金铲铲助手 / Golden Spatula TFT Guide，展示阵容名示例（木灵小法维迦、观星九五烬、重装提莫等）。
- `/lineup`（重定向到 `/lineup/v/19_19.19.1_S20`）：共 **37 个阵容**；页面含装备数据，**未含胜率/前四/登顶/出场/站位/阵容码**（MCP 摘要，**未验证**页面源码细节）。
- `/lineup/builder`：阵容模拟器；`/equip`、`/lineup/recommender` 等。
- about：功能=每日 AI 辅助上分攻略、阵容推荐系统、英雄图鉴、羁绊/装备/海克斯百科、阵容模拟器；**“阵容数据来源于腾讯官方接口”**；无公开 API 说明。
- 搜索结果摘要中的页脚：`✨ AI Ready Supports querying game data using WebMCP`。WebMCP 是浏览器内的 AI 工具接口，**不是 REST API**；本轮未发现任何可调用的 REST 端点。

**结论**：当前不可直连、无公开 API、robots 禁 `/api/`、Cloudflare 拦截；`已证伪`可直接程序化采集，`未验证`其数据接口与逐局明细。

---

### 2.5 腾讯官方公开源（全部当前可用）

| 资源 | URL / 参数 | 实测 | 内容/说明 |
|---|---|---|---|
| 赛季与入口配置 | `GET https://jcc.qq.com/data-js/basicConfig.js` | **已验证** 200 / 91,827 B（传输 10,809） | `mode='19'`、`season='S20'`、`id='Mode19_S20'`、`channel='11'`；内含 `lineup_url` 映射 |
| 版本配置 | `GET https://game.gtimg.cn/images/lol/act/jkzlk/js/config/versiondataconfig.js` | **已验证** 200 / 162,135 B（传输 13,811） | 217 条；mode 19 最新 **19.19.4 S20**（2026-12-23），含 `herourl/equipurl/hexurl/traiturl` 等路径 |
| 赛季数据（示例） | `https://game.gtimg.cn/images/lol/act/jkzlk/js/19/19.19.4-S20/{chess,equip,hex,trait}.js` | **已验证** 均 200 | chess 593,877 B / equip 98,111 B / hex 161,569 B / trait 146,846 B；JSON 键 `version,season,setId,time,data` |
| 官方阵容库 | `GET https://game.gtimg.cn/images/lol/act/jkzlkauto/json/lineupJson/m20/11/19/lineup_detail_total.json`（由 basicConfig 的 `lineup_url.Mode19_S20` 给出） | **已验证** 200 / 428,575 B（传输 48,943） | `{lineup_list:[49], time:"2026-12-29 15:27:37"}`；`detail` 为 JSON 字符串；16 套含 `shareCode`（如 `3oIYfN`）。detail 字段：`line_name, early_info, d_time, location_info, enemy_info, hex_info, hexbuff, equipment_info, equipment_order, levelMap, hero_location, y21_early_heros, y21_metaphase_heros, carry_hero_equip_replace, task_list, hero_replace, shareCode` |
| 阵容标签 | `GET https://game.gtimg.cn/images/lol/act/jkzlkauto/json/tagJson/tag.json` | **已验证** 200 / 505 B | 标签字典 |
| 公告列表 | `GET https://apps.game.qq.com/cmc/cross?serviceId=283&source=JK_gw&tagids=116054&typeids=1,2&logic=and&start=0&limit=5` | **已验证** 200 / 13,629 B | `{status:0,data:{total:619,items:[...]}}`；第一条：《金铲铲之战》19.2d版本 12月24日更新公告（iDocID=5258702461095106342） |
| 公告正文 | `GET https://apps.game.qq.com/cmc/complexDetail?sign=<md5>&ibiz=283&source=JK_gw&subBiz=0&t=<ts>&id=<id>&detailFlag=1` | **已验证** 200 / 18,883 B | `sign = md5("JK_gw"+"JK_gw"+"283"+unix_ts)`；响应 `data[0].sContent` 为公告 HTML。请求带 `Referer/Origin: https://jcc.qq.com` 更稳 |

**开源线索复核**：`mikey0253z-spec/jcc-helper` 的 `scripts/sync-official.mjs`（gh api 读取，30,936 B）给出的 URL 与签名算法均被本轮实测复现；`Nekodake/TFT_Decision_Engine` 的 `tft_assistant/jcc_data.py`（53,185 B）给出的 dataj RSC 解析、datatft `api.datatft.com` POST、`App-Platform: jcc` 均与实测一致。

---

## 3. 数据维度覆盖对照

| 维度 | dataj | datatft(JCC) | maomitft 静态 | goldenspatula/jinchanchan |
|---|---|---|---|---|
| 阵容列表/详情（胜率/前四/登顶/出场/均排） | **已验证** | **已验证**（`/team/rank`+`/team/strategy`，字段 playRate/won/top4/place） | **已验证** | 仅阵容文本/装备，未见胜率统计（间接，未验证） |
| 装备/站位/阵容码 | **已验证**（equips、position、gameCode） | **已验证**（equips、jccCode）；站位在 `teamUrl` 加密串（解码实现已读源码，未运行验证） | 静态页有装备；**阵容码无**（交互 API only） | 有装备；未见站位/阵容码（间接） |
| 英雄统计 | **已验证** | 页面存在，端点已定位，**未实测** | **已验证** | 有英雄图鉴（无统计证据） |
| 装备/羁绊统计 | **已验证** | 页面存在，端点已定位，**未实测** | **已验证** | 有百科（无统计证据） |
| 海克斯/强化符文（含分阶段） | **已验证**（rounds/roundStats，样例 2-1、3-2、4-2） | 页面存在，端点已定位，**未实测** | **已验证**（2-1/3-2/4-2 分阶段表） | 有百科（无统计证据） |
| 检索器（任意组合筛选） | **已验证**（explorer/query） | 页面存在，端点已定位，**未实测** | 仅交互 API（未实测） | 未发现 |
| 趋势 | **已验证**（comp trend 日序列） | 页面/端点定位，**未实测** | 仅交互 API（stats-trends，未实测） | 未发现 |
| 更新公告 | **未发现**（sitemap/API 均无） | **未发现**（sitemap 无公告页） | **已验证**（静态 updates 页） | 未发现 |
| 官方阵容库 | **未发现** | 未发现（其“阵容”为社区攻略） | 未发现 | 未发现 |
| 原始对局明细 | **未发现**（仅聚合；battle-builds 为聚合构筑） | **未发现**（JCC sitemap 无 match 页） | **未发现**（仅聚合/公告） | **未验证** |
| 官方静态元数据（英雄/装备/羁绊/海克斯/赛季） | 有 `gamedata`（自建目录） | 有站点数据库（未实测） | 有静态资料 | 有图鉴（未验证） |

---

## 4. 实测原始证据摘要（状态码 / 大小 / 时间）

> 时间均为 2026-12-30；"大小"为 raw 文件字节数；括号内为 `curl size_download`（gzip 传输）或 `time_total`。完整 headers 在 `raw/<site>/*.hdr`。

### dataj.cc
| 请求 | 结果 |
|---|---|
| `robots.txt` | 200 / 97 B / text/plain / 0.42 s |
| `GET /` | 200 / 235,282 B（29,440 gzip）/ text/html / 0.23 s |
| `GET /comp` | 200 / 486,300 B（28,516 gzip）/ text/html / 1.04 s |
| `GET /comp/150` | 200 / 297,028 B（32,103 gzip）/ text/html / 0.11 s |
| `GET /hero` | 200 / 563,431 B（37,396 gzip）/ 0.14 s；`/equip` 528,519 B；`/hex` 815,983 B；`/explorer` 93,161 B |
| `GET /api/web/comp/rank?setId=19&gameVersion=19.2d` | 200 / 79,195 B / application/json / 0.095 s |
| `GET /api/web/comp/rank?setId=19`（缺 gameVersion） | 400 / 115 B / `"gameVersion should not be empty；gameVersion must be a string"` |
| `GET /api/web/comp/150?...&gameVersion=19.2d` | 200 / 3,063 B / 0.06 s |
| `/comp/150/heroes`、`/hexes`、`/equips`、`/battle-builds`、`/trend` | 200 / 47,366、39,885、15,990、9,316、841 B |
| `GET /api/web/gamedata?setId=19` | 200 / 993,218 B / 1.03 s |
| `GET /api/web/gamedata/gameVersion?setId=19` | 200 / 535 B |
| `GET /api/web/comp/recommended?setId=19` | 200 / 60,891 B |
| `GET /api/web/live/status` | 200 / 386 B |
| `POST /api/web/explorer/query`（无 filter） | **HTTP 201** / 215,412 B / body `{code:200,...}` |
| `POST /api/web/explorer/query`（filter hero=娑娜） | **HTTP 201** / 40,193 B / comps 5、heroes 42、overview battleCount 16 |
| 缺 version 的 explorer | 400 / 107–115 B / `"version should not be empty"`；`filter.rules` 缺 `combinator` 时 400 `"filter.combinator must be one of ..."` |

### datatft.com
| 请求 | 结果 |
|---|---|
| `robots.txt` | 200 / 124 B / 1.33 s；`sitemap.xml` 200 / 5,226 B / 43 条 |
| `GET /` | 200 / 23,487 B（7,751 gzip）/ text/html(GZIP) / 0.23 s；Vue SPA |
| `POST https://api.datatft.com/team/rank {"season":"19"}`（带 App-Platform: jcc） | 200 / 20,746 B / JSON / 0.24 s；31 套，version 19.2d |
| 同上但不带 App-Platform | 200 / 26,039 B；返回 TFT 数据（`DA_Renegade19`）→ JCC 头必需 |
| `POST /team/strategy {"id":16402}` | 200 / 3,314 B / 0.43 s；含 jccCode |
| `POST /team/comps {"season":"19"}` | 200 / 4,601 B；31 条 |
| `POST /team/comps {"season":"19.2d"}` | HTTP 200 但业务 `code:42000`，`"系统繁忙，请重试~（当前 IP 103.116.121.4 已被封禁）"` |
| `POST /team/list {...}` | HTTP 200 业务 `code:42000`，`"当前 IP 103.116.121.4 触发系统风控，请联系站长协助处理"` |
| `POST /data/explore/list {"version":"19.2d","tier":"","filterTargetType":"equip"}` | 业务 `code:42000` 风控；hero 版本返回 `"该版本数据暂无，请切换其他版本"` |
| 带手算签名再 POST `/team/comps` | 200 / 4,601 B / `code:1`（风控期间仍成功一次） |
| 稍后 `POST /data/explore/list {"version":"jcc_19.2d","tier":"grandmaster","filterTargetType":"hero"}` | HTTP 200 / 122 B / 业务 `code:42000` `"当前 IP 103.116.121.68 触发系统风控，1 小时 56 分钟后自动解封"` |
| `POST /augment/tier` | 404 / 104 B（该路径不是 API） |

### maomitft.com
| 请求 | 结果 |
|---|---|
| `GET /robots.txt` | 200 / 544 B / 0.59 s |
| `GET /jcc` → `/jcc/` | 301→200 / 15,003 B（4,939 gzip）/ text/html / 0.40 s |
| `GET /jcc/comp/index.html` | 200 / 17,927 B（5,419 gzip）/ 0.19 s；`meta maomi-data-generation=jcc_20261230T060527Z_rolling` |
| `GET /jcc/comp/sona-smeech-leona-210d7bc3.html` | 200 / 16,655 B（5,235 gzip）/ 0.12 s |
| `GET /jcc/augment/index.html` / `34time1.html` | 200 / 53,942 B、9,780 B |
| `GET /jcc/champion/index.html` / `ahri.html` | 200 / 25,068 B、11,373 B |
| `GET /jcc/item/index.html` / `item-1001.html` | 200 / 22,885 B、9,102 B |
| `GET /jcc/trait/index.html` / `8-bit.html` | 200 / 12,112 B、9,942 B |
| `GET /jcc/updates/19-2d.html` | 200 / 17,181 B（5,911 gzip）/ 0.16 s |
| `GET /about.html` / `/terms.html` | 200 / 3,029 B、3,504 B |
| `GET /`（交互端） | 200 / 596,033 B（130,566 gzip） |
| `GET /jcc_app.js` | 200 / 240,795 B / application/javascript / 1.32 s |
| `GET https://maomitft.com/sitemap.xml` | **403** / 1,021 B（未取得；不影响静态页） |
| `GET https://api.maomitft.com/robots.txt` | 404 / 548 B（但主站 robots 注释已禁止相关路径；未调用其数据端点） |

### goldenspatula.fun / jinchanchan.fun
| 请求 | 结果 |
|---|---|
| `GET https://goldenspatula.fun/robots.txt`、`/` | **000** / TLS handshake 失败 / 2–3 s；本机 DNS `198.18.0.142` |
| Google DoH `goldenspatula.fun A`、`AAAA` | `Status 0`，**无 Answer**（SOA only）；`www` `Status 3` NXDOMAIN |
| `GET https://jinchanchan.fun/` | **403** / text/html（Cloudflare） |
| `jinchanchan.fun` A 记录 | 104.21.61.208、172.67.214.141 |
| MCP `ai-search__fetch` `goldenspatula.fun/en/about`（16:40，Keenable） | 成功返回摘要；16:50 Parallel 抓同一 URL 返回 `connect_error` |
| MCP `ai-search__fetch` `jinchanchan.fun/robots.txt` | 成功返回 robots 原文（已存盘） |
| MCP `ai-search__fetch` `jinchanchan.fun/lineup` | 成功，显示 37 个阵容；无胜率/前四/登顶/出场/站位/阵容码字段 |

### 官方源
| 请求 | 结果 |
|---|---|
| `jcc.qq.com/data-js/basicConfig.js` | 200 / 91,827 B（10,809 gzip）/ application/x-javascript / 0.15 s |
| `.../js/config/versiondataconfig.js` | 200 / 162,135 B（13,811 gzip）/ 1.27 s |
| `.../jkzlk/js/19/19.19.4-S20/{chess,equip,hex,trait}.js` | 200 / 593,877、98,111、161,569、146,846 B |
| `.../jkzlkauto/json/lineupJson/m20/11/19/lineup_detail_total.json` | 200 / 428,575 B（48,943 gzip）/ 0.22 s；49 套，time 2026-12-29 15:27:37 |
| `.../jkzlkauto/json/tagJson/tag.json` | 200 / 505 B / 0.30 s |
| `apps.game.qq.com/cmc/cross?...limit=5` | 200 / 13,629 B / 0.56 s；total 619 |
| `apps.game.qq.com/cmc/complexDetail?...id=5258702461095106342...` | 200 / 18,883 B / 0.14 s；md5 签名验证通过 |

---

## 5. 合规与条款线索

- **dataj.cc**：`robots.txt` 全站 Allow，仅 `Disallow: /comp/*/single-image`；sitemap 存在。站点页脚/页面未检索到“隐私/条款/免责/版权”文本（grep 0 次）；未发现明确禁止抓取声明。API 无鉴权、CORS `*`。**风险低**；仍建议限速、保留来源，避免抓 single-image。
- **jcc.datatft.com**：robots `Allow: /`，仅禁 `/admin` `/login` `/tip/edit`；sitemap 存在；站点首页未检出隐私/条款/ICP/免责字样。API 有客户端签名头与 IP 风控（有“封禁/解封”提示），说明运营方有意防滥用。**风险中**；不得高频轮询或绕过风控，应缓存并退避。
- **maomitft.com**：robots 允许 `/jcc/`、`/s19/`、`/s18/`；明确禁止 `/live/ /output/ /data/ /api/ /health/`、多个 admin 页，并禁止 GPTBot/ClaudeBot/CCBot/Bytespider/AhrefsBot/SemrushBot 等；注释写明“禁止抓取原始数据包与内部接口”“禁止 AI 训练爬虫与高耗能第三方 SEO / 批量归档爬虫”。about/terms 声明金铲铲内容来自公开榜单、高分社群与版本公告，非官方；terms 提及“严禁利用脚本批量刷号/滥用点单接口”。**静态页风险低–中，接口/数据包风险高**；不要调用其 API。
- **goldenspatula.fun / jinchanchan.fun**：`jinchanchan.fun` robots 允许 `/` 但明确 `Disallow: /api/`、`/_next/`、`/admin/`、`/private/` 等；Cloudflare 403；无公开条款可查（about 仅隐私政策提及）；about 称阵容数据来自腾讯官方接口、AI 生成。**风险高**，且当前不可直连。
- **官方公开源**：均为腾讯公开页面/静态资源/公开 JSON 接口，无需登录；公告详情签名算法来自公开前端代码。**风险低**；建议带 `Referer: https://jcc.qq.com/`、节流、注明“腾讯金铲铲之战官方公开资料”，不要声称官方合作。

---

## 6. 结论：已验证 / 未验证 / 已证伪

**已验证**
- dataj.cc 存在同源 JSON API `/api/web/*`，无需登录；comp/hero/equip/hex/trait/explorer/trend/gamedata 均可取；`gameVersion` 必填、`explorer` 用 `version`；POST explorer 返回 HTTP 201。
- dataj 支持阵容码、站位、名次分布、分阶段海克斯、检索器过滤、日趋势；无更新公告/官方阵容（在 sitemap 与 API 目录中未发现）。
- datatft JCC 的 `/team/rank`、`/team/comps`、`/team/strategy` 可不登录调用；必须带 `App-Platform: jcc`；返回 tier、胜率/前四/均排、jccCode、teamUrl、攻略文本；连续请求触发 IP 风控（明确提示 1h56m 解封）。
- maomitft 静态 `/jcc/` 页完整可用：阵容/弈子/装备/羁绊/强化符文（含分阶段）/更新公告；页面数据 generation 明确；robots 禁止其 API/数据包。
- 官方 `basicConfig`、`versiondataconfig`、赛季 JS、`tag.json`、官方阵容库（49 套，16 套 shareCode）、公告列表+正文（md5 签名）全部 200 可用。
- goldenspatula.fun 当前 DNS A/AAAA NODATA、TLS 不可连；jinchanchan.fun Cloudflare 403；jinchanchan robots 禁 `/api/`。
- 未在可访问数据中发现原始对局明细（dataj/datatft/maomitft 均为聚合/攻略）。

**未验证**
- datatft `/team/list`、`/team/home`、`/team/findGuides`、`/data/explore/list`、`/data/explore`、`/data/explore/counterAgg` 实际返回与字段（已从 bundle 定位，但被风控挡住/未再重试）；其 JCC 英雄/装备/羁绊/海克斯统计页面数据质量。
- datatft 其它端点是否强制签名；`/team/rank2` 社区数据。
- maomitft 交互 API（`api.maomitft.com/live/jcc/*`、`/api/jcc/team-codes`）的响应结构与可用性（按 robots 政策未调用；仅确认前端引用与公开无登录调用方式）。
- goldenspatula/jinchanchan 是否存在未公开的 REST API、WebMCP 具体工具定义、是否有逐局/统计明细。
- datatft teamUrl 的棋盘/海克斯解码（源码实现已读，未运行）。
- dataj 长周期稳定性、未发现限流头，但未做压力测试。

**已证伪**
- “dataj 只能从 Next.js SSR/RSC 抓，没有 JSON API” → 已证伪（`/api/web/*` 实测 200）。
- “dataj 需要登录或 cookie” → 已证伪（无 cookie 直接 200）。
- “datatft 必须登录才能拿数据” → 已证伪（3 个 `/team/*` 端点无登录可访问）。
- “datatft 所有接口都必须带客户端签名” → 对已测 3 个 `/team/*` 端点已证伪（未带签名成功）。
- “maomitft 的 `/api/`、`/data/` 属于可抓公开数据” → **已证伪（合规层面）**：robots 明确 Disallow 且主站注释禁止；技术可用性未测，本报告按合规未调用。
- “goldenspatula.fun 可直接程序化抓取” → 已证伪（DNS NODATA + TLS 失败；仅第三方缓存可读）。
- “四家站点都有公开的逐局原始对局明细” → 在已验证的 dataj/datatft/maomitft 范围内已证伪；goldenspatula 未验证。

---

## 7. 对统一 CLI 的选型建议

1. **核心统计层（默认）**：`dataj.cc /api/web`，用 `setId=19` + `gameVersion`；一次 `GET /comp/rank` 拿 35 套，再按需 `comp/{id}` + `heroes/hexes/equips/battle-builds/trend`；筛选走 `POST /explorer/query`。所有响应落缓存，按版本/日期失效。
2. **攻略/阵容码层（可选）**：`datatft` 的 `/team/comps` + `/team/strategy`，只取 JCC 需要的字段；**串行 + ≥数秒间隔 + 本地缓存**，一旦出现 `code:42000` 立即停止并长时间退避；不要实现绕过风控。
3. **静态补充层**：`maomitft.com/jcc/**/*.html` 仅按公开静态页解析（强化符文分阶段、版本公告、英雄/装备/羁绊明细）；不触碰 `/api/`、`/data/`、`/live/`。
4. **官方基准层**：`basicConfig` → `versiondataconfig` → 赛季 `chess/equip/hex/trait.js` + `lineup_detail_total.json` + 公告；负责目录、官方阵容和版本说明。
5. **goldenspatula/jinchanchan 不接入**（DNS/Cloudflare/robots 均不可靠）。
6. 版本口径：dataj 当前 `19.2d`（battleCount 137,070）、datatft `19.2d`（rank update 2026-12-25）、maomitft `19.2d`、官方 `19.19.4 S20`（2026-12-23）；CLI 应分开存 `gameVersion` 与官方 `version`，不要强合并。

---

## 8. 证据文件索引（都在 `research/sites/raw/`）

- `dataj/`：`home.body`、`robots.txt.body`、`sitemap.xml.body`、`comp_index.body`、`comp_detail_150.body`、`hero.body`、`equip.body`、`hex.body`、`explorer.body`、`three_star.body`、`api_*.json/.hdr`（comp_rank、comp_detail、comp_heroes、comp_hexes、comp_equips、comp_battlebuilds、comp_trend、explorer5、explorer_hero、gamedata、gamedata_versions、comp_recommended、live_status）；`chunks/` 26 个 JS 及 `all_chunks.txt`。
- `datatft/`：`home.body`、`robots.txt.body`、`sitemap.xml.body`、`post_team_rank.json`、`post_team_strategy.json`、`dt_team_comps_19.json`、`dt_team_comps_signed.json`、`dt_explore_*.json`（风控证据）、`views/*.js`、`http-C9o6c5hn.js`、`chunk_*.body`、`js_index.body`。
- `maomitft/`：`root.body`（交互端首页）、`jcc_index.body`、`comp_index.body`、`comp_detail_sona.body`、`augment_index.body`、`augment_detail.body`、`champion_index.body`、`champion_ahri.body`、`item_index.body`、`item_1001.body`、`trait_index.body`、`trait_8bit.body`、`updates_index.body`、`updates_19_2d.body`、`jcc_app_js.body`、`about.body`、`terms.body`、`api_robots.body`。
- `goldenspatula/`：`home.err/.hdr`（000）、`robots.txt.hdr`、`dns_google_A.json`、`dns_google_AAAA.json`、`dns_google_www_A.json`、`curl_verbose.txt`、`mcp_fetch_goldenspatula_en_about.txt`、`mcp_search_notes.txt`。
- `jinchanchan/`：`robots.txt`、`about.md`、`lineup.md`。
- `official/`：`basicConfig.body`、`versiondataconfig.body`、`tag.body`、`lineup_current.body`、`chess_19.19.4.body`、`equip_19.19.4.body`、`hex_19.19.4.body`、`trait_19.19.4.body`、`news_list.body`、`news_detail.body` 及对应 `.hdr`。
- `github/`：`nekodake_jcc_data.py`（53,185 B）、`helper_sync_official.mjs`（30,936 B）、`helper_README.md`、`helper_openapi.yaml`、`helper_sync_report.json`。

> 备注：`curl -w` 打印的 size 与 raw 文件大小可能不同（`--compressed` 下前者为 gzip 传输量，后者为解压落盘量）；报告已尽量同时标注。
