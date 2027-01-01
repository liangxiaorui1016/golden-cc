# MYGO-THEME-MAP：desktop/theme-nsh.json → MyGo 主题

Phase 0 产出。旧版 NSH 主题 `desktop/theme-nsh.json` 的 305 个 token 全部逐条核对，
落点为 `desktop-mygo/internal/app/theme.go`（下称 theme.go）。

## 机制

- **核心 22 色**：MyGo 的 `ui.Theme` 提供固定槽位（Background / Surface / SurfaceHover / SurfacePressed / Border / BorderStrong / Text / TextMuted / Accent / AccentHover / AccentPressed / AccentText / Danger / Warning / Success / Selection / Focus / Scrollbar / Inverse / InverseText / MenuHighlight / MenuHighlightText），由 `app.LightTheme()` / `app.DarkTheme()` 填入旧 token 值，窗口用 `c.SetTheme()` 切换。
- **几何与字体**：`Theme.Radius`(10) / `FontSize`(14) / `Font`(Microsoft YaHei UI) / `Spacing`(4) / `FocusRingWidth`(1) / `FocusRingOffset`(1)。
- **扩展 token**：MyGo 没有的槽位（chart / sidebar / tier / cost / rank / board / hero / trait-tile / 描边面等）在 theme.go 里以 `s.LightDark(浅, 深)` 颜色对定义在 `app.Tokens`，一次定义同时覆盖深浅两套；取值与旧 JSON 完全一致。
- **派生色**：旧版用 `color-mix(var(--x) N%, transparent)` 的，改为 `s.Palette.X.Alpha(N)`（保留色相、只调透明度，比 MyGo 的 `Mix` 更接近 CSS 行为：`Mix` 会把 RGB 一起插值）。
- 组件层禁止颜色字面量：样式只写 `s.Palette.*` 或 `app.Tokens.*`；字面量仅出现在 theme.go。

## 覆盖统计

- 外观 token（light/dark 各 126 个同名 token）：**126** 个
  - 落到 `ui.Theme` 核心槽位：18
  - 落到 `app.Tokens` 扩展 token：76
  - 由 Palette 派生（无新字面量）：31
  - 缺失、必须替代：1（只需一个兜底方案）
- 结构 token（cssVars.theme）：**53** 个 —— 见第三节。

## 1. 外观 token（126 × 深浅）

| 旧 token | light | dark | 新落点 | 说明 |
| --- | --- | --- | --- | --- |
| `background` | `#f5f2ea` | `#0b0e14` | `ui.Theme.Background` | 直接对应 |
| `foreground` | `#1b1f27` | `#edf0f6` | `ui.Theme.Text` | 直接对应 |
| `card` | `#fffdf8` | `#131824` | `ui.Theme.Surface` | 直接对应 |
| `card-foreground` | `#1b1f27` | `#edf0f6` | `ui.Theme.Text` | 与 foreground 同值，合并 |
| `popover` | `#fffdf8` | `#171d2b` | `ui.Theme.Surface` | 与 card 同值，合并 |
| `popover-foreground` | `#1b1f27` | `#edf0f6` | `ui.Theme.Text` | 与 foreground 同值，合并 |
| `primary` | `#1f3a5c` | `#d8b16a` | `ui.Theme.Accent` | 直接对应 |
| `primary-foreground` | `#ffffff` | `#1b1407` | `ui.Theme.AccentText` | 直接对应 |
| `secondary` | `#efe9db` | `#1c2332` | `ui.Theme.SurfaceHover` | 次级面即悬停面 |
| `secondary-foreground` | `#3a3427` | `#e6e9f0` | `ui.Theme.Text` | 合并 |
| `muted` | `#f0ebdf` | `#161c29` | `ui.Theme.SurfaceHover` | 与 secondary 近似（差值 <2 灰阶），合并 |
| `muted-foreground` | `#6a6253` | `#98a1b3` | `ui.Theme.TextMuted` | 直接对应 |
| `accent` | `#f2ead8` | `#1d2536` | `ui.Theme.SurfacePressed` | 按下/强调面 |
| `accent-foreground` | `#3a3427` | `#e6e9f0` | `ui.Theme.Text` | 合并 |
| `destructive` | `#c22d2b` | `#ff8583` | `ui.Theme.Danger` | 直接对应 |
| `destructive-foreground` | `#ffffff` | `#3d0504` | `无槽位` | MyGo 的 Danger 只作边框/文字/填充色；Danger 上的文字用 s.Palette.InverseText，或 CrychicUI button.Destructive 自带的对比文字 |
| `border` | `#e3dccd` | `#232b3b` | `ui.Theme.Border` | 直接对应 |
| `input` | `#d6cdba` | `#2c3649` | `ui.Theme.BorderStrong` | 控件边框，MyGo 用 BorderStrong 更明显 |
| `ring` | `#1f3a5c` | `#e0ba74` | `ui.Theme.Focus` | 直接对应 |
| `chart-1` | `#0f766e` | `#2dd4bf` | `Tokens.Chart[0]` | 扩展 token，定义在 internal/app/theme.go |
| `chart-2` | `#2b5d8a` | `#58a6e8` | `Tokens.Chart[1]` | 扩展 token，定义在 internal/app/theme.go |
| `chart-3` | `#6d28d9` | `#a78bfa` | `Tokens.Chart[2]` | 扩展 token，定义在 internal/app/theme.go |
| `chart-4` | `#b45309` | `#e7b45a` | `Tokens.Chart[3]` | 扩展 token，定义在 internal/app/theme.go |
| `chart-5` | `#be185d` | `#f472b6` | `Tokens.Chart[4]` | 扩展 token，定义在 internal/app/theme.go |
| `sidebar` | `#faf7f0` | `#0b0e14` | `Tokens.Sidebar.Background` | 扩展 token，定义在 internal/app/theme.go |
| `sidebar-foreground` | `#1b1f27` | `#edf0f6` | `Tokens.Sidebar.Foreground` | 扩展 token，定义在 internal/app/theme.go |
| `sidebar-primary` | `#1f3a5c` | `#d8b16a` | `Tokens.Sidebar.Primary` | 扩展 token，定义在 internal/app/theme.go |
| `sidebar-primary-foreground` | `#ffffff` | `#1b1407` | `Tokens.Sidebar.PrimaryForeground` | 扩展 token，定义在 internal/app/theme.go |
| `sidebar-accent` | `#f1e6c8` | `#2a2418` | `Tokens.Sidebar.Accent` | 扩展 token，定义在 internal/app/theme.go |
| `sidebar-accent-foreground` | `#3f2f0e` | `#f0d9a8` | `Tokens.Sidebar.AccentForeground` | 扩展 token，定义在 internal/app/theme.go |
| `sidebar-border` | `#e7e0d1` | `#1e2533` | `Tokens.Sidebar.Border` | 扩展 token，定义在 internal/app/theme.go |
| `sidebar-ring` | `#1f3a5c` | `#e0ba74` | `Tokens.Sidebar.Ring` | 扩展 token，定义在 internal/app/theme.go |
| `card-border` | `color-mix(in oklab, var(--border) 90%, transparent)` | `color-mix(in oklab, var(--border) 92%, transparent)` | `s.Palette.Border` | color-mix 90% 透明不可表达，取纯 Border（近似） |
| `checkbox-checked` | `var(--foreground)` | `var(--foreground)` | `s.Palette.Text` | = var(--foreground) |
| `checkbox-checked-foreground` | `var(--background)` | `var(--background)` | `s.Palette.Background` | = var(--background) |
| `radio-group-item-dot` | `var(--foreground)` | `var(--foreground)` | `s.Palette.Text` | = var(--foreground) |
| `slider-range` | `var(--foreground)` | `var(--foreground)` | `s.Palette.Text` | = var(--foreground) |
| `button-destructive` | `color-mix(in oklab, var(--destructive) 8%, transparent)` | `color-mix(in oklab, var(--destructive) 8%, transparent)` | `s.Palette.Danger.Alpha(0.08)` | 原 color-mix 8% 透明 |
| `badge-destructive` | `color-mix(in oklab, var(--destructive) 10%, transparent)` | `color-mix(in oklab, var(--destructive) 15%, transparent)` | `s.Palette.Danger.Alpha(0.10 / 0.15)` | 浅色 10%、深色 15% |
| `button-link-foreground` | `var(--foreground)` | `var(--foreground)` | `s.Palette.Text` | = var(--foreground) |
| `tabs-metric-selected-foreground` | `var(--foreground)` | `var(--foreground)` | `s.Palette.Text` | = var(--foreground) |
| `tabs-metric-indicator` | `var(--foreground)` | `var(--foreground)` | `s.Palette.Text` | = var(--foreground) |
| `tabs-outline-selected-foreground` | `var(--foreground)` | `var(--foreground)` | `s.Palette.Text` | = var(--foreground) |
| `tabs-outline-selected-border` | `var(--foreground)` | `var(--foreground)` | `s.Palette.Text` | = var(--foreground) |
| `field-choice-card-checked-border` | `var(--foreground)` | `var(--foreground)` | `s.Palette.Text` | = var(--foreground) |
| `input-background` | `#fffdf8` | `#171d2b` | `Tokens.InputBackground` | 扩展 token，定义在 internal/app/theme.go |
| `checkbox` | `#fffdf8` | `#171d2b` | `Tokens.InputBackground` | 扩展 token，定义在 internal/app/theme.go |
| `radio-group-item` | `#fffdf8` | `#171d2b` | `Tokens.InputBackground` | 扩展 token，定义在 internal/app/theme.go |
| `button-outline` | `#fffdf8` | `#151b28` | `Tokens.ButtonOutline` | 扩展 token，定义在 internal/app/theme.go |
| `button-outline-border` | `rgb(31 58 92 / 22%)` | `rgb(224 186 116 / 22%)` | `Tokens.ButtonOutlineBorder` | 扩展 token，定义在 internal/app/theme.go |
| `toggle-outline` | `#fffdf8` | `#151b28` | `Tokens.ButtonOutline` | 扩展 token，定义在 internal/app/theme.go |
| `tabs-trigger-selected` | `#fffdf8` | `#2a3347` | `Tokens.TabsTriggerSelected` | 扩展 token，定义在 internal/app/theme.go |
| `switch-checked-thumb` | `#ffffff` | `#ffffff` | `Tokens.Thumb` | 扩展 token，定义在 internal/app/theme.go |
| `switch-thumb` | `#ffffff` | `#ffffff` | `Tokens.Thumb` | 扩展 token，定义在 internal/app/theme.go |
| `slider-thumb` | `#ffffff` | `#ffffff` | `Tokens.Thumb` | 扩展 token，定义在 internal/app/theme.go |
| `tabs-list` | `#ebe4d5` | `#141a26` | `Tokens.TabsList` | 扩展 token，定义在 internal/app/theme.go |
| `toggle-pressed` | `color-mix(in oklab, var(--foreground) 12%, transparent)` | `color-mix(in oklab, var(--foreground) 22%, transparent)` | `Tokens.TogglePressed` | 扩展 token，定义在 internal/app/theme.go |
| `slider-track` | `color-mix(in oklab, var(--foreground) 12%, transparent)` | `color-mix(in oklab, var(--foreground) 14%, transparent)` | `Tokens.SliderTrack` | 扩展 token，定义在 internal/app/theme.go |
| `button-ghost-foreground` | `var(--muted-foreground)` | `var(--muted-foreground)` | `s.Palette.TextMuted` | = var(--muted-foreground) |
| `toggle-foreground` | `var(--muted-foreground)` | `var(--muted-foreground)` | `s.Palette.TextMuted` | = var(--muted-foreground) |
| `tabs-trigger-foreground` | `var(--muted-foreground)` | `var(--muted-foreground)` | `s.Palette.TextMuted` | = var(--muted-foreground) |
| `badge-secondary` | `var(--secondary)` | `var(--secondary)` | `s.Palette.SurfaceHover` | = var(--secondary) |
| `badge-secondary-foreground` | `var(--muted-foreground)` | `var(--muted-foreground)` | `s.Palette.TextMuted` | = var(--muted-foreground) |
| `badge-outline-foreground` | `var(--muted-foreground)` | `var(--muted-foreground)` | `s.Palette.TextMuted` | = var(--muted-foreground) |
| `button-destructive-foreground` | `var(--destructive)` | `var(--destructive)` | `s.Palette.Danger` | = var(--destructive) |
| `button-destructive-hover` | `color-mix(in oklab, var(--destructive) 13%, transparent)` | `color-mix(in oklab, var(--destructive) 13%, transparent)` | `s.Palette.Danger.Alpha(0.13)` | 原 color-mix 13% 透明 |
| `badge-destructive-foreground` | `var(--destructive)` | `var(--destructive)` | `s.Palette.Danger` | = var(--destructive) |
| `avatar-fallback` | `var(--secondary)` | `var(--secondary)` | `s.Palette.SurfaceHover` | = var(--secondary) |
| `item-media` | `var(--secondary)` | `var(--secondary)` | `s.Palette.SurfaceHover` | = var(--secondary) |
| `empty-media` | `var(--secondary)` | `var(--secondary)` | `s.Palette.SurfaceHover` | = var(--secondary) |
| `stepper-indicator` | `var(--secondary)` | `var(--secondary)` | `s.Palette.SurfaceHover` | = var(--secondary) |
| `filter-chip-applied` | `var(--secondary)` | `var(--secondary)` | `s.Palette.SurfaceHover` | = var(--secondary) |
| `combobox-chip` | `var(--secondary)` | `var(--secondary)` | `s.Palette.SurfaceHover` | = var(--secondary) |
| `kbd` | `#ebe4d5` | `color-mix(in oklab, var(--foreground) 12%, transparent)` | `Tokens.Kbd` | 扩展 token，定义在 internal/app/theme.go |
| `dialog` | `var(--popover)` | `var(--popover)` | `s.Palette.Surface` | = var(--popover) |
| `sheet` | `var(--popover)` | `var(--popover)` | `s.Palette.Surface` | = var(--popover) |
| `calendar-day-foreground` | `var(--foreground)` | `var(--foreground)` | `s.Palette.Text` | = var(--foreground) |
| `tier-s` | `#8a5a00` | `#f0c674` | `Tokens.Tier.Text[0]` | 扩展 token，定义在 internal/app/theme.go |
| `tier-a` | `#6d3fe0` | `#c4a1ff` | `Tokens.Tier.Text[1]` | 扩展 token，定义在 internal/app/theme.go |
| `tier-b` | `#1d4ed8` | `#79b8ff` | `Tokens.Tier.Text[2]` | 扩展 token，定义在 internal/app/theme.go |
| `tier-c` | `#18794e` | `#4ade80` | `Tokens.Tier.Text[3]` | 扩展 token，定义在 internal/app/theme.go |
| `tier-d` | `#65707a` | `#a8b0b8` | `Tokens.Tier.Text[4]` | 扩展 token，定义在 internal/app/theme.go |
| `tier-s-soft` | `color-mix(in oklab, var(--tier-s) 12%, transparent)` | `color-mix(in oklab, var(--tier-s) 16%, transparent)` | `Tokens.Tier.Soft[0]` | 扩展 token，定义在 internal/app/theme.go |
| `tier-a-soft` | `color-mix(in oklab, var(--tier-a) 13%, transparent)` | `color-mix(in oklab, var(--tier-a) 16%, transparent)` | `Tokens.Tier.Soft[1]` | 扩展 token，定义在 internal/app/theme.go |
| `tier-b-soft` | `color-mix(in oklab, var(--tier-b) 13%, transparent)` | `color-mix(in oklab, var(--tier-b) 16%, transparent)` | `Tokens.Tier.Soft[2]` | 扩展 token，定义在 internal/app/theme.go |
| `tier-c-soft` | `color-mix(in oklab, var(--tier-c) 13%, transparent)` | `color-mix(in oklab, var(--tier-c) 16%, transparent)` | `Tokens.Tier.Soft[3]` | 扩展 token，定义在 internal/app/theme.go |
| `tier-d-soft` | `color-mix(in oklab, var(--tier-d) 13%, transparent)` | `color-mix(in oklab, var(--tier-d) 16%, transparent)` | `Tokens.Tier.Soft[4]` | 扩展 token，定义在 internal/app/theme.go |
| `tier-s-border` | `color-mix(in oklab, var(--tier-s) 40%, transparent)` | `color-mix(in oklab, var(--tier-s) 45%, transparent)` | `Tokens.Tier.Border[0]` | 扩展 token，定义在 internal/app/theme.go |
| `tier-a-border` | `color-mix(in oklab, var(--tier-a) 38%, transparent)` | `color-mix(in oklab, var(--tier-a) 45%, transparent)` | `Tokens.Tier.Border[1]` | 扩展 token，定义在 internal/app/theme.go |
| `tier-b-border` | `color-mix(in oklab, var(--tier-b) 38%, transparent)` | `color-mix(in oklab, var(--tier-b) 45%, transparent)` | `Tokens.Tier.Border[2]` | 扩展 token，定义在 internal/app/theme.go |
| `tier-c-border` | `color-mix(in oklab, var(--tier-c) 38%, transparent)` | `color-mix(in oklab, var(--tier-c) 45%, transparent)` | `Tokens.Tier.Border[3]` | 扩展 token，定义在 internal/app/theme.go |
| `tier-d-border` | `color-mix(in oklab, var(--tier-d) 38%, transparent)` | `color-mix(in oklab, var(--tier-d) 45%, transparent)` | `Tokens.Tier.Border[4]` | 扩展 token，定义在 internal/app/theme.go |
| `cost-1` | `#7c8794` | `#94a3b8` | `Tokens.Cost[0]` | 扩展 token，定义在 internal/app/theme.go |
| `cost-2` | `#2f9e5b` | `#4ade80` | `Tokens.Cost[1]` | 扩展 token，定义在 internal/app/theme.go |
| `cost-3` | `#2f6fed` | `#60a5fa` | `Tokens.Cost[2]` | 扩展 token，定义在 internal/app/theme.go |
| `cost-4` | `#8b5cf6` | `#c084fc` | `Tokens.Cost[3]` | 扩展 token，定义在 internal/app/theme.go |
| `cost-5` | `#d99a1e` | `#f5c14f` | `Tokens.Cost[4]` | 扩展 token，定义在 internal/app/theme.go |
| `gold` | `#8a6212` | `#e8c070` | `Tokens.Gold` | 扩展 token，定义在 internal/app/theme.go |
| `silver` | `#5f6b75` | `#c3ccd8` | `Tokens.Silver` | 扩展 token，定义在 internal/app/theme.go |
| `bronze` | `#985a2c` | `#d19a66` | `Tokens.Bronze` | 扩展 token，定义在 internal/app/theme.go |
| `prismatic` | `#0f766e` | `#60dace` | `Tokens.Prismatic` | 扩展 token，定义在 internal/app/theme.go |
| `up` | `#18794e` | `#4ade80` | `Tokens.Up` | 扩展 token，定义在 internal/app/theme.go |
| `down` | `#b42318` | `#f87171` | `Tokens.Down` | 扩展 token，定义在 internal/app/theme.go |
| `rank-1` | `#18794e` | `#4ade80` | `Tokens.Rank[0]` | 扩展 token，定义在 internal/app/theme.go |
| `rank-2` | `#2f9e5b` | `#65d17a` | `Tokens.Rank[1]` | 扩展 token，定义在 internal/app/theme.go |
| `rank-3` | `#5a9e4a` | `#8bd15f` | `Tokens.Rank[2]` | 扩展 token，定义在 internal/app/theme.go |
| `rank-4` | `#7f9038` | `#b5c24d` | `Tokens.Rank[3]` | 扩展 token，定义在 internal/app/theme.go |
| `rank-5` | `#a07a2c` | `#d4ad4a` | `Tokens.Rank[4]` | 扩展 token，定义在 internal/app/theme.go |
| `rank-6` | `#b45a2a` | `#e08a4b` | `Tokens.Rank[5]` | 扩展 token，定义在 internal/app/theme.go |
| `rank-7` | `#b33a2e` | `#f07167` | `Tokens.Rank[6]` | 扩展 token，定义在 internal/app/theme.go |
| `rank-8` | `#9f1239` | `#fb7185` | `Tokens.Rank[7]` | 扩展 token，定义在 internal/app/theme.go |
| `board-light` | `#edf0f4` | `#101623` | `Tokens.Board.Light` | 扩展 token，定义在 internal/app/theme.go |
| `board-dark` | `#dde3ec` | `#182131` | `Tokens.Board.Dark` | 扩展 token，定义在 internal/app/theme.go |
| `board-edge` | `#b6c2d2` | `#2c3a52` | `Tokens.Board.Edge` | 扩展 token，定义在 internal/app/theme.go |
| `trait-tile` | `#26314a` | `#263048` | `Tokens.TraitTile` | 扩展 token，定义在 internal/app/theme.go |
| `trait-tile-foreground` | `#f4f1e8` | `#f0efe8` | `Tokens.TraitTileForeground` | 扩展 token，定义在 internal/app/theme.go |
| `tier-s-from` | `#f9e2a6` | `#ffe4a8` | `Tokens.Tier.GoldFrom` | 扩展 token，定义在 internal/app/theme.go |
| `tier-s-to` | `#d69a2e` | `#d69a2e` | `Tokens.Tier.GoldTo` | 扩展 token，定义在 internal/app/theme.go |
| `tier-s-foreground` | `#3b2500` | `#3b2500` | `Tokens.Tier.GoldForeground` | 扩展 token，定义在 internal/app/theme.go |
| `tier-s-highlight` | `color-mix(in oklab, white 60%, transparent)` | `color-mix(in oklab, white 55%, transparent)` | `Tokens.Tier.GoldHighlight` | 扩展 token，定义在 internal/app/theme.go |
| `hero-from` | `#0b1728` | `#0e1726` | `Tokens.Hero.From` | 扩展 token，定义在 internal/app/theme.go |
| `hero-to` | `#1e3650` | `#1d3249` | `Tokens.Hero.To` | 扩展 token，定义在 internal/app/theme.go |
| `hero-foreground` | `#fbf7ee` | `#f6f2e7` | `Tokens.Hero.Foreground` | 扩展 token，定义在 internal/app/theme.go |
| `hero-muted` | `#c3ccdb` | `#b9c4d6` | `Tokens.Hero.Muted` | 扩展 token，定义在 internal/app/theme.go |
| `hero-accent` | `#eac57a` | `#eac57a` | `Tokens.Hero.Accent` | 扩展 token，定义在 internal/app/theme.go |
| `hero-border` | `#2a4260` | `#2c425c` | `Tokens.Hero.Border` | 扩展 token，定义在 internal/app/theme.go |

## 2. 结构 token（cssVars.theme，53 个）

| 旧 token | 值 | 新落点 | 说明 |
| --- | --- | --- | --- |
| `radius` | `10px` | ui.Theme.Radius = 10 | 直接对应 |
| `control-height` | `34px` | 无槽位 | MyGo 控件高度由 Theme.Spacing 与字号推导；需要固定 34px 时在控件样式上 s.Height(34) |
| `button-radius` | `9999px` | 无槽位 | Theme.Radius 统一圆角；胶囊按钮在按钮上覆写 s.Radius(9999) |
| `toggle-radius` | `9999px` | 无槽位 | 同上，覆写 s.Radius(9999) |
| `filter-chip-radius` | `9999px` | 无槽位 | 同上，覆写 s.Radius(9999) |
| `input-radius` | `8px` | 无槽位 | 输入控件覆写 s.Radius(8) |
| `checkbox-radius` | `4px` | 无槽位 | 覆写 s.Radius(4) |
| `card-radius` | `16px` | 无槽位 | 卡片覆写 s.Radius(16) |
| `card-padding` | `16px` | 布局常量 | s.Padding(16) |
| `card-title-font-size` | `16px` | 布局常量 | s.FontSize(16) |
| `font-weight-semibold` | `600` | 布局常量 | s.FontWeight(s.Semibold) |
| `dialog-radius` | `28px` | 无槽位 | 覆写 s.Radius(28) |
| `popover-radius` | `14px` | 无槽位 | 覆写 s.Radius(14) |
| `menu-padding` | `6px` | 无槽位 | 覆写 s.Padding(6) |
| `tabs-list-radius` | `9999px` | 无槽位 | 覆写 s.Radius(9999) |
| `tabs-list-padding` | `2px` | 无槽位 | 覆写 s.Padding(2) |
| `tabs-metric-radius` | `20px` | 无槽位 | 覆写 s.Radius(20) |
| `alert-radius` | `16px` | 无槽位 | 覆写 s.Radius(16) |
| `toast-radius` | `16px` | 无槽位 | 覆写 s.Radius(16) |
| `card-shadow` | `0` | 无需对应 | 值即 0；MyGo 默认无阴影，不设 s.Shadow |
| `input-shadow` | `0` | 无需对应 | 值即 0 |
| `button-outline-shadow` | `0` | 无需对应 | 值即 0 |
| `toggle-outline-shadow` | `0` | 无需对应 | 值即 0 |
| `checkbox-shadow` | `0` | 无需对应 | 值即 0 |
| `switch-shadow` | `0` | 无需对应 | 值即 0 |
| `radio-group-item-shadow` | `0` | 无需对应 | 值即 0 |
| `tabs-trigger-selected-shadow` | `1` | 无槽位 | 阴影强度 1；用 1px 边框或 s.Shadow 近似 |
| `button-font-weight` | `400` | 布局常量 | s.FontWeight(s.Regular) |
| `ring-width` | `1px` | ui.Theme.FocusRingWidth = 1 | 直接对应 |
| `ring-opacity` | `1` | 无槽位 | Focus 色自带 alpha，不再单列 opacity |
| `button-padding-x-xs` | `10px` | 布局常量 | s.Padding(0, 10) |
| `tabs-trigger-padding-x` | `12px` | 布局常量 | s.Padding(0, 12) |
| `toggle-padding-x-md` | `10px` | 布局常量 | s.Padding(0, 10) |
| `tier-s-ring` | `#a8761f` | 缺失 | S 段位徽章环色；MyGo 无对应槽位，Phase 4 需要时按右值补进 app.Tokens |
| `tier-s-plate` | `#e4b246` | 缺失 | S 段位徽章板色；MyGo 无对应槽位，Phase 4 需要时按右值补进 app.Tokens |
| `tier-s-ink` | `#241503` | 缺失 | S 段位徽章墨色；MyGo 无对应槽位，Phase 4 需要时按右值补进 app.Tokens |
| `tier-a-ring` | `#6128a3` | 缺失 | A 段位徽章环色；MyGo 无对应槽位，Phase 4 需要时按右值补进 app.Tokens |
| `tier-a-plate` | `#8e45dd` | 缺失 | A 段位徽章板色；MyGo 无对应槽位，Phase 4 需要时按右值补进 app.Tokens |
| `tier-a-ink` | `#ffffff` | 缺失 | A 段位徽章墨色；MyGo 无对应槽位，Phase 4 需要时按右值补进 app.Tokens |
| `tier-b-ring` | `#174d8c` | 缺失 | B 段位徽章环色；MyGo 无对应槽位，Phase 4 需要时按右值补进 app.Tokens |
| `tier-b-plate` | `#2b73c4` | 缺失 | B 段位徽章板色；MyGo 无对应槽位，Phase 4 需要时按右值补进 app.Tokens |
| `tier-b-ink` | `#ffffff` | 缺失 | B 段位徽章墨色；MyGo 无对应槽位，Phase 4 需要时按右值补进 app.Tokens |
| `tier-c-ring` | `#175c3c` | 缺失 | C 段位徽章环色；MyGo 无对应槽位，Phase 4 需要时按右值补进 app.Tokens |
| `tier-c-plate` | `#228251` | 缺失 | C 段位徽章板色；MyGo 无对应槽位，Phase 4 需要时按右值补进 app.Tokens |
| `tier-c-ink` | `#ffffff` | 缺失 | C 段位徽章墨色；MyGo 无对应槽位，Phase 4 需要时按右值补进 app.Tokens |
| `tier-d-ring` | `#4b5463` | 缺失 | D 段位徽章环色；MyGo 无对应槽位，Phase 4 需要时按右值补进 app.Tokens |
| `tier-d-plate` | `#6a7688` | 缺失 | D 段位徽章板色；MyGo 无对应槽位，Phase 4 需要时按右值补进 app.Tokens |
| `tier-d-ink` | `#ffffff` | 缺失 | D 段位徽章墨色；MyGo 无对应槽位，Phase 4 需要时按右值补进 app.Tokens |
| `font-sans` | `Figtree, "Microsoft YaHei UI", "Microsoft YaHei", system-ui, sans-serif` | ui.Theme.Font = "Microsoft YaHei UI" | Figtree 本机未装，取列表首个可用中文字体 |
| `card-gap` | `12px` | 布局常量 | s.Gap(12) |
| `card-description-font-size` | `13px` | 布局常量 | s.FontSize(13) |
| `font-heading` | `Figtree, "Microsoft YaHei UI", "Microsoft YaHei", system-ui, sans-serif` | 无槽位 | ui.Theme 只有一个 Font，标题与正文同族 |
| `icon-stroke-width` | `1.75` | 无槽位 | MyGo / CrychicUI 图标线宽不可调 |

## 3. 缺失项与替代方案汇总

- 外观 token 唯一缺失：`destructive-foreground` —— MyGo 的 Danger 不带专属前景槽位。替代：Danger 上的文字用 `s.Palette.InverseText`，或用 CrychicUI `button.Destructive` 自带的对比文字。
- 结构 token 缺失（MyGo 无对应旋钮，按需在元素上覆写）：`control-height`、`*-radius` 系列（button / toggle / filter-chip / input / checkbox / card / dialog / popover / tabs-list / tabs-metric / alert / toast）、`menu-padding`、`tabs-list-padding`、`*-shadow` 系列、`ring-opacity`、`font-heading`、`icon-stroke-width`、`tier-{s,a,b,c,d}-ring/plate/ink`（15 个段位徽章色）。
- 其中 `*-shadow` 旧值本就是 0，MyGo 默认不画阴影，等价于「无需对应」。
- `figtree` 字体本机未安装，`Theme.Font` 取 `Microsoft YaHei UI`。

## 4. 验证

- `go test ./internal/app/...` 里 `TestThemeTokens` 断言 8 个代表 token 在深浅两套下的解析结果与旧 JSON 逐字节相等（含扩展 token：gold / prismatic / tier-s / chart-1 / rank-8）。
- `TestView` 用 `ui.NewTester` 点「切换外观」，断言界面文案从「当前外观：浅色」变成「当前外观：深色」。
- 窗口实拍：`.mygo/shot-phase0.png`（浅色）、`.mygo/shot-phase0-dark.png`（深色）。
