# PLAN — 云顶模式补齐：数据检索 / 官方推荐阵容 / 公告

## 范围

在 NSH desktop（main，`desktop/`）的云顶模式下，放开并实现此前隐藏的三类入口：

| 入口 | 数据源 | 状态 |
|---|---|---|
| 数据检索 explorer | 掌盟 `exploit/proxy` → `tft_lineup_rank` + `filterOptions` | 本轮做 |
| 官方推荐阵容 officialLineups + detail | `game.gtimg.cn/images/lol/act/tftzlkauto/json/lineupJson/s19/6/lineup_detail_total.json` | 本轮做 |
| 公告 news + news-detail | 腾讯 CMC `serviceId=245&source=zm&tagids=118531` + 正文 `complexDetail`（签名 `md5("zmzm245"+ts)`） | 本轮做 |

另外单独派一个子代理做「自算海克斯排行」进 `tft_cli`（`tft augment` CLI + MCP `tft_augment_stats`）。

不做：登录 / 我的数据（用户说不急）；版本变动 CHANGES（无结构化改版数据，继续隐藏）；桌面端资料库-海克斯（依赖自算，之后再说）。

## 数据事实（已实测）

### 数据检索
- 端点同现有掌盟代理 `POST https://mlol.qt.qq.com/go/exploit/proxy`，`version_id:"v1"`，别名 `tft_lineup_rank`。
- B 组公共 `req_params` 与 tft.ts 已有的一致：`queueId:"[\"1100\"]"`、`version`、`stime`、`etime`、`tier:""`、`level`、`threeStarCount`、`artifactCount`、`emblemCount`、`radiantCount`、`filterOptions`。
- `filterOptions` 是 JSON 字符串数组（**AND** 关系）：
  `[{"type":"hero","key":"DA_Leona19"},{"type":"equip","key":"DA_Component_BFSword"},{"type":"trait","key":"DA_Frontman19"},{"type":"augment","key":"DA_LevelUp"}]`
  - **key 必须用 `DA_*` 命名**（数字 id 会返回空数组）。
  - 可选字段：hero `{levelValue:"1|2|3|2+", equipValue}`、equip `{carryHeroKey}`、trait `{levelValue:"2|3"}`。
- 返回与 `tft_lineup_rank` 一致（阵容排行行）；实测 200/result 0。

### 官方推荐阵容
- `GET https://game.gtimg.cn/images/lol/act/tftzlkauto/json/lineupJson/s19/6/lineup_detail_total.json`（~769 KB，`ACAO:*`），`lineup_list` 32 条。
- 单条：`id / author / quality / update_time / simulator_edition / simulator_season / lineupauthor_data{name,imgUrl,platId} / detail`（`detail` 是转义 JSON 字符串，宽松解析）。
- detail 里：`line_name`、`needLevel`、`hexbuff{recomm:"DA_x,DA_y", replace}`、`hero_location` / `hero_location_l6|l8|l9`（`hero_id:"DA_*"`、`location:"x,y"`、`equipment_id`、`numStar`）、`contact[]`（羁绊 `{id,name,num,level,type}`）、`carry_hero_equip_replace`、`early_info/equipment_info/location_info/enemy_info/d_time`（中文攻略文本）、`search_card_rhythm`、`early_round/metaphase_round`。
- 映射到现有 `OfficialLineup` 模型（`types.ts`）：`name` = line_name；`author` = lineupauthor_data.name；`detail.hero_location` 等；静态名称/图标用 tftSeason helper。

### 公告
- 列表：`GET https://apps.game.qq.com/cmc/cross?serviceId=245&source=zm&tagids=118531&typeids=1&logic=and&start=0&limit=20` → `data.total`、行含 `iDocID / sTitle / sTypeName / sCreated / iTime / sTagInfo`。
  - `typeids=1,2` 返回的全是 `iInfoType=2`（视频/短帖），`complexDetail` 的 `sContent` 为空；`typeids=1` 是图文帖（total 3284，正文 HTML 4909 字符）→ S2 评审定为 `typeids=1`，`sContent` 空时回退 `sDesc`。
- 正文：`GET https://apps.game.qq.com/cmc/complexDetail?sign=<md5("zmzm245"+ts)>&ibiz=245&source=zm&subBiz=0&t=<秒>&id=<iDocID>&detailFlag=1` → `data[0]` 含 `sTitle/sCreated/sIdxTime/sContent(HTML)/sCoverList`。
- 注意 CMC 的 CORS 是 Origin 白名单（只放 lol.qq.com）；现有金铲铲公告（同一 host、serviceId=283）已经在用同一套写法，照它的头/Origin 设置办；若云顶失败对照 283 的实现调整。
- 模型：`OfficialNewsItem` / `OfficialNewsResult` / `OfficialNewsDetail`。

## 步骤（worktree）

worktree：`E:\workspace\golden-cc-wt-sources`，分支 `lane/tft-sources`；不改 main 工作区；完成后合回 main。

### S1 — 数据层 + 页面放开（1 个子代理）
- `desktop/src/data/tft.ts` 增：`tftExplorer`（filterOptions → 阵容行）、`tftOfficialLineups`、`tftOfficialLineupDetail`、`tftNewsList`、`tftNewsDetail`。
- `desktop/src/data/platform.ts`：`PLATFORM_FEATURES.tft` 的 `explorer/officialLineups/news` 改 `true`；分派函数接上新实现（`platformExplorer`、`platformOfficialLineups`、`platformOfficialLineup`、`platformNews`、`platformNewsDetail` + 直返版）。
- 页面：`Explorer.tsx`、`OfficialLineups.tsx`、`OfficialLineupDetail.tsx`、`NewsList.tsx`、`NewsDetail.tsx` 在云顶模式走通；检索条件 UI 按 TFT 条件（英雄/装备/羁绊/强化符文，key 从 tftSeason 静态表取）适配，TFT 不支持的规则字段不展示；官方阵容详情沿用现有 UI，缺的字段不放空块。
- 侧栏入口随 features 自动恢复（不用单独改 Sidebar）。
- 金铲铲模式行为不得变化。

### S2 — 统一验证 + 审查 + 合并
- `nsh check` 0 错、`nsh build` 过；新增云顶数据层离线测试 + 受影响现有测试（无头，不跑全量、不跑 screenshots）。
- 审查子代理只读审 diff（对照本计划 + 零注释 + jcc 回归）；修红后合并 main → push → 删 worktree。

## 验收
- 云顶模式：数据检索可按 英雄/装备/羁绊/强化符文 筛阵容出结果；官方推荐阵容 32 套可看列表与详情；公告列表与正文可看。
- 金铲铲模式与现状一致。
- 代码零注释。
