# PLAN-TOOLS-ROUND4 — 悬浮窗加「完整面板」样式 + 两种样式可拖动（2027-01-01）

用户 12:03 要求：
1. 把参考2（Blitz 全展开面板，`refs/overlay/blitz-comps-overlay.png`）也做进悬浮窗，**做成可选的设置项**。
2. 悬浮窗要能拖动：现有「紧凑条」与新加的「完整面板」**两种样式都要支持拖动**。
3. 主控写计划，子代理实现与测试。

全局硬规则（同前）：代码零注释；只用 nsh-ui + 现有 src/ui/* + theme-nsh.json token（不写死颜色字面量）；官方美术用数据 picture；文字极少（数字/名称这类短标签，不写说明段落）；不新增依赖；不改范围外文件；无头不抢前台。
测试硬禁令：只准 `nsh test Overlay.test.tsx --target windows --headless`；禁止全量 / screenshots.test.tsx / App.test.tsx / 别人测试。命令前 `export PATH="$LOCALAPPDATA/nsh/bin:$PATH"`、`export RUSTUP_TOOLCHAIN=1.97.1-x86_64-pc-windows-msvc"`。`nsh check` 0 错、`nsh build` 过。截图用例落 `tmp/` 自己 Read 看。

单条 lane：worktree `E:\workspace\golden-cc-wt-overlay4`（分支 `lane/overlay-r4`），负责 `src/components/overlay/*`、`src/overlay.ts`、`src/pages/OverlayPage.tsx`、`Overlay.test.tsx`、`OverlayHarness.tsx`、README/DESIGN 对应段落。不要动装备速查与其它页面。

---

## 1. 悬浮窗样式改成可选项（默认仍是紧凑条）

- `src/overlay.ts` 新增样式状态：`overlayStyle: "strip" | "panel"`（signal），持久化到 `Storage`（键如 `golden-cc.overlay-style`），启动读回；默认 `"strip"`。
- `OverlayPage` 控制面板加一个 `ToggleGroup`（2 项：紧凑条 / 完整面板，配合现有 ToggleGroup 写法），切换即时生效：预览与已打开的真实悬浮窗一起变；不写说明段落。
- 窗口尺寸按样式不同（宽都 520，高按内容走现有 `overlayContentHeight` / `applyOverlayHeight` 自适应；`OVERLAY_SIZE` 可保留为初始兜底）。切换样式时窗口高度要立刻跟随新内容（复用现有 onLayout 回报链路，别留旧高度）。

## 2. 完整面板（Blitz 式）内容

读 `E:\workspace\golden-cc\refs\overlay\blitz-comps-overlay.png`（大面板：顶栏 = 阵容名 + 一小排统计数字 + 英雄头像列；主体 = 棋盘站位 + 羁绊/装备信息）。数据全部用现有来源（`fetchCompRank` / `fetchCompDetail` / `favorites` / `loadOfficialSeason` / `boardUnitsFromComp` / `traitTiers`），先看 `CompDetail.tsx` 与 `dataj` 里 comp 有没有均排/前四率/登场率这类字段，有就放数字，没有就不放（不要硬编或写"暂无"）。

建议版式（自上而下，紧凑不堆字）：
- 顶栏：官方 logo 20 + 阵容名一行截断 + 翻页小圆点；可带 1–3 个统计小数字（若数据有）。
- 英雄行：上阵英雄头像（官方，带星级；沿用 `HeroPortrait` 与当前 42px 尺寸），每人下方装备官方小图标（≤3，12–14px）。
- 棋盘：4×7 `Board`（`interactive={false}`）+ 已激活羁绊行（官方图标 26 + 金色激活数 + 档位刻度；过滤规则与紧凑条一致：达不到档的不显示、单档门槛 1 的独有羁绊不显示）。
- 加载 / 空 / 详情失败：沿用现有 spinner / 空态 /「加载失败」短文案，别留大片空白。
- 两种样式共用同一套数据请求与 index/来源状态（切样式不重新拉数据、不跳套）。
- 复用现有子组件/样式体系，别复制一份并行逻辑；共用逻辑抽出来。

## 3. 两种样式都可拖动

已查到的 NSH 能力（`desktop/.nsh/types/nsh/types.d.ts` 的 `DesktopHostProps`、`desktop.d.ts` 的 `WindowAttributes`）：
- `desktop={{ windowDrag: true }}`：按在设了它的 View 上就能拖动窗口（像标题栏；默认双击会最大化）；说明里写「按住可拖动；带 press/touch handler 的子视图仍可点；最近的设了 windowDrag 的祖先生效」。
- `WindowAttributes` 有 `movable`（用户可移动）、`maximizable`、`minimizable`、`pointerEvents`（`auto|none|box-none`）。
- 之前真机实测过：当前悬浮窗（`focusable:false`、`activate:false`）收不到鼠标点击。所以要**真机确认拖动到底要什么前提**（可能要 `focusable:true` 或放开 `pointerEvents`，`activate` 尽量保持 false 不抢游戏焦点）；实现里把最终可行属性组合写清，并在 README/DESIGN 记一句结论。

要求：
- 顶栏（含整张卡片顶部区域）设 `desktop={{ windowDrag: true }}` 作为拖动把手；两种样式都要有；内部不再有按钮/可点元素（窗是纯展示）。别让文字选中/空白区点不动。
- 窗口属性：`movable: true`；`maximizable: false`、`minimizable: false`（浮窗不该被双击最大化）；`resizable: false` 保持；其余（floating、无边框、透明、taskbar:false、focusable/activate 按实测结果）保持或按实测调整。
- 记住位置：拖动结束（`WindowRef.on("boundsChange")` 或关闭时）把窗口 origin 存 `Storage`，下次打开恢复；恢复前按主屏 `visibleBounds` 做 clamp（窗不能跑出屏幕）。样式切换不重置已拖位置。
- 热键（Ctrl+Shift+O / Ctrl+Shift+I）行为不变。

## 4. 测试与验证

- `Overlay.test.tsx` 更新/新增：样式切换 ToggleGroup 生效并持久化；完整面板渲染（阵容名、英雄头像、棋盘、激活羁绊、数字）；两种样式下窗口预览尺寸与 `OVERLAY_SIZE`/内容高度一致；拖动把手（windowDrag）元素存在于两种样式里；原有用例全过。截图落 `tmp/overlay-r4-strip.png`、`tmp/overlay-r4-panel.png`（自己 Read 看：版式紧凑、无越界、无大片空白）。
- 合 main 后主控会派真机验证（`nsh run` + 热键 + 鼠标拖窗实测 + 位置记忆），你先把代码与无头测试做扎实。
- 文档：README / DESIGN 的悬浮窗段落同步（两种样式、拖动方式、位置记忆）。
- 完成：`nsh check` 0 错、`nsh build` 过、Overlay.test.tsx 全过；只 add 你改的文件，commit 到 `lane/overlay-r4`（中文一句话），回报文件清单、关键实现、测试输出原文摘要、commit hash。
