# EVIDENCE — 金铲铲「预测预览 / 商店预测」机制调研

- 采集日期：2026-12-31（Asia/Shanghai）
- 说明：以下均为公开可访问来源的原文摘录；引号内为原文，方括号内为笔者补充。
- 来源类型：A=官方；B=公开源码/逆向数据；C=厂商/卖家自述；D=社区/演示。
- 重要：C/D 类只能证明「有人这样说/有演示」，不能证明机制真实；B 类只能证明「公开材料里能这样读」，不代表已实机复现。
- 未下载、未运行任何可疑 APK/工具；未修改 MuMu/系统配置。Reddit 因网络限制只取得搜索片段（E15）；部分 Telegram 帖子无日期或以搜索页日期为准。

---

## E1. Riot 官方第三方工具规则（未来抽牌禁令）

- URL：https://archive.runeterra.net/na/developer-corner/YvAMskwh
- 原文标题：*Our Approach to Teamfight Tactics Third-Party Tools*
- 日期：2019-10-11（页面/搜索索引）
- 类型：A
- 原文摘录：
  > “1. A program cannot provide information obtainable only through a third party tool
  > - RNG ‘godmodes’ like exact future rolls and future item drops
  > - Win percentages of player v. player matchups based on specific team and …”
  >
  > “RNG ‘godmodes’ like exact future rolls and future item drops”
- 说明：官方把「精确预测未来抽牌/装备掉落」列为禁止能力；这是规则，不是「已有工具实现」的证据。

## E2. Riot 2026 年内存访问限制

- URL：https://support.riotgames.com/en-us/riot/performance/game-memory-access-removed-for-third-party-apps
- 日期：公告页/搜索索引 2026-09-29；生效 2026-10-06；宽限至 2027-04（抓取 2026-12-31）
- 类型：A
- 原文摘录：
  > “Starting October 6, 2026, Riot will begin proactively preventing **game memory access by default for all unknown third-party applications,** for all titles, including League, TFT, and VALORANT. For known and currently approved tools, we will have an extended grace period until April 2027, after which time, they will need to have switched to the official APIs.”
- 说明：适用于 Riot 的 League / TFT / VALORANT；**不直接适用于腾讯独立运营的国服金铲铲**。它证明 Riot 对 TFT 第三方内存读取的态度，不证明金铲铲客户端的实现。

## E3. TFT 客户端当前商店的内存读取（公开源码/逆向）

- URL：https://github.com/conradftw/TFT-Tooltips-Twitch-Extension-Companion
- 日期：仓库创建 2024-01-06；README 抓取 2026-12-31
- 类型：B
- 原文摘录：
  > “The TFT Tooltips Companion App works behind the scenes while you are streaming, reading live TFT game data from memory.”
  >
  > “Note: the TFT Tooltips Companion uses ‘passive memory reading’ in order to get live data. Apps like Blitz.gg, Overwolf, and others also use this technique to get data that the Riot API does not provide.”
  >
  > “Since a Riot API for accessing live TFT game data does not exist, the TFT Tooltips Companion App utilizes memory reading to retrieve real-time info, such as:
  > - Traits on the current POV
  > - What units are in the shop for the current POV
  > - What units are on the current POV.”
  >
  > “HudShopBase - This is the shop shown on screen containing info like the 5 units in shop, their costs, and other stuff like the current roll cost. This offset works for both when a streamer is playing TFT as well as using the spectate function.”
- 说明：公开 TFT 内存读取的目标是**当前**POV 的商店 5 格；未见 next-shop/seed 字段。不能据此断言「不存在」下一商店，但能证明「读当前商店」是成熟路线。

## E4. 金铲铲公开 IL2CPP 扫描：RandomSeed 与当前商店字段

- URL：
  - repo/README：https://github.com/gzy3894-png/jcc-scan
  - 扫描报告：https://raw.githubusercontent.com/gzy3894-png/jcc-shell/master/data/SCAN_REPORT.txt
  - 扫描目标：https://raw.githubusercontent.com/gzy3894-png/jcc-scan/master/jni/include/scan_targets.h
- 日期：扫描 `generated: 1784384684` = 2026-07-18 22:24:44 +08:00；仓库创建 2026-07-18；游戏版本 2.5.1
- 类型：B
- 原文摘录（`SCAN_REPORT.txt`）：
  > `### ChessBattleModel ns=ZGameChess`
  >
  > `| 0x1d8 | RandomSeed |`
  >
  > `### PlayerModel ns=ZGameChess`
  >
  > `| 0x100 | OnReFreshBuyHero |`
  > `| 0x168 | RefreshHexCount |`
  > `| 0x268 | freeRefreshCnt |`
  > `| 0x598 | StoreData |`
  > `| 0x5a0 | buyherodata |`
  >
  > （另有 `| 0x4e8 | _randomBuffDic |` 等随机/展示相关字段；`RandomSeed` 是唯一明确命名的 seed 字段。）
- 原文摘录（`scan_targets.h`）：
  > `{"", "BuyHeroView"}, {"", "ChessBattleStage"}, {"", "PlayerModel"}, …`
  >
  > `"OnRefreshHeroRet", "HandleRefreshHero", "HandleRefreshBuyHero", "ReqRefresh", …`
- 说明：
  - 这证明公开扫描数据中存在 `RandomSeed` 与当前商店/玩家字段；**不证明** `RandomSeed` 驱动商店 RNG，也不证明有 next-shop 缓存。
  - 扫描报告未列出字段类型/方法体；公共仓库是社区逆向产物（0 stars，作者自述），不是官方文档。我们仅远程读取，未运行 scanner。

## E5. 公开 JCC Controller：hook 刷新回调、读当前商店

- URL：https://github.com/gzy3894-png/jcc-controller-251/releases
- 日期：以下发布说明均为 2026-07-19
- 类型：B/C（公开仓库 + 作者发布说明；全套 APK 未下载/运行）
- 原文摘录：
  > **v2.5.4**：“原版内核定点补丁：商店刷新 hook BuyHeroView.OnRefreshHeroRet -> ChessBattleStage.HandleRefreshBuyHero。英雄/玩家关键字段已核对与赛季一致未改。固定签名可覆盖 2.5.2/2.5.3。日志见游戏 files/log.txt”
  >
  > **v2.6.1**：“深度对照原SO 0x7d7a4 商店槽读法 + HeroRoot.ReqBuyHero + 无资源hook。牌库/商店/自动买路径静态钉死。”
  >
  > **v2.6.3**：“**商店槽** ChessBattleGlobal → GetBuyHeroView → HeroRoot._dataId（无 FindObjectOfType）”；“**预测层闪退修复** - 无局海克斯 EMPTY（避免覆盖层误判 inBattle） - battleState=4 才画剑标（对齐 UI 反编译）”
  >
  > **v2.6.6**：“进对局等几秒再开「**对手预测覆盖层**」。”
  >
  > **v2.6.2**：“hybrid 2.6.2 certified static: hex/board/pred/warn/shop; zero asset hooks; fixed keystore.”
- 说明：
  - 该项目的「预测（pred）」与“shop/hex”是分开的功能；`battleState=4 才画剑标`、`对手预测覆盖层` 指向**下一回合对手预测**，不是下一商店预测。
  - 它确实 hook 了刷新回调（`OnRefreshHeroRet`/`HandleRefreshBuyHero`）来读刷新后的商店；这是 (d)「hook 当前刷新」的直接公开证据。
  - 未实机复现；发布说明中的版本/方法名需实机验证。

## E6. XF 工具：功能宣称、内核驱动、「指定商店」更新

- URL：
  - https://t.me/XFchart/5 （早期文件帖，无日期）
  - https://t.me/XFchart/2181 （2026-12-21）
  - https://t.me/XFNHNB666/2792 （2026-12-04）
  - https://t.me/XFNHNB666?q=指定 （2026-09-02 的指定海克斯/重铸）
  - https://t.me/XFNHNB666?q=内核 （2026-02-08 v3.0 增加海克斯预测）
  - 转售/搬运：https://t.me/s/czenb6?q=%E8%AE%B0%E7%89%8C%E5%99%A8 （2026-12-27，XF 630）
  - 水印频道：https://t.me/s/Lingzzj （「QQ 游戏大厅合集」，抓取 2026-12-31）
- 类型：C
- 原文摘录：
  > “XF金铲铲 功能：\n> 1.卡牌预测\n> 2.玩家预测\n> 3.商店预测\n> 4.经济预测 提示\n> 5.对接橘子🍊驱动”
  >
  > “近期更新内容（12.23）：… **2. 重点优化指定商店精准出手与命中率，修复高延迟、对局边界场景下偶发出手偏少、误出手、卡顿及部分机型闪退问题** \n> **3. 优化纯 C 模式进局与刷新稳定性，修复部分高版本安卓机型内核驱动兼容问题**”
  >
  > “记牌器更新纯驱动内核版本[无任何注入痕迹 妈妈再也不用担心拉闸了]”
  >
  > “更新指定海克斯\n> 更新指定重铸\n> **这两功能准确率均不可能达到100% 有错误的概率 自行判断使用** \n> 海克斯指定选好了它会自动刷新 …”
  >
  > “更新指定商店[与拿牌通用 在拿牌那里勾选你需要的棋子将会自动预测并自动刷新拿牌]”（XF 630，转售频道搬运）
  >
  > “XF金铲铲3.0更新内容：… 7.增加海克斯预测 … 9.单机功能，选择指定玩家，修改其血量，经验，金币等功能…”（2026-02-08）
  >
  > @Lingzzj：2026-10-19“这俩天会修复 XF5.1 指定云下发问题 这俩天手里有活忙完了来盘它”；2026-10-21“XF6.0 完美破解 指定功能也修复了 修复安卓区封号问题”；2026-11-09“QQ 黑屋记牌器更新 修复对手预测 修复对手站位 修复海克斯预测 更新支持大橘大利模式”；2026-10-23“外面有指定的都是骗子 注意是骗子 都是纯骗”
- 说明：
  - 卖家确实宣称「商店预测/卡牌预测/经济预测」，但从未给出算法、样本或命中率定义。
  - 更新重点实际是「指定商店/指定海克斯」的**自动刷新与点击**；「命中率」在上下文中更像点击/出手成功率，而非预测下一刷准确率。
  - 「纯驱动内核、无注入」说明读取路线是内核驱动，不是纯 OCR；但同样不能区分「读当前商店」与「读下一商店」。
  - @Lingzzj 是分发/破解/转售频道，不是原开发者；它证明截图水印所处的生态与「指定」是付费/破解功能，不证明机制。
  - 这些是卖家自述，未独立验证。

## E7. Cameal/OvO：纯外部只读、MuMu、海克斯预测

- URL：
  - https://t.me/Cameal_OvO/1904 （2026-12-11）
  - https://t.me/Cameal_OvO/2066 （2026-12-30）
- 类型：C
- 原文摘录：
  > “金铲铲是纯外部，只读取\n> 不存在任何修改内存或外部Call以及shellcode等功能”
  >
  > “金铲铲记牌器\n> 更新日志：…\n> **非注入，无任何修改内存功能**\n> 支持MuMu模拟器(其他模拟器没试过)\n> …功能：牌库显示|对手预测|海克斯预测|自动拿牌(仅支持4费及以上)”
- 说明：自称只读、非注入，支持 MuMu，且提供「海克斯预测」；这是「只读工具也能宣称预测」的例子。没有说明「下一商店」或算法。未独立验证。

## E8. LV 内核：预判本局海克斯 / 下回合对手，驱动列表

- URL：
  - https://t.me/s/sykj52000/19666 （2026-12-31）
  - https://t.me/s/sykj52000/19523 （2026-12-21）
- 类型：C
- 原文摘录：
  > “金铲铲之战 lv内核 12.31更新\n> 适配最新版本\n> 功能：\n> 透视牌库 预判下回合对手 预判本局海克斯\n> 支持驱动：qx rt gt 天堂”
  >
  > “金铲铲之战- LV内核 12.21更新 … \n> 更新内容\n> 预判下轮海克斯\n> 预判下回合对手\n> 适配最新版本\n> 功能：\n> 牌库透牌剩余数量\n> 玩家信息：例如金币等\n> 建议使用驱动读写内存读写可能触发闪退\n> 测试无问题的驱动：rtdev 天堂 其他自测”
- 说明：卖家明确宣称「预判本局海克斯」；若为真，说明海克斯/强化符文系统存在可提前读取的预生成数据（或玩家看不到的将来信息），但**不能外推到商店**。使用内核驱动读取；未独立验证，且「预判本局海克斯」是高风险宣称。

## E9. 对手当前商店 / 玩家金币等当前隐藏信息

- URL：https://t.me/s/czenb6?q=%E9%87%91%E9%93%B2%E9%93%B2%E8%AE%B0%E7%89%8C%E5%99%A8 （2026-12-27）
- 类型：C
- 原文摘录：
  > “对手预测 符文预测
  > 玩家信息 人机识别
  > 三星预警 库存预警
  > **对手商店：（对手当前商店的牌 如果有卡你牌 自动高亮）**”
  >
  > 另处：“**玩家信息：例如金币等**”
- 说明：明确是「对手**当前**商店」，不是未来商店；这类信息不可能靠 OCR 从自己的屏幕得到，说明用了内存/驱动读取（或服务端数据）。它证明「当前隐藏信息」可读，不证明「未来信息」可读。

## E10. 驱动读写检测与崩溃风险

- URL：https://t.me/s/sotsyy?before=474140 （2026-12-21）
- 类型：C
- 原文摘录：
  > “注意：\n> 1.游戏对读写方面有检测内存读写必拉，所以没有写内存读写。\n> …
  > 建议使用驱动读写内存读写可能触发闪退\n> 测试无问题的驱动：rtdev 天堂 其他自测”
- 说明：卖家自述游戏检测内存读写、写内存风险高；同时也说明其工具使用驱动读写。未独立验证。

## E11. 纯 OCR + 输入自动化（无内存、无预测）

- URL：https://52pojie.cn/thread-1969253-1-1.html
- 标题：`[Python 原创] 金铲铲利用paddleocr+pyautogui来实现自动买牌。妈妈再也不用担心我漏牌了`
- 日期：2024-10-02；作者：无阻
- 类型：B/D
- 原文摘录：
  > “国庆放假玩了一天金铲铲之战。… 一气之下写了个自动买牌的 但是目前只实现了识别英雄名之后自动买牌的功能 …”
  >
  > “金铲铲利用paddleocr+pyautogui来实现自动买牌”
- 说明：证明自动拿牌/自动刷新类功能可以纯 OCR + 模拟输入实现；它不能预测未来，但可以做出「已出85次/拿到目标60次」这类循环计数。对截图而言，自动化部分不需要内存；只有「刷新前显示下一商店」才需要别的通道。

## E12. Bilibili 演示（「自研预测」「指定商店」）

- URL / 日期：
  - https://www.bilibili.com/video/BV1HHah63E9m/ 《金铲铲之战自研预测》，2026-09-27 15:09（pubdate 1790492987）
  - https://www.bilibili.com/video/BV1bzai6NE3L/ 《指定商店》，2026-09-28 13:08（pubdate 1790572085）
  - https://www.bilibili.com/video/BV1Xkg66wEoB/ 《金铲铲辅助排位可以用的功能：预测对手➕这局的海克斯➕牌库➕自动拿牌…》，2026-07-22 08:12
- 类型：D
- 原文摘录（标题/描述）：
  > “金铲铲之战自研预测”；描述：“TG@yianyydsa9 … 单纯分享软件”
  >
  > “指定商店”；描述：“TG yian …”
  >
  > “金铲铲辅助排位可以用的功能：**预测对手➕这局的海克斯➕牌库➕自动拿牌**。刷准备功能是人机局才可以用”
- 说明：只有标题/演示，无源码、无原理、无命中率；不能作为「预测下一商店」的证据。

## E13. 社区风险警告（指定牌库/海克斯）

- URL：https://rr6w.cc/thread-900-1-1.html
- 标题：【已失效】安卓-XF 金铲铲之战 插件 破解
- 日期：2026-10-18 15:25
- 类型：D
- 原文摘录：
  > “【使用介绍】: 卡密:无 功能:金铲铲指定牌库和海克斯 **警告⚠️:这个功能已经大规模封号，慎用 小号娱乐，不要开大号。**”
- 说明：论坛/转售者的风险警告；「大规模封号」无独立统计，不能作为确定结论，但可作为风险信号。

## E14. 规则性「下一刷必出」与商店生成规则

- URL / 日期：
  - TFTips Unlocks：https://tftips.app/en/specs/unlock （抓取 2026-12-31）
  - TFTips Shop：https://tftips.app/zh/specs/shop （抓取 2026-12-31）
  - Riot 官方补丁 19.1：https://teamfighttactics.leagueoflegends.com/en-us/news/game-updates/teamfight-tactics-patch-19-1 （2026-12，页面标注 DECEMBER 2ND / 7TH / 8TH）
- 类型：A/B
- 原文摘录：
  > “Unlocking a champion guarantees one copy in your next shop. - Your next shop is whichever comes first: your reroll or the refresh at the start of a round. The copy goes in the rightmost slot.”
  >
  > Riot 官方 19.1：“Once a unit is unlocked, that unit will appear in the furthest right slot of your shop on your next roll.”
  >
  > TFTips Shop：“商店 5 个槽位的弈子按以下方式确定。1. 依据本表概率确定费用。2. 从该费用且仍在卡池中(即尚未被任何人购买)的弈子中随机抽取 1 个。”；“所有玩家共享这些卡池”等。
- 说明：
  - 存在「解锁后下一商店最右格必出」这种规则性保证；这与 RNG 预测无关，不能解释任意 5 格的「预测」。
  - Shop 生成规则（费用概率 + 共享牌池抽取）是社区/工具站整理；Riot 未公开逐行代码。Riot 的补丁注释可确认部分规则（解锁必出）。

## E15. Reddit 社区的两种相反说法（未验证）

- URL / 日期：
  - https://reddit.com/r/TeamfightTactics/comments/csbec2/whats_the_reason_behind_unit_not_showing_up_in_my （2019-08-19）
  - https://reddit.com/r/TeamfightTactics/comments/1ihbrz4/tft_shop_rolls_second_shop_determined （2025-02-04）
- 类型：D
- 原文摘录：
  > 2019：“Every LoL account rolls a ‘seed number’ when it starts playing games of TFT. That seed when added to the 7 other seed numbers determines the exact champions that will show up on every roll of the game, regardless of who is taking what.”
  >
  > 2025：“It isn't predetermined. In the event that shops are populated at the same time (like round start), The person at 12 o clock of the map gets their cards populated first. Then the order rotates clockwise and the shop populated for that next person.”
- 说明：两种说法都来自社区，均无 Riot 官方确认/代码；不能作为结论。把它们列出，是为了说明「每账号 seed 决定全部牌序」是未经证实的社区假说，而不是既定事实。

## E16. MuMu 官方 Root 支持

- URL：https://mumu.163.com/help/20261210/win-0015.html
- 日期：2026-12-10
- 类型：A
- 原文摘录：
  > “1、打开 MuMu模拟器-MuMu安卓设备，在窗口右上角点击‘…’，选择‘设备设置’。\n> 2、在设备设置中选择‘开发者选项’，开启‘Root 权限’开关。\n> 开启后，系统会自动安装 Root 权限管理应用 KernelSU。”
  >
  > “开启设备的 Root 权限后，还需要为目标应用单独授权。”
- 说明：MuMu 官方文档支持开启 Root；本机未修改配置、未验证实际生效。旧版 MuMu 另有「设置中心-其他-Root 权限」路径（https://mumu.163.com/help/20230306/35047_1076595.html ，2026-06-05 页面）。

## E17. 本机只读检查（2026-12-31）

- 类型：本地实测
- 命令与结果（只读）：
  - `adb devices -l`
    ```
    List of devices attached
    adb-NFTS5L65W4DMBMX4-Mjj7yR._adb-tls-connect._tcp device product:PHZ110 model:PHZ110 device:OP5661L1 transport_id:1
    ```
  - `adb shell getprop`：
    ```
    ro.product.manufacturer=OPPO
    ro.product.model=PHZ110
    ro.build.version.release=17
    ro.build.version.sdk=37
    ro.debuggable=0
    ro.build.type=user
    ro.product.cpu.abi=arm64-v8a
    ```
  - `adb shell id`：
    ```
    uid=2000(shell) gid=2000(shell) groups=2000(shell),...
    ```
  - `adb shell 'which su; ls -l /system/bin/su /system/xbin/su'`：无输出（无 su）。
  - `adb shell pm list packages | grep -iE 'jcc|jinchan|spatula|tencent|tmgp'`：未出现 `com.tencent.jkchess`；出现 `com.tencent.wetype` 等其它腾讯包。
  - `adb root`：`adbd cannot run as root in production builds`。
  - MuMu：`D:\MuMuPlayer`，`install_config.json` 版本 `6.8.25.0`（product `MuMu6.0`）；`MuMuNxService.exe`、`MuMuRemoteService.exe` 运行；检查时未发现 16384/7555/5555 监听端口；未连接 MuMu 的 ADB 设备。
- 说明：
  - 当前 ADB 设备是 OPPO 真机（Android 17，user build，未 root），不是 MuMu；任务描述中的「无设备」在当前复查时已不成立。
  - 未安装金铲铲 `com.tencent.jkchess`，因此无法做本机内存/字段验证；未修改任何配置。

## E18. Android 内核硬件断点 hook 的通用机制（非金铲铲专用）

- URL：https://xiaosan-re.github.io/2026/07/02/android-hardware-breakpoint-hook
- 日期：2026-07-02
- 类型：B/D
- 原文摘录：
  > “Android 用户态不能直接写 EL1 Debug 寄存器，常规 ptrace/perf 路径又太显眼。要做得稳，最直接的路是进内核：用 APatch / KernelPatch 的 KPM，在内核侧写 `DBGBVR/DBGBCR`，hook `do_debug_exception`，命中后记录寄存器、读参数内存，甚至在异常返回前直接改目标进程数据。”
  >
  > “目标指令不变、函数头不变、method 表不变、GOT/PLT 不变；命中靠 CPU Debug 寄存器比较，异常由内核消费。”
- 说明：证明「内核驱动 + 硬件断点」可以在不改用户态代码/数据的情况下拦截函数；这是通用技术资料，不是金铲铲实现，也未在游戏中验证。卖家更新日志中的「断点」「内核驱动」可能属于这一类，但未证实。

---

## 附：如何区分「真预测下一刷」与「刷新后读当前商店」

若要在后续拿到工具/录屏，建议按这个最小对照判断（不需要写作弊代码）：

1. **时序**：记录「点击刷新」的时间戳与工具预览出现的时间戳。若预览在刷新请求发送前就显示 5 格，并在刷新后保持不变/命中，才支持「预测下一刷」；若预览在刷新返回后出现，则是读当前商店。
2. **池状态扰动**：在刷新前买/卖一张会进入下一商店的牌，或升级改变费用概率；观察预览是否随当前池/等级更新。若预览跟随当前状态变化，可能是 (c) 模拟；若完全不变，可能是 (b) 预生成或固定序列。
3. **同一状态重复**：在相同状态（不改变金币/牌池/等级）下重复读预测（不刷新）；若每次给出同一组 5 格，才可能是预生成/固定；若给出不同概率/不同结果，可能是随机模拟。
4. **内存对照**：在受控只读环境里，核对 `BuyHeroView`/`StoreData` 与工具预览的 5 个 ID 是否一致；再查是否存在一个在刷新前就存在的 next-shop 结构（目前公开扫描未见）。
