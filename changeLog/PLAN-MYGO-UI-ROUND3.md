# PLAN-MYGO-UI-ROUND3：头像铺满六边形 / 悬浮卡上方 / 数据检索页 / 列表间距 / 登录页 / 收藏按钮

来源：2027-01-02 10:10 主人四张截图 + 遗留项。对照基准：`desktop/`（旧 NSH 版）。

## 1 英雄头像没铺满六边形（影响所有界面）

旧版 `desktop/src/components/HeroPortrait.tsx`：内层是 hex clip 容器（`clipPath: HEX_CLIP`）加 `overflow-hidden`，`<Image class="h-full w-full">` 直接铺满整个内六边形（缺图才显示首字）。

新版 `desktop-mygo/internal/ui/components/hero_portrait.go`：内层六边形里又嵌了一个 `art()` 方块（`face = inner*0.72`、圆角），于是头像成了小方块、四周留白。

修法：内层六边形区域里，把 `netimage.Load(url)` 的图（`ui.ImageSource`）用 `hexPath` + `ui.Painter.ClipPath`（mygo `ui/mask.go`）裁成六边形并 `Cover` 铺满（`Painter.Image`，`ui/image.go`）。缺图回退首字；星级圆点 / 装备角标逻辑保留。

## 2 悬浮卡改到「上方」

主人原话：悬浮卡「应该在右上或左上，不是右边和左边」。上一轮改成了右侧/左侧（按旧版 EntityHover placement=right / hex left）。现统一为 **SideTop**（`ui.SideTop`），`Align` 保持 `s.Start`（或按位置自动翻面由 `ui.PreviewCardBase` 负责）。
- `components/hover_card.go` 默认 Side 改 `ui.SideTop`。
- 各调用点里显式写的 Side 去掉或改 Top：`components/entity_hover.go`、`pages/ai_skills.go`、`components/equip_quick.go`、`pages/stats.go`（`statsIdentity`）、`pages/official_lineup_detail.go`（hex chip）。
- 悬浮卡补阴影（上一轮遗留）：阴影颜色走 token（可在 `internal/app/theme.go` 加 shadow 颜色 token），不写字面量。

## 3 数据检索页对齐旧版（desktop/src/pages/Explorer.tsx）

对照发现：
- 输入框缺 placeholder：旧版 Combobox `placeholder="选择英雄（可多选）…"`（英雄/装备/羁绊/海克斯各一句，`desktop/src/pages/Explorer.tsx:46-49`）；新版 `input.MultiCombo(...)` 没显示占位文字。要查明 CrychicUI `input.MultiCombo` 能否给 placeholder（读库源码 `choice/`、`input/`），不能就换可用的组件或自绘占位。
- 空态 Panel 缺图标块：旧版 `size-11 rounded-2xl bg-background` 里放 `search` 图标（size md），再加「从手牌开始反查」+ 说明；新版只有两行字。
- 其余间距/字号/按钮（开始检索 size sm + icon search）逐项对照旧版 `Explorer.tsx`（Scroll `gap-4 px-6 pb-6`、Panel `gap-3 p-4`、输入列 `min-w-[220px] gap-1.5`、输入 height sm、按钮行 gap-2、空态 Panel `px-6 py-8 gap-2` 等）。

## 4 所有「搜索栏 + 列表」页面间距过大

主人截图：装备页搜索条和下面表格之间空了一大段；「所有有关的界面都这样」。
- 旧版 `desktop/src/pages/StatsPage.tsx`：搜索行包在 `<View class="px-6 pb-4">`（面板 p-3），列表 `contentClass="px-2 pb-2"`。
- 新版 `pages/stats.go`：toolbar 行 `Padding(0,24,16,24)`、列表 `Padding(0,24,24,24)`——量出实际渲染间距，和旧版对齐（用 headless 测试量 frame 或逐项对 class）。
- 同样排查其它带搜索/筛选条的列表页：`news_list.go`、`changes.go`、`official_lineups.go`、`comp_list.go`、`equip_quick.go` 等，凡有「筛选条与内容之间空隙偏大」的按旧版对应对齐。

## 5 登录页（profile.go）歪

截图：登录卡片里「微信扫码登录」按钮靠左，卡片内不居中，整体看着歪。
旧版 `ProfilePage.tsx` LoginCard：`Panel class="w-[420px] items-center gap-4 p-6"`，内部列 `items-center gap-2`，按钮在 items-center 的 Panel 里自然也居中。
修：`profileLoginView` / `profileLoginBody` 让卡内所有内容水平居中（按钮、二维码、提示、错误文案），与旧版逐项对照（padding 24 gap 16、icon 盒 48 圆角 16、标题 16 semibold、说明 14 muted 居中、按钮尺寸）。

## 6 官方阵容详情页补「收藏」按钮（上轮遗留）

旧版 `OfficialLineupDetail.tsx` 头部有 `Button variant="outline" size="sm"`：
- 未收藏：icon plus +「收藏」+ accessibilityLabel「收藏阵容」
- 已收藏：icon check +「已收藏」+ accessibilityLabel「取消收藏阵容」
- 点击 → `toggleFavoriteOfficial({lineupId, name})` 并 toast「已收藏阵容」/「已取消收藏」。
新版 `official_lineup_detail.go` 头部只有复制阵容码按钮。用 app 层已有收藏能力（`FavoriteStore` / `ContainsOfficial` / `ToggleOfficial`，参考其它页面用法）补上。

## 约束

- 零注释；颜色只用 `s.Palette.*` / `app.Tokens.*`（新 token 定义在 `internal/app/theme.go`）；不新增依赖。
- 只改 `E:\workspace\golden-cc-mygo`（分支 mygo），不 commit、不切分支、不碰 `E:\workspace\golden-cc`。
- 验证只跑无头测试（`go vet ./...`、按包 `go test`）；全量 `go test ./... -p 1`（默认并行有已知 flake `TestOfficialLineupDetailStagesAndCopy`）。不要自己起 dev 窗口。
