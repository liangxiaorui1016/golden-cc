# PLAN-TOOLS-ROUND5 — 悬浮窗「完整面板」按 Blitz 补足信息 + 悬浮窗页布局重排（2027-01-01）

用户 12:03–12:18 反馈（原话要点）：
- 「这才是紧凑型的样子而且，你点击『紧凑型』后，你看左边为什么要变化这么大呀？」（指 OverlayPage：切换样式时左侧控制面板高度剧变、内部被拉开大片空）
- 「你看一下现在这个样子，不是我想要的呀……人家那信息明显比你这多呀。全展开的面板能不能看到？你这个信息有点少啊，只是把站位又给我放上去了，你看人家上面还有选项的。」
- 参考图：`refs/overlay/blitz-comps-overlay.png`，以及用户发的高清图 `C:\Users\lr\AppData\Roaming\alma\attachments\5147585b3270fbc8\image.png`（Blitz 完整面板：顶部徽章+阵容名+等级节奏+羁绊小图标；Core 英雄行带名字 + Avg/PR/1st/Top4 四统计；**选项条 Quick Start / Items / Units / Early Comps / Gold Spend**；左列变体列表带缩略棋盘；右列棋盘站位、Leveling、Item Priority、Carry Units；底部 Win Conditions）。
- 要求：计划补充修改后让子代理实施；两种样式都要可拖动（上一轮已完成基础拖动）。

## 已核实的事实（直接用，不要再猜）

**数据（dataj + 官方，已 curl 核对）**
- `/comp/{id}` 顶层字段只有：`avgPlacement, compId, conditions, dataMode, desc, equips, gameCode, heroes, name, pickRate, placementDistribution, sampleCount, tier, top4Rate, topRate, traits`。**没有** leveling / early / variant / boards / gold。
- **能做**：TierBadge（`tier`）；四统计（`avgPlacement / top4Rate / topRate(登顶) / pickRate(登场)`，当前面板漏了 `topRate`）；Core 英雄行（`heroes[].isCore/isCarry/isSubCarry/heroName/price`）；站位棋盘（`position/heroStarNum` + `equips`）；羁绊（`traits` + `traitTiers`）；**装备优先级**（`/comp/{id}/equips` 的 `sampleCount/playRate/avgPlacement/type`，现成 `DetailSections` 用过）；**变阵**（`/comp/{id}/battle-builds`：`peopleNum / winRate / sampleCount / heroes[].position/heroStarNum`，注意 `avgPlacement/top4Rate/topRate` 9/12 是 null → 用 `winRate`+`sampleCount`）；**英雄星级门槛**（`/comp/{id}/heroes` 的 `starBreakdown` 与 `equipCountBreakdown`，现在全仓没人渲染；注意该接口返回全赛季 61 行，必须按 `comp.heroes` 过滤）；条件/必选海克斯（`conditions`）；名次分布（`placementDistribution`）。
- **不能做（无数据源，不做）**：Leveling 表（Lvl2..9 概率/金币）、Gold Spend、`Fast 10` 这类等级节奏标签。用「N 人成型」（battle-builds 最大 `peopleNum`）替换节奏位。
- 数据请求走现有 `fetchCompPiece`（缓存 4 分钟 / 200 条），切套不重复请求；完整面板比紧凑条多拉 battle-builds / equips / heroes 三份，只在完整面板样式下拉。

**真机实测（上一轮）**
- `desktop={{ windowDrag: true }}` 顶栏拖动两种样式都生效；位置记忆（`Storage`）跨重启恢复；双击不最大化；`Ctrl+Shift+O / I` 正常。
- 拖动时会把悬浮窗变成前台窗口（抢焦点，`activate:false` 也如此）；单击顶栏不抢焦点。
- `activate:false` + `focusable:true` + `pointerEvents:auto` 仍收不到 NSH `onPress`（`DESIGN.md` 已记）；窗内要可点必须 `activate:true`。
- 窗口变高时没有把位置拉回屏内：停在屏幕下方时切成完整面板，底边出屏 → 需在高度变化后做 clamp。

## 硬规则（同前）

代码零注释；只用 nsh-ui + 现有 `src/ui/*` + `theme-nsh.json` token（不写死颜色字面量）；官方美术用数据 `picture`；文字极少（只名称/数字这类短标签）；不新增依赖；不动装备速查与其它页面；`Board.tsx` / `EntityDialog.tsx` / data 层只读复用（缺什么接口在 `dataj.ts` 加导出即可，不改已有函数行为）。
测试硬禁令：只准 `nsh test Overlay.test.tsx --target windows --headless`；禁止全量 / screenshots.test.tsx / App.test.tsx。命令前 `export PATH="$LOCALAPPDATA/nsh/bin:$PATH"`、`export RUSTUP_TOOLCHAIN=1.97.1-x86_64-pc-windows-msvc"`。`nsh check` 0 错、`nsh build` 过。截图用例落 `tmp/` 自己 Read。

单条 lane：worktree `E:\workspace\golden-cc-wt-overlay5`（分支 `lane/overlay-r5`），负责 `src/components/overlay/*`、`src/overlay.ts`、`src/pages/OverlayPage.tsx`、`Overlay.test.tsx`、`OverlayHarness.tsx`、`src/data/dataj.ts`（仅新增导出，不改已有行为）、README/DESIGN 对应段落。

---

## 1. OverlayPage 重排：控制条移到页首，左栏不再随样式变化

现在「左控制面板拉伸对齐右侧预览」是切换样式时左边剧变的原因 → 改成：
- 页头下方一条**整行的控制条 Panel**（横向排布、窄窗自动换行，高度不随样式变）：`logo + 对局悬浮窗`、`开启悬浮窗 / 关闭悬浮窗`、样式 `ToggleGroup`（紧凑条 / 完整面板）、来源 `ToggleGroup`（强势阵容 / 我的收藏）、`上一套 / 下一套`、两块热键键帽（`Ctrl Shift O`、`Ctrl Shift I`）。
- 控制条下方是内容行（`flex-1 min-h-0`）：左边「预览」（按当前样式 1:1，宽 = 该样式窗口宽；高度超出时该列内部滚动），右边「阵容卡片」等宽栅格（内部 Scroll，现有实现搬过来）。窄窗放不下时允许上下堆叠（`flex-wrap`）。
- 页面下方不再强制留大片空白；也不要再出现切换样式时某块高度剧变。
- 样式/来源/上下套/开关行为不变；`OverlayHarness` 若有依赖旧布局的断言/占位一并更新。

## 2. 悬浮窗尺寸：两种样式不同宽

- 紧凑条：宽 520，高随内容（不变）。
- 完整面板：**加宽到约 780**（Blitz 那种双列信息量；具体数值按内容排布微调，639–820 之间都行），高随内容自适应；预览与真实窗共用同一套尺寸函数（`overlaySize()` 按样式返回）。
- 高度变化后（切样式/切套/内容变多）把窗口位置 clamp 回当前屏 `visibleBounds`，底边出屏就往上顶（修复真机发现的出屏问题）。
- 两种样式都能拖（沿用现有 `windowDrag` 顶栏 + 位置记忆），双击仍不最大化。

## 3. 完整面板内容：照 Blitz 的「选项条 + 多区块」，按可得数据实现

结构（自上而下）：
1. **顶栏（拖动把手）**：`TierBadge`（S/A/B… 官方样式组件）+ 阵容名 + `N 人成型`（battle-builds 最大 peopleNum）+ 阵中羁绊小图标（官方，≤4 个 20px）；右侧 4 个统计：`均排` `前四` `登顶` `登场`（补上 `topRate`），数字 `tabular-nums` 金色；页码圆点。
2. **选项条（可点击切换）**：`速览 / 装备 / 英雄 / 变阵 / 条件`（对应 Blitz 的 Quick Start / Items / Units / Early Comps / Gold Spend；某分区数据为空就直接不显示这个 tab）。当前 tab 用金色高亮。
3. **分区内容**（每个分区都要紧凑、图文为主、不写说明句）：
   - **速览**：Core 英雄行（官方头像 + 名字小字 + 每人装备小图标）＋ 4×7 `Board` 站位（现有 `OverlayPanel` 的棋盘）＋ 已激活羁绊行（图标 + 金色激活数 + 档位刻度，过滤规则沿用）。
   - **装备**：Item Priority —— `/comp/{id}/equips` 按 `sampleCount` 降序前 8：装备官方图标 + `×N` + 名字（小字），可按 type 过滤掉基础/纹章也可全列；Carry Units —— `isCarry/isSubCarry` 英雄卡片（头像 + 名字 + 其装备）。
   - **英雄**：上阵英雄（`isCarry` 先、再 `isCore`、其余）每行：头像 + 名字 + 星级（`starBreakdown`：1★/2★ 均排数字，仅两三个关键数字）+ 典型装备件数（`equipCountBreakdown` 或忽略）。只显示 `comp.heroes` 里的英雄。
   - **变阵**：`/comp/{id}/battle-builds` 按 `peopleNum` 分组，每组一张小卡：迷你站位（只画 `position+heroStarNum`，装备可无）+ `胜率 xx%` + `N 场`。`avgPlacement` 为 null 就不显示，不要写 "暂无"。
   - **条件**：`conditions` 里的海克斯（官方图标行）+ `placementDistribution` 名次分布条（现成 `DistributionBars` 可参考/复用）。两者都没有 → 这个 tab 不出现。
4. 加载 / 空 / 失败：沿用现有 spinner / 空态 / 「加载失败」短提示，不留大片空白。

## 4. 窗内选项条可点（`activate` 真机确认）

- 完整面板的 tab 要真能点（`View.onPress`）。现状 `activate:false` 收不到点击 → 方案：**完整面板样式窗口用 `activate: true`**（紧凑条保持 `activate:false` 纯展示）。切换样式时用 `WindowRef.set({...})` 同步窗口属性。
- 注意：`activate:true` 下热键呼出会把键盘焦点给悬浮窗（退出后焦点不回游戏）。这是可点交互的代价，接受；在 README/DESIGN 记一句。
- 若实现时发现 `activate:true` 仍收不到点击，或呼出抢焦点导致热键/隐藏异常：退路是 tab 高亮由主窗 OverlayPage 的「分区」`ToggleGroup` 驱动（同 `overlayStyle` 模式）+ 窗内 tab 只显示，真机结果写进回报。

## 5. 测试与验证

- `Overlay.test.tsx` 更新：旧断言按新布局调整；新增：切到完整面板出现顶栏统计（含登顶）、选项条、默认分区（速览）内容；点「装备」「变阵」「条件」切分区后各区块内容出现；空数据分区不出现对应 tab；宽度/高度按样式；高度变化后 clamp（用桩 `window` 状态验证位置被拉回）；拖动把手仍在两种样式里；紧凑条行为不变。全部过。
- 截图落 `tmp/overlay-r5-strip.png`、`overlay-r5-panel-quick.png`、`overlay-r5-panel-items.png`、`overlay-r5-panel-comps.png`、`overlay-r5-page.png`（OverlayPage 新布局），自己 Read 核对：信息密度像 Blitz、无越界、无大片空白、切换样式控制条不变。
- 合 main 后主控派真机验证（拖两种、点 tabs、呼出焦点、出屏 clamp、位置记忆）。
- 文档 README/DESIGN 同步（新布局、完整面板分区与数据来源、activate 结论）。
- 完成：`nsh check` 0 错、`nsh build` 过、Overlay.test.tsx 全过；只 add 你改的文件，commit 到 `lane/overlay-r5`（中文一句话），回报文件清单、关键实现、测试输出原文摘要、commit hash、留给真机的验证点。
