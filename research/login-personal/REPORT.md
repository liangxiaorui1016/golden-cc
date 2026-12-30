# 金铲铲国服个人数据登录方案调研（含桌面实现规格）

- 调研时间：2026-12-30（Asia/Shanghai）
- 目标：在 `E:\workspace\golden-cc\desktop`（NSH、TSX、无账号系统）左侧加“登录”按钮，登录后展示个人数据。
- 方法：GitHub 源码/类型定义核对、官网 JS 与公开接口实测、站点探测、App Store/应用宝公开页核对。
- 证据等级：**已验证**（本次实测或有可复核源码/官方文档）；**未验证**（有线索，但本次未复现）；**已证伪**（实测否定了常见说法）。
- 样本目录：`research/login-personal/samples/`，文件清单见 `samples/README.md`。

## 0. 结论（先看这一段）

1. **没有官方开放的金铲铲个人战绩 API。** 腾讯官方 App“掌上英雄联盟”（掌盟）确实有金铲铲个人战绩，但数据走非公开接口 `https://mlol.qt.qq.com`，需要掌盟登录态；没有面向个人开发者的 OAuth/开放接口能取到对局历史。
2. **官网 jcc.qq.com 的 QQ/微信登录拿不到个人战绩。** 它只提供 Milo 登录（openid、昵称、头像）和“绑定角色/大区”展示；其“数据检索器”是作者白名单功能，普通登录账号会收到“当前账号没有数据检索权限”。（已验证：官网 JS）
3. **dataj.cc 没有账号、登录、个人中心或战绩。** `/login`、`/me`、`/user` 均 404；只提供公开聚合统计。（已验证）
4. **真实个人数据的唯一可行来源是掌盟会话。** 推荐桌面端实现 **掌盟微信扫码登录**（纯 HTTP，不用内置浏览器），登录后让用户绑定自己的掌盟 ID（或完整昵称+大区）作为“我的角色”，再查该角色的金铲铲数据。
5. **能拿到的个人数据**：区服、昵称、段位、等级、头像、当前赛季总场次/吃鸡/前四/胜率、当前段位与排名文本、勋章、最近约 35 局（名次、模式、赛季、时间、胜点变化、棋子/星级/装备），以及单局详情（每回合血量/金币/人口/胜负/对手/棋盘/伤害/强化符文/羁绊/其他 7 人曲线）。**拿不到**：隐藏分/MMR、完整赛季逐局历史、好友列表、商店/刷新/备战席/选秀数据。
6. **风险必须明示**：这是非官方客户端协议；有账号被限制的风险；登录会顶掉手机掌盟同账号会话；搜索接口有限流。建议用独立 QQ 小号登录，查询本人微信区角色；不做自动对局；token 本地保存、可清除。
7. **合规硬门槛下**：无真实个人战绩可展示，只能做本地收藏/使用统计 + dataj 公开聚合。不要把非官方协议包装成“官方登录”。

## 1. 方案对比表

| 登录方式 | 能拿到的数据 | 数据源与接口 | 桌面端（NSH）实现 | 风险 / 合规 |
|---|---|---|---|---|
| **掌盟微信扫码**（推荐） | 昵称/区服/段位/等级/头像/赛季总场次/前四/吃鸡/勋章/最近约 35 局/单局全量 | `mlol.qt.qq.com` 非公开接口；见第 2～3 节 | 纯 HTTP 可取票、生成二维码（JPEG base64）、轮询、换会话；NSH `fetch`+`Image`+`Storage` 够用 | 非官方协议；可能限号；顶掉手机掌盟同账号；搜索限流；需显式授权与本地保存 |
| 掌盟 QQ 扫码 | 同上 | QQ OAuth → `login_by_qq`；见 2.6 | 需要浏览器/WebView 截获 `auth://tauth.qq.com` 跳转；本轮不推荐做首发 | 同上 |
| 掌盟会话/token 导入 | 同上 | `jcc-mcp` 生成的 session JSON 或 Cookie 串 | 粘贴/文件导入最容易；但用户体验偏技术化 | 同上；凭据会进入剪贴板 |
| jcc.qq.com QQ/微信登录 | openid、昵称、头像、绑定角色/大区；**无战绩** | Milo QQ Connect `101491592` / 微信 `wxfa0c35392d06b82f` | 可内嵌 WebView 或打开系统浏览器；但拿不到对局 | 官方、低风险；无个人战绩 |
| 腾讯游戏来联 `getBindInfo` | `isBind`、游戏角色名/大区/系统/角色 id、平台昵称 | `livelink.qq.com` 官方活动 SDK；MSDK 也有绑定接口 | 普通个人开发者不可用（需平台接入/凭据） | 官方；只有绑定关系，无战绩 |
| dataj 账号 | 无 | `dataj.cc` 无登录入口，公开聚合 API | 不适用 | 无 |
| 第三方 App 账号（兔小铲/金铲铲助手/云顶攻略助手/铲铲查/jcc-helper） | 主要是社区、收藏、本地使用数据；多数不提供国服个人战绩；个别按下载站说法支持“官方助手扫码绑定”，未验证 | 各自私有后端；jcc-helper 是邮箱 OTP + SQLite | 不能直接复用其账号 | 低到中；数据不权威、接口不公开 |
| 本地无登录（兜底） | 本机收藏、最近查看、使用统计 | NSH `Storage` | 最简单、最合规 | 无真实游戏数据 |

## 2. 推荐方案：掌盟微信扫码登录

### 2.1 固定常量

| 常量 | 值 | 来源 |
|---|---|---|
| 掌盟 API base | `https://mlol.qt.qq.com` | `jcc-mcp/login.mjs`、`player.mjs` |
| 掌盟 UA | `lolapp/12.8.1 (Android)` | 同上 |
| 微信 AppID | `wx5a4a8ac0fd48303a` | `login.mjs`；README 标注为掌盟开放平台 AppID |
| QQ AppID | `100543809` | `login.mjs` |
| QQ 授权签名口令 | `com.tencent.qt.qtl_4fbb147f3a7bea78fb36cb38a63e92fb` | `login.mjs`（包名+证书摘要） |
| `mappid` | `10011` | 微信/QQ 换掌盟会话 |
| `clienttype` / Cookie `clientType` | `9` | 全部请求 |
| `config_params` | `{"client_dev_name":"Mac","lang_type":0}` | 登录、刷新接口 |
| 匿名 Cookie | `clientType=9; openid=null; access_token=null;` | `login.mjs` 的 `ANON_COOKIE` |
| 微信二维码 scope | `snsapi_userinfo` | `login.mjs` |

所有掌盟接口：`content-type: application/json`、`user-agent: lolapp/12.8.1 (Android)`、带第 2.7 节 Cookie；超时 8～15 秒；重定向用 `redirect: "error"`，避免把 Cookie 带到别处（`login.mjs`/`player.mjs`）。

### 2.2 微信扫码：第 1 步取 sdk_ticket

**请求**

```http
POST https://mlol.qt.qq.com/go/auth/get_sdk_ticket
content-type: application/json
user-agent: lolapp/12.8.1 (Android)
cookie: clientType=9; openid=null; access_token=null

{"clienttype":9,"config_params":{"client_dev_name":"Mac","lang_type":0}}
```

**真实响应**（`samples/wechat_get_sdk_ticket.json`）

```json
{"data":{"ticket":"<86 字符>"},"errMsg":"","err_msg":"","msg":"success","result":0}
```

处理：`result===0` 且 `data.ticket` 非空才继续；否则视为登录服务不可用。

### 2.3 微信扫码：第 2 步生成二维码

**请求**

```http
GET https://open.weixin.qq.com/connect/sdk/qrconnect
  ?appid=wx5a4a8ac0fd48303a
  &noncestr=<8 字节随机数的 hex>
  &timestamp=<Unix 秒>
  &scope=snsapi_userinfo
  &signature=<sha1 签名>
user-agent: lolapp/12.8.1 (Android)
```

签名原文（顺序必须一致）：

```text
appid=${appid}&noncestr=${noncestr}&sdk_ticket=${ticket}&timestamp=${timestamp}
```

示例（假数据）：

```text
原文: appid=wx5a4a8ac0fd48303a&noncestr=0123456789abcdef&sdk_ticket=DEMO_TICKET&timestamp=1797340000
sha1: 4b59cac20e8819ea65343592dab191adabf3233a
```

**真实响应**（`samples/wechat_qrconnect.json`；`uuid`/`qrcode` 已脱敏）

```json
{"errcode":0,"uuid":"<轮询用>","appname":"掌上英雄联盟","qrcode":{"qrcodebase64":"<JPEG base64>","qrcodelength":48008}}
```

处理：`errcode===0` 且 `uuid`、`qrcode.qrcodebase64` 存在；二维码可直接用 `Image src="data:image/jpeg;base64,..."` 显示（NSH 已验证支持 data URL，见第 5 节）。

### 2.4 微信扫码：第 3 步轮询状态

**请求**

```http
GET https://long.open.weixin.qq.com/connect/l/qrconnect?f=json&uuid=<uuid>&last=<可选>&_=<毫秒时间戳>
user-agent: lolapp/12.8.1 (Android)
```

**状态表**（408 为本次真实抓取；其余来自 `jcc-mcp/login.mjs`）

| 状态 | 形状 | 处理 |
|---|---|---|
| 未扫码 | `{"wx_errcode":408,"wx_code":""}` | 继续轮询（约 1 秒一次） |
| 已扫码待确认 | `{"wx_errcode":404,"wx_code":""}` | 提示“请在手机上确认” |
| 已确认 | `{"wx_errcode":405,"wx_code":"<code>"}` | 进入第 4 步 |
| 二维码过期 | `{"wx_errcode":402}` | 重新执行第 1～3 步并刷新二维码 |
| 用户取消 | `{"wx_errcode":403}` | 报“已取消登录” |
| 服务异常 | `{"wx_errcode":500}` | 报错，稍后重试 |

注意：响应可能是 JSON，也可能是 `wx_errcode=...&wx_code=...` 形式的 query 字符串；兼容两种解析（`login.mjs` 的 `parseWxPoll`）。

### 2.5 微信扫码：第 4 步用 code 换掌盟会话

**请求**

```http
POST https://mlol.qt.qq.com/go/auth/login_by_wechat
content-type: application/json
user-agent: lolapp/12.8.1 (Android)
cookie: clientType=9; openid=null; access_token=null

{"clienttype":9,"mappid":10011,"config_params":{"client_dev_name":"Mac","lang_type":0},
 "login_info":{"appid":"wx5a4a8ac0fd48303a","check_third_type":1,"code":"<wx_code>","wx_info_type":1}}
```

**成功响应形状**（来自 `jcc-mcp/login.mjs`，本次未真实扫码）

```json
{"result":0,"data":{"login_info":{
  "ct":"<长期票据，约 7 天>",
  "wt":"<短期 web ticket，约 30 分钟>",
  "user_id":"<掌盟内部用户 ID>",
  "uin":"<QQ 号或空>",
  "third_openid":"<微信 openid>",
  "access_token":"<第三方 access_token>",
  "refresh_ct_span":604800,
  "refresh_wt_span":1800
}}}
```

说明：

- 有的版本把 `login_info` 直接放在 `data` 下；取 `data.login_info || data`。
- `openid` 兼容 `third_openid` / `openid` / `open_id` / `third_userid`；`access_token` 兼容 `access_token` / `accessToken` / `token`；还可见 `wt`、`sk` 字段（`login.mjs`）。
- 换取后先调 `get_web_ticket` 校验（见 2.7）。`jcc-mcp` 会尝试 `account_type` 5 和 2，哪个能通过校验用哪个。

**真实失败响应**（`samples/wechat_login_bad_code_error.json`，故意传无效 code）

```json
{"errMsg":"type:business, code:40029, msg:MlolLoginByWechat fail ret=40029, msg=[]",
 "err_msg":"type:business, code:40029, msg:MlolLoginByWechat fail ret=40029, msg=[]",
 "msg":"登录失败,请重试","result":1025}
```

### 2.6 QQ 登录（备选，先不做首发）

**授权页**（手机 QQ 扫码；需要浏览器/WebView）

```text
GET https://openmobile.qq.com/oauth2.0/m_authorize
  ?format=json&status_os=14&status_machine=Mac&status_version=34
  &sdkv=3.5.17.lite&sdkp=a&pf=openmobile_android&isadd=1&scope=all
  &client_id=100543809
  &sign=<md5("com.tencent.qt.qtl_4fbb147f3a7bea78fb36cb38a63e92fb_" + time)>
  &time=<Unix 秒>&display=mobile&response_type=token
  &redirect_uri=auth://tauth.qq.com/&cancel_display=1&switch=1
  &compat_v=1&show_download_ui=false&style=qr
```

签名示例（`time=1797340000`）：

```text
md5("com.tencent.qt.qtl_4fbb147f3a7bea78fb36cb38a63e92fb_1797340000")
= 4b912c4a11252f106ec7f5c2554cbe8b
```

授权成功后页面跳到 `auth://tauth.qq.com/#access_token=...&openid=...`；从 URL 的 `#` 或 `?` 后解析 `access_token`、`openid`。注意重定向地址是 App 专用 scheme，浏览器通常打不开，但导航请求里能截到 URL。

**换取掌盟会话**

```http
POST https://mlol.qt.qq.com/go/auth/login_by_qq
content-type: application/json
user-agent: lolapp/12.8.1 (Android)

{"clienttype":9,"mappid":10011,"config_params":{"client_dev_name":"Mac","lang_type":0},
 "login_info":{"appid":100543809,"openid":"<QQ openid>","qq_info_type":5,"sig":"<QQ access_token>","uin":0}}
```

返回 `data.login_info`，字段同微信（`ct`、`wt`、`user_id`、`uin`、`third_openid`、`refresh_ct_span`、`refresh_wt_span`）。

**NSH 现实**：没有内置浏览器自动化来截 `auth://` 跳转；要么用 NSH WebView（需验证导航事件/自定义 scheme 拦截），要么让用户复制跳转 URL，要么用外部 helper 导出会话（`jcc-mcp` 的 `npm run login -- qq`）。因此微信扫码是更省事的首发路径。

### 2.7 Cookie 拼法、刷新与过期

**微信 Cookie**（来自 `jcc-mcp/player.mjs` 的 `sessionCookie`）

```text
clientType=9; appid=wx5a4a8ac0fd48303a; acctype=wx; openid=<openid>; access_token=<access_token 或 wt>; userId=<user_id>; accountType=5; tid=<wt>;
```

**QQ Cookie**

```text
clientType=9; uin=o<uin>; appid=100543809; acctype=qc; openid=<openid>; access_token=<QQ access_token>; userId=<user_id>; accountType=5; tid=<wt>;
```

- `accountType` 在源码里默认 5；微信换会话时 `jcc-mcp` 会依次试 5、2。QQ 路径没有单独赋值，默认 5。若服务端要求不同值，优先以登录响应/校验结果为准，并在本地保存实际值。
- `access_token` 微信路径可能为空，此时用 `wt` 兜底；QQ 路径用 QQ OAuth 的 `access_token`。
- `tid` 始终放 `wt`。`uin` 仅 QQ 需要；`uin` 拼成 `o<uin>`。

**本地会话建议保存**

```json
{
  "channel": "wx|qq",
  "appid": "wx5a4a8ac0fd48303a",
  "acctype": "wx|qc",
  "account_type": 5,
  "openid": "...",
  "access_token": "...",
  "ct": "...",
  "wt": "...",
  "uin": "...",
  "user_id": "...",
  "refresh_ct_span": 604800,
  "refresh_wt_span": 1800,
  "refresh_at_span": 3600,
  "logged_in_at": "<ISO>",
  "ct_at": 0,
  "wt_at": 0,
  "at_at": 0
}
```

`*_at` 用毫秒时间戳；`refresh_*_span` 由服务端返回，单位秒。

**刷新规则**（`freshSession`）：到 `span` 的 80% 就刷新。

```text
due(at, span) := span > 0 && now >= (at || logged_in_at) + span*800
```

**刷新接口**

| 用途 | 方法/路径 | Body | 成功字段 |
|---|---|---|---|
| 刷新长期/客户端票据 | `POST /go/auth/refresh_client_ticket` | `{"config_params":{"lang_type":0},"ct":"<ct>","user_id":"<user_id>","local_is_new_user":0}` | `data.ct_info.ct`（也兼容 `data.ct`）；可能带新 `wt` |
| 刷新短票据 | `POST /go/auth/get_web_ticket` | `{"config_params":{"lang_type":0},"ct":"<ct>","user_id":"<user_id>"}` | `data.wt`（也兼容 `data.ct_info.wt`）、`data.refresh_wt_span` |
| 刷新微信第三方 token | `POST /go/auth/refresh_third_token` | `{"type":"wx","uuid":"<user_id>","openid":"<openid>"}` | `data.access_token`、`data.time_interval` |

注意：`refresh_third_token` 只对微信要做；QQ 不刷新第三方 token。每次刷新后写回本地会话。

**过期/错误判定**

- `result===1001`：登录态失效（本次实测的真实形状：`{"errMsg":"cookie userid empty","msg":"登录态失效，请重新登录","result":1001}`）；重新扫码。
- `result===100`：`restricted`，目标隐藏战绩或账号无权查看。
- `result===1025`：登录失败（如微信 code 无效/过期）。
- 业务错误里 `err_msg`/`errMsg` 含 `search limit`：搜索限流，本地冷却（`jcc-mcp` 设 10 分钟冷却；实测约 1 小时后恢复）。
- 其他非 0：读 `msg`/`err_msg`；不要无限重试。

## 3. 登录后：找到“我的角色”并查数据

### 3.1 登录账号 ≠ 游戏角色

掌盟会话的 `user_id` 是**掌盟内部用户 ID**；游戏角色还要通过 `search` 或绑定关系定位。掌盟账号与金铲铲角色可能跨 QQ/微信：`jcc-mcp` 已实测“用 QQ 登录的掌盟账号可以查询微信区角色”。所以桌面端不能把登录后的 `user_id` 直接当成金铲铲角色；要提供“绑定我的角色”：

- 输入掌盟 ID（掌盟 App“我”页面的数字 ID，保留前导零）→ 最稳。
- 或输入完整金铲铲昵称（可选大区）→ 搜索并让用户从同名结果里确认。
- 绑定后保存 `{appId, userId, nickname, region}`，以后直接用 `cardOf(userId)`，不再搜索（规避限流）。

可尝试（未验证）：用登录会话的 `user_id` 直接调 `mine/card/get_list`，如果返回 `jgCard` 就当作登录账号自己的角色，省一次搜索。

### 3.2 用搜索找掌盟 userId

```http
GET https://mlol.qt.qq.com/go/customize_search/search_type_keyword
  ?keyWord=<掌盟 ID 或完整昵称>&searchType=1&page=0&pageSize=10
  [&gameId=jgame]
```

- `gameId`：金铲铲为 `jgame`；云顶之弈为 `lol`；不传为通用搜索。`jcc-mcp` 先通用搜索，找不到再 `gameId=jgame`；`koishi-plugin-jgame` 不传 `gameId`。
- 规则：完整昵称才搜索；大小写不限；不收录所有玩家；同名多角色需用大区/段位筛选。
- 按掌盟 ID 查：取 `data.userList[]` 中 `userAppNum`（兼容 `appNum`、`app_num`、`lolAppNum`）精确相等的唯一项，取 `userId`；如果没有唯一匹配就报“无法唯一核对掌盟 ID”。**保留前导零**，不要转 number。
- 按昵称查：先搜索得到最多 10 个 `userId`，逐个 `mine/card/get_list` 取 `jgCard`，用 `gameNickName` 与昵称比对（大小写、空格忽略），再按大区匹配、昵称完全一致、段位排序；其余放进“其他同名角色”。
- 响应形状（`samples/success_response_shapes.json` → `search_type_keyword`）：`data.userList[].userAppNum`、`userId`、`userName`、`userDesc`、`userIcon`。

### 3.3 名片：mine/card/get_list

```http
POST https://mlol.qt.qq.com/go/mine/card/get_list
cookie: <第 2.7 节 Cookie>
content-type: application/json

{"gameToken":"$GAME_TOKEN$","scene":"","uuid":"<userId>"}
```

响应（`samples/success_response_shapes.json` → `mine_card_get_list`）：

```json
{"result":0,"data":{"cardsSort":["jgCard"],"jgCard":{
  "areaId":1,"areaName":"时空裂痕",
  "gameId":"jgame","gameNickName":"<金铲铲昵称>",
  "fullRankTitle":"<段位标题>","rankUrl":"<段位图标>",
  "level":123,"online_state":0,"online_text":"","online_color":"#ffffff",
  "intent":"qtpage://jgame/battle?scene=<scene>",
  "isMainRole":1,
  "listItems":[{"battleId":"<id>","endTime":1797386581,"gameType":"标准排位",
                "rank":"2","set_name":"<赛季>","starItems":[{"heroId":"<id>","heroIcon":"<icon>","starNum":2}]}],
  "tags":[{"tag":"<tag>","value":"<value>"}],
  "uuid":"<userId>"
}}}
```

- 金铲铲名片字段是 `data.jgCard`；云顶是 `data.tftCard`；还有 `lolCard`、`lgCard`。
- 从 `jgCard.intent` 解析 `scene`：`new URL(card.intent).searchParams.get("scene")`。后续接口都带这个 `scene`。
- 没有 `jgCard`：说明这个掌盟账号没有展示金铲铲角色，或未绑定。提示用户到掌盟 App 绑定角色/换账号；不要回退查云顶。
- `jgCard` 为空/无 `intent` 或没有 `scene`：不可查询。

### 3.4 金铲铲查询接口清单

| 用途 | 方法 | 路径 | 请求 body/query | 关键返回 |
|---|---|---|---|---|
| 角色基础信息 | POST | `/go/jgame/get_basic_info` | `{"scene":"<scene>"}` | `data.nickname/area_name/tier/level/icon_url/achievements/online_*` |
| 赛季统计 | POST | `/go/jgame/get_battle_stat_entry` | `{"scene":"<scene>"}` | `data.game_rank/stat_list/badge_list` |
| 最近对局 | POST | `/go/jgame/get_battle_list` | `{"scene":"<scene>","filter":"all","baton":"<可选>"}` | `data.battle_list[]/next_baton/is_hide_battle` |
| 单局详情 | POST | `/go/jgame/get_battle_detail` | `{"scene":"<scene>","battle_id":"<id>"}` | 回合曲线/玩家/其他 7 人/强化/羁绊/装备等 |
| 在线状态 | POST | `/go/jgame/get_online_state` | `{"scene":"<scene>"}` | 在线状态（可选） |
| 完整个人资料 | POST | `/go/user_profile/query/user` | 见 3.5 | 跨游戏角色列表、勋章等（可选，未实测金铲铲） |

所有请求：`POST`、`content-type: application/json`、`user-agent: lolapp/12.8.1 (Android)`、带 Cookie、`redirect: "error"`。

### 3.5 基础信息、统计、列表、详情的字段

**get_basic_info**（真实字段来自类型定义，值示例）

```json
{"result":0,"data":{
  "nickname":"<金铲铲昵称>","area_id":1,"area_name":"时空裂痕","level":123,
  "tier":"璀璨钻石IV","gender":1,"icon_url":"<头像>","rank_color_id":1,
  "online_state":0,"online_color":"#ffffff","online_text":"",
  "achievements":[{"id":"<id>","name":"<成就>","icon":"<icon>","quality_id":1,"quality_icon":"<icon>"}]
}}
```

**get_battle_stat_entry**（来源：`koishi-plugin-jgame`；`jcc-mcp` 未使用该接口）

```json
{"result":0,"data":{
  "game_rank":{"full_rank_title":"璀璨钻石IV 76胜点","rank_url":"<图标>","tier_rank_text":"<排名文本>"},
  "stat_list":{"total":128,"top1":22,"top4":71,"win_rate":17.2,"top_four_rate":55.5},
  "badge_list":[{"badge_id":1207,"count":3,"desc":"<描述>","has_acquired":true,"name":"<勋章>"}],
  "err_msg":"","result":0
}}
```

说明：`total/top1/top4` 在 `koishi-plugin-jgame` 里直接用于总场次、吃鸡、前四；`win_rate`/`top_four_rate` 的口径（小数还是百分数）未实测。`stat_list` 是否只统计当前赛季，未实测（字段名无 season）。`tier_rank_text` 在社区实现中作为“前 X%”文本展示。

**get_battle_list**

```json
{"result":0,"data":{
  "battle_list":[{
    "battle_id":"77","end_time":1797386581,
    "game_match_type":1,"game_match_type_name":"标准排位","set_name":"测试赛季",
    "tag_url":"<tag>",
    "specific_user_battle":{
      "nickname":"甲","ranking":2,"lp_delta":"+10","game_level":"4",
      "piece_list":[{"hero_name":"英雄A","piece_id":1,"star_num":2,"piece_price":3,"is_c":1,
        "picture":"<icon>","full_picture":"<icon>",
        "equip_list":[{"equip_id":1,"picture":"<icon>","full_picture":"<icon>"}]}]
    }
  }],
  "is_hide_battle":0,"next_baton":"b1","picture_pre":"<prefix>"
}}
```

- 金铲铲列表的 `end_time` **实际是开局时间**（`jcc-mcp` README 和字段命名 `start`）；云顶列表才是结束时间。
- `lp_delta` 是字符串（如 `+10`、`-15`）。
- 分页：把上次的 `next_baton` 作为下一次的 `baton`；`next_baton` 为空或与上次相同就停止，防死循环。`jcc-mcp` 最多取 `limit=30` 局；README 称列表一般能翻到最近 35 局左右，抽查旧局详情仍完整。
- `is_hide_battle=1`：目标隐藏战绩。
- 没对局：`battle_list` 为空（云顶甚至不给这个字段）。

**get_battle_detail**

完整结构见 `samples/success_response_shapes.json` → `get_battle_detail`；关键字段：

- `data.battle_id/end_time/duration/game_match_type_name/set_name`
- `data.specific_user_battle`：自己的 `nickname/ranking/lp_delta/piece_list`
- `data.member_battle_list[]`：8 人；每人 `nickname/ranking/full_rank_title/league_points/piece_list_price/piece_list/statistical_data/hex_buff_list/buff_list/charts/stages/reviews`
  - `statistical_data`：`survival_round`、`win_round`、`damage_to_players`、`remaining_gold_coins`、`chess_worth`、`max_con_win`、`max_con_lose`、`most_valuable_hero_*`
  - `charts`：`x_label_values` + `values_left`（血量/金钱）+ `values_right`（人口；人口值除以 10 还原）
  - `stages[].round_list[].{round,is_win,hp_change}`
  - `reviews[]`：按回合的双方棋盘 `discs_top_info`/`discs_bottom_info`，`piece_map`、`menu.tab_left.list[{picture,value}]`（伤害）、`nick_name`、`is_win`
- 这些字段的边界：`reviews` 能看到场上阵容，但不含备战席；强化符文只有选中的，没有选择回合；没有商店/刷新/选秀；装备时间按首次出现在场上推算，不是合成时间；JCC 详情 `end_time` 是结束时间。

**可选 user_profile**

```json
POST https://mlol.qt.qq.com/go/user_profile/query/user
{"opUuid":"<userId>","isNeedGameInfo":1,"isNeedMedal":1,"isNeedCommunityInfo":1,
 "isNeedMainInfo":1,"clientType":9,"isNeedDress":1,"isNeedRemark":1,
 "uuidSceneList":[{"uuid":"<targetUserId>","scene":""}]}
```

返回 `data[]`，每项含 `gameInfoList[{areaId,areaName,gameId,league_point,level,roleName,scene,tier,uuid}]`、`medalList`、`headUrl`、`nickName`、`uuid` 等。来源是 `koishi-plugin-jgame`，未在本次对金铲铲接口实测；可用来列角色，但主力仍建议用 `mine/card/get_list` + `get_basic_info`。

### 3.6 查不到/未绑定/限流时的处理

| 情况 | 判定 | 建议文案/动作 |
|---|---|---|
| 未登录/会话过期 | `result===1001` | “掌盟登录已失效，请重新扫码” |
| 搜索无结果 | `userList` 无匹配 | “没有找到该掌盟 ID/完整昵称，可改用掌盟 ID” |
| 掌盟 ID 匹配不唯一 | 多个/没有精确 `userAppNum` | “无法唯一核对掌盟 ID，请保留前导零” |
| 登录账号没有金铲铲角色 | `mine/card/get_list` 无 `jgCard` | “这个掌盟账号没有展示金铲铲角色；请在掌盟绑定角色，或换绑定账号” |
| 角色隐藏战绩 | `get_battle_list` 的 `is_hide_battle=1` 或 `result===100` | “目标隐藏了战绩或当前账号无权查看” |
| 最近没有对局 | `battle_list` 为空 | “最近没有可见的金铲铲对局” |
| 搜索限流 | `err_msg/errMsg` 含 `search limit` | “掌盟搜索暂时限流，约 X 分钟后再试”；已绑定角色不受影响 |
| 登录失败 | `result===1025` | 重新扫码；检查 code 是否过期 |
| 网络/400/5xx | HTTP 非 2xx | 短重试（只对 429/5xx）；不要重试登录 code |
| 会话被手机端顶掉 | 刷新/查询 1001 | 重新扫码；提示“会顶掉手机掌盟同账号” |

## 4. 数据 → 图表清单（多图少字）

数据源列：`basic`=`get_basic_info`；`stat`=`get_battle_stat_entry`；`list`=`get_battle_list`；`detail`=`get_battle_detail`；`avatar`=名片/基础信息中的图标 URL。

| 想展示的个人信息 | 字段 | 图表 | 依赖接口 |
|---|---|---|---|
| 当前段位/胜点 | `stat.game_rank.full_rank_title`、`basic.tier` | 段位徽章 + 胜点进度卡 | stat/basic |
| 头衔与区服 | `basic.nickname/area_name/level/icon_url` | 个人信息头图（头像 + 昵称 + 区服 + 等级） | basic/avatar |
| 赛季场次/吃鸡/前四 | `stat.stat_list.total/top1/top4/win_rate/top_four_rate` | 环形图（吃鸡/前四/其余）+ 3 个指标块 | stat |
| 前四率/吃鸡率对比全服 | 个人 `stat_list` vs dataj 公开平均 | 横向条形图（我 vs 样本）/ 参考线 | stat + dataj 公开数据 |
| 名次分布 | `list[].specific_user_battle.ranking` (1–8) | 柱状图（第 1–8 名各多少局） | list |
| 名次趋势 | `ranking` + `end_time`（开局时间） | 折线图（纵轴 1–8 反向，可加 5 局移动平均） | list |
| 胜点变化 | `lp_delta` | 正负柱状图；按局累计折线（从 0 起的净变化，不冒充真实 LP） | list |
| 模式/赛季分布 | `game_match_type_name`、`set_name` | 环形图（模式）；堆叠柱（赛季） | list |
| 对局时间习惯 | `end_time`（开局时间） | 7×24 热力图；有足够日期时可做日历图 | list |
| 常用英雄 | `piece_list[].hero_name/star_num/is_c/equip_list` | Top 10 横向条形图（场次、平均名次、前四率）；星级堆叠条 | list |
| 装备使用 | `equip_list[].equip_id/picture` | 横向条形图（出场次数） | list |
| 英雄星级分布 | `star_num` | 堆叠柱（1/2/3 星占比） | list |
| 成就/勋章 | `stat.badge_list[].name/count` | 条形图（次数） | stat |
| 单局血量/金币/人口曲线 | `detail.member_battle_list[].charts` | 多折线图（左轴血量/金币，右轴人口÷10） | detail |
| 单局回合胜负 | `stages[].round_list[].is_win` | 胜负色块条（W/L strip） | detail |
| 单局每回合掉血 | `hp_change` | 柱状图（正负） | detail |
| 单局伤害构成 | `reviews[].menu.tab_left.list[].value`、`statistical_data.damage_to_players` | 条形图/子弹图 | detail |
| 强化符文与羁绊 | `hex_buff_list[].name`、`buff_list[].name` | 环形图/条形图（场次） | detail |
| 单局站位棋盘 | `reviews[].piece_map`（x/y/星级/装备） | 4×7 棋盘（已有棋盘组件可复用） | detail |
| 与同局 7 人对比 | `member_battle_list[].charts` | 8 人血量/金币多折线 | detail |
| 装备首次上场回合 | 由 `reviews` 每回合 `piece_map` 推导 | 甘特/条形时间轴 | detail |
| 个人节奏雷达 | 由多局 detail 聚合：平均生存回合、平均伤害、平均剩余金币、平均棋盘价值、最长连胜/连败、平均名次 | 雷达图（注明为派生指标，不是官方评分） | detail |
| 好友对比 | 手动添加的多个 `appId`/`userId` 的 `basic`+`stat` | 横向条形图（段位/场次/前四率） | 多角色查询；无真正好友列表 |
| 无登录兜底 | 本机收藏、最近查看、查询次数 | 环形图/柱状图/最近列表 | NSH Storage |

建议首页图表数量：6～8 个（段位卡 + 胜率环形 + 名次分布柱 + 名次趋势线 + 胜点变化柱 + 英雄 Top10 条 + 时间热力 + 最近对局，点进去再展示单局曲线）。**少放文字，数字和图为主。**

## 5. 桌面端（NSH）可行性与实现建议

### 5.1 NSH 能力（官方文档）

- `fetch`：标准 Fetch API；支持自定义 `Cookie`、`User-Agent` 等头部。Windows 不保留系统 Cookie，必须每次显式发 `Cookie` 头。重定向会重新检查权限并剥离跨域凭据。来源：<https://nsh.dev/docs/networking.md>。
- 网络权限：`nsh.json` 的 `capabilities.network.hosts` 必须列出主机；未列出会 `ERR_ACCESS_DENIED`。
- `Storage`：异步、跨启动保存字符串键值，总量上限 5MB；已有 `desktop/src/favorites.ts` 用作收藏持久化。
- `Image`：支持 `data:` URI；二维码可直接用 base64 data URL。来源：<https://nsh.dev/elements/image.md>。
- `openUrl`：`capabilities.openUrl` 可打开系统浏览器（QQ 授权可能需要）；`clipboard` 已有，可用于 token 导入。
- WebView：`capabilities.webview` 可内嵌页面，但 QQ 的 `auth://` 跳转截获是否可行未验证；首发不建议依赖。

### 5.2 当前 app 需要改的能力

当前 `desktop/nsh.json` 的 network hosts 只有 `www.dataj.cc`、`jcc.qq.com`、`game.gtimg.cn`、`apps.game.qq.com`；`openUrl` 未开启。实现掌盟微信扫码至少加：

```json
"network": {
  "hosts": [
    "www.dataj.cc","jcc.qq.com","game.gtimg.cn","apps.game.qq.com",
    "mlol.qt.qq.com","open.weixin.qq.com","long.open.weixin.qq.com"
  ]
}
```

若做“打开系统浏览器/剪贴板导入”再加 `openUrl`（scheme `https`）；`clipboard` 已为 true。`Storage` 不需要额外能力。

### 5.3 推荐交互（最小实现）

1. 侧边栏底部放“登录”按钮（未登录）/ 头像+昵称（已登录）。
2. 点击弹登录面板：默认“微信扫码”；二维码用 `Image` data URL 显示；提示“非官方协议，可能顶掉手机掌盟同账号，建议用独立账号；仅本机保存会话”。
3. 每 1 秒轮询；402 自动刷新二维码；405 换会话；404 显示“已扫码，请在手机确认”。
4. 成功后保存会话；尝试用登录账号 `user_id` 取 `jgCard`；没有则进入“绑定我的角色”：
   - 输入掌盟 ID（最稳）或完整昵称+大区；
   - 调 `search_type_keyword`，确认唯一角色；
   - 调 `mine/card/get_list` 取 `jgCard` + `scene`；
   - 保存 `{appId,userId,nickname,region,scene}`。
5. 进入“我的”页：`get_basic_info` + `get_battle_stat_entry` + `get_battle_list(limit=30)` 并行取；首屏渲染 6～8 个图；点某局再调 `get_battle_detail`。
6. 启动时读本地会话，80% 时间提前刷新；1001 时保留旧图并显示“重新扫码”；退出登录清空 session + 角色绑定。

### 5.4 安全与风险控制

- **账号风险**：`jcc-mcp` README 明确写“用非官方客户端登录有账号被限制的风险，建议用 QQ 小号”。不要用主号；不要批量注册/轮换账号绕过限流。
- **会话顶号**：同一掌盟账号只保留一份移动端会话，iOS/Android 互踢；桌面扫码会顶掉手机。用独立 QQ/微信小号登录，查询本人主号角色（跨渠道已验证：QQ 登录可查微信区角色）。
- **限流**：搜索接口有频率限制；卡片/战绩/详情不受影响。缓存 `appId→userId` 和 `nickname→userId` 7 天；搜索被限后冷却，不反复撞。
- **存储**：NSH Storage 是否加密未在文档中承诺；建议加密存储（Rust nshm + Windows DPAPI/Credential Manager），至少在界面明示“凭据仅保存在本机”。不要把 token 写入日志或错误上报。
- **合规**：非官方协议可能违反游戏/平台使用条款；上线前需产品方确认可接受的风险；提供明确的风险提示和随时退出登录；不做自动对局、不修改游戏。
- **数据边界**：隐藏战绩/未绑定角色查询失败；只显示掌盟允许可见的数据；不把聚合统计当成全服真实。

## 6. 官方/第三方渠道调研

### 6.1 腾讯官方

| 渠道 | 登录 | 个人金铲铲战绩 | 结论 |
|---|---|---|---|
| 掌上英雄联盟（腾讯官方 App，App Store 开发者 Tencent Technology (Shanghai)） | QQ/微信 | **有**（官方 App 内） | 唯一官方个人数据入口；但数据走非公开接口，桌面端只能复用会话 |
| 金铲铲之战官网 `jcc.qq.com` | Milo QQ Connect `101491592` / 微信 `wxfa0c35392d06b82f` | 无；登录后展示绑定角色/大区 | 已验证官网 JS；其“数据检索器”只对作者白名单开放 |
| “掌上金铲铲” | 未在 App Store 搜到 | 未发现 | 未发现该官方 App；官方社区是掌盟 |
| 心悦俱乐部 | QQ/微信 | 未发现金铲铲战绩入口 | 首页/公开资料未见 |
| WeGame | QQ/微信 | 未发现金铲铲个人战绩页面；PC 版客户端登录不等于可抓接口 | 未发现公开接口 |
| 腾讯游戏社区 | QQ/微信 | 未发现独立个人战绩接口 | 未发现 |
| 腾讯游戏来联 `getBindInfo` | 活动平台凭据（`openid`+`token`+`code`+`sig`） | 只有绑定角色（`gameRole.roleName/areaName/platName/id`），无对局 | 需完成来联接入；个人开发者不可直接申请；官方文档已读 |
| MSDK `/v2/profile/get_bind_info` | `openid`+`token` | 只有绑定关系/基础资料 | 游戏侧服务接口；无对局历史 |
| QQ/微信开放平台 | QQ Connect / 微信 OAuth | 仅身份（openid/昵称/头像），无游戏对局 | 没有金铲铲个人战绩 API |

关键证据：

- 官网首页 JS：`jcc.qq.com/js/app.f924d2d3.js` 中 `component-login`、Milo 的 QQ/微信 appId、`loginByQQ/loginByWx`、绑定大区 UI。
- 数据检索器 JS：`jcc.qq.com/jccpc/assets/20261216/dataSearch-DhobxVw_.js`；作者名单 `https://game.gtimg.cn/images/lol/act/jkzlkauto/json/authorJson/author.json`；非作者错误提示“当前账号没有数据检索权限，请使用作者账号登录”。
- 来联文档：<https://livelink.qq.com/doc/activities/pages/proto/proto2/getBindInfo.html>；MSDK：<https://docs.msdk.qq.com/v5/zh-CN/Server/bind.html>。
- 掌盟商店页：<https://apps.apple.com/cn/app/id475666808>；金铲铲：<https://apps.apple.com/cn/app/id1478101301>。

### 6.2 dataj.cc

- `/login`、`/me`、`/user` 均 404；首页 HTML 无“登录/注册/个人中心”；公开 `/api/web/*` 无鉴权。（已验证，`samples/dataj_home.html`、`samples/dataj_*.js`、`samples/README.md`）
- 因此 dataj 没有账号可登录，也没有个人战绩。它的价值是给个人图表做全服参照（如平均名次、前四率）。

### 6.3 第三方 App / 项目

| 项目/App | 开发者/主体 | 登录/数据方式 | 与本题关系 |
|---|---|---|---|
| `jcc-mcp`（TeamBreakerr） | 个人开源 | 掌盟 QQ/微信扫码；`login_by_qq`/`login_by_wechat`；查询 `jgame`/`exploit` 接口 | **最完整的参考实现**；本次协议细节主要来源 |
| `koishi-plugin-jgame` | 社区 | 掌盟 Cookie + `refresh_client_ticket`；同 `jgame` 接口 | 第二份独立实现；字段/接口交叉验证 |
| `mimi`（leiyi2000） | 开源 | QQ OpenSDK → `login_by_qq`（带 `mcode`=QIMEI36）→ 共享 `ct/ctt/wt` | 证明设备指纹可能被某些实现附带；`jcc-mcp` 不带也可登录（待确认是否长期） |
| `jcc-helper` | 个人开源（Next.js） | 邮箱验证码/密码 + SQLite；收藏、预定、阵容码同步 | **不是游戏登录**，无法获取个人战绩 |
| 兔小铲 | 北京中乐星球科技（第三方） | 手机号/微信/QQ 登录；App Store 描述以社区/攻略为主 | 下载站称支持“官方助手扫码绑定”，未验证；不能作为可复用接口 |
| 金铲铲助手 | 义乌市幂加网络科技（第三方，非腾讯） | 应用宝页；数据查询/阵容 | 名字像官方但非腾讯；未见开放接口 |
| 云顶攻略助手 | 义乌市幂加网络科技（第三方） | App Store 描述只写“外服手游战绩” | 不提供国服金铲铲个人战绩 |
| 铲铲查 | 个人开发者 | 纯数据查询 | 无个人数据 |

## 7. 样本与证据文件

- **真实抓取**：
  - `samples/wechat_get_sdk_ticket.json`（真实成功，ticket 脱敏）
  - `samples/wechat_qrconnect.json`（真实成功，uuid/base64 脱敏）
  - `samples/wechat_qr_poll_first.txt`（真实 408）
  - `samples/wechat_login_bad_code_error.json`（真实 1025/40029）
  - `samples/unauth_error_shapes.json`（真实 1001）
  - `samples/wechat_qr_demo.jpg`（真实二维码图片）
- **结构样本（不是真实登录抓包）**：
  - `samples/field_schema.jcc.json`
  - `samples/success_response_shapes.json`（所有成功形状、完整请求参数）
- **源码/页面样本**：`samples/repos/`、`samples/jgame_types/`、`samples/koishi_jgame_index.js`、`samples/jcc_home_app.js`、`samples/jcc_datasearch.js`、`samples/dataj_*.js`、`samples/appstore_*.json/txt`、`samples/appdetail_*.html`。

## 8. 未验证项与已证伪项

### 未验证

1. 本次没有携带真实掌盟会话，所以**没有成功登录后的真实响应抓包**；第 3 节的成功字段形状来自 jcc-mcp 源码、测试 fixture 与 community 类型定义，不是线上实抓。字段名可能随掌盟版本变化。
2. `get_battle_stat_entry` 的 `stat_list` 是当前赛季还是跨赛季汇总；`win_rate`/`top_four_rate` 是 0–1 还是 0–100。
3. `get_battle_list` 的“最近约 35 局”是稳定上限还是因账号/赛季变化。
4. `mine/card/get_list` 用登录账号 `user_id` 是否总能自动返回自己的 `jgCard`（尤其跨 QQ/微信）。
5. `get_battle_detail` 的 `charts` / `reviews` / `statistical_data` 在真实金铲铲对局中的字段完整性（`jcc-mcp` README 已说明其能力与缺口）。
6. NSH 里实际跑 `fetch` + `Cookie` + base64 `Image` + 轮询的端到端表现（能力已由官方文档确认，但 app 内未跑）。
7. QQ 授权在 NSH WebView / 系统浏览器里的回跳拦截方式。
8. NSH `Storage` 是否加密；以及 Windows DPAPI 集成的具体实现成本。
9. 第三方 App（兔小铲等）是否真的支持掌盟扫码绑定；只有下载站文案，App Store 描述未见。
10. 官方 jcc.qq.com 登录后的“绑定角色”具体接口（JS 里有 UI/状态，但本次没有独立抓包/复现）。
11. 搜索限流的精确时长与触发阈值（jcc-mcp 记录通用约 1 小时、`gameId=lol` 更久；本次未复现）。
12. `user_profile/query/user` 对金铲铲角色的返回；仅在 koishi 源码中存在，未实测。

### 已证伪

1. “jcc.qq.com 登录后能看个人金铲铲战绩”——官网 JS 只有登录/绑定角色/作者校验；数据检索器对非作者返回无权限；未发现个人战绩路由。
2. “dataj.cc 有个人账号/个人战绩”——登录/个人中心路径均 404，首页无登录入口。
3. “掌盟扫码登录必须带设备标识（QIMEI36/mcode）”——`jcc-mcp` 的 `login_by_qq`/`login_by_wechat` 没有该字段；“无设备标识不可登录”不成立。`mimi` 附带 `mcode` 是额外风控字段，不代表必需。
4. “用登录账号就能看到自己的金铲铲角色”——登录账号与游戏角色是两套标识；`jcc-mcp` 需要按掌盟 ID/昵称定位角色，跨 QQ/微信时尤其如此。（官网也有单独的“绑定角色/大区”。）

## 9. 参考来源

- jcc-mcp：<https://github.com/TeamBreakerr/jcc-mcp>（分支 `jcc-mcp`；`login.mjs`、`player.mjs`、`battle.mjs`、`README.md`）
- jcc-helper：<https://github.com/mikey0253z-spec/jcc-helper>
- koishi-plugin-jgame：<https://cdn.jsdelivr.net/npm/koishi-plugin-jgame@0.1.2/lib/index.js>；社区帖 <https://forum.koishi.xyz/t/topic/11570>
- mimi：<https://github.com/leiyi2000/mimi/blob/main/plugins/lol/README.md>
- jgame 类型定义：<https://github.com/initialencounter/2022-12-24>（`plugins/Games/jgame/src/types/**`）
- 金铲铲官网：<https://jcc.qq.com/>；JS 文件见第 6.1 节
- 掌盟 App Store：<https://apps.apple.com/cn/app/id475666808>；金铲铲：<https://apps.apple.com/cn/app/id1478101301>
- 应用宝「金铲铲助手」：<https://sj.qq.com/appdetail/com.tftplay.jcc>；「云顶攻略助手」：<https://sj.qq.com/appdetail/cloud.miplus.tft>
- 腾讯游戏来联绑定查询：<https://livelink.qq.com/doc/activities/pages/proto/proto2/getBindInfo.html>
- MSDK 绑定关系：<https://docs.msdk.qq.com/v5/zh-CN/Server/bind.html>
- NSH 网络：<https://nsh.dev/docs/networking.md>；Storage：<https://nsh.dev/modules/nsh.md>；Image：<https://nsh.dev/elements/image.md>
- dataj.cc：<https://www.dataj.cc/>
