# 金铲铲助手 · UI 第六轮（2026-12-31 夜）资料库详情页重做

范围：资料库 → 装备 / 海克斯 / 羁绊 三个详情页（`StatsDetail.tsx` 及其依赖）。英雄详情与列表页不动。

目标：文字少、分段清楚、官方美术优先、不留大片空白；浅色与深色都要好看。不新增任何代码注释；颜色只用 theme token；不新增运行时外链域名。

## 1. 顶部封面带（替换现在 56px 图标 + 标题的白色 header）

- 新建组件（如 `desktop/src/components/DetailHero.tsx`），参考 `Home.tsx` 赛季 hero：圆角 `rounded-2xl`、`border-hero-border`、`bg-linear-to-br from-hero-from to-hero-to`，满宽放在内容区（`px-6 pt-4` 这一层，返回按钮仍在左上）。
- 左侧主视觉：官方图标 96px（羁绊用深色 `trait-tile` 方框），外面一圈品类色环：装备 `chart-4` / 海克斯 `chart-3` / 羁绊 `chart-2`。
- 标题 `text-2xl font-heading text-hero-foreground`；副信息做成小胶囊 chip（`bg-hero-accent/20 text-hero-accent`）：装备=类型（如「转职纹章」）、海克斯=「强化等级 3」、羁绊=激活档位（如「1 档」）。
- 右侧：
  - 羁绊：所属英雄头像行（`HeroPortrait` 48–56px，最多 8 个，超出换行），并把原来的「所属英雄」Panel 删掉；
  - 装备 / 海克斯：同图标放大半透明水印（约 220px、opacity ≈ 0.15）贴在右侧，避免空带。
- 返回按钮改在 hero 内左上，样式适配深色 hero 前景。

## 2. 描述分段 + 去掉官方重复串（数据层 `src/data/statInfo.ts`）

- 新增导出：
  - `splitSentences(text: string): string[]`：按 `。` / `；` / 换行 / 连续空格切句，去空，保留句末标点。
  - `equipDescriptionParts(entry)`、`hexDescriptionParts(entry)`：返回句子数组（装备 basicDesc 与 desc 去重后拼接）。
  - `traitDescriptionParts(entries): { lines: string[]; picks: string[] }`：正文句子 + 解析官方重复串（原始数据形如 `当前客串：当前客串：K/DA当前客串：五杀乐队…`，要把「当前客串：」后的不重复条目提取成 picks）。
- 旧函数（`traitDescription` / `equipDescription` / `hexDescription`）保留，其它页面还在引用。
- 详情页描述卡：每句一段（`text-sm leading-6`、段间距清晰），picks 渲染成一行小胶囊 chip；不再黏成一整段。

## 3. 指标合并去重

- 删掉「核心占比」Panel（与指标条的 前四率/登顶率/出场率 重复）。
- 指标条仍 5 项（平均排名 / 前四率 / 登顶率 / 出场率 / 样本），后三项数值下加一根细进度条：`src/ui/StatStrip.tsx` 增加可选 `meter` 字段（value + tone），其它页面不传行为不变。

## 4. 三种详情页布局（无数据不渲染面板）

- 装备：hero → 描述 → 指标条 → 两列（左：合成路径，仅当有配方；右：推荐英雄，仅当有英雄）→ 视频。
- 海克斯：hero → 描述 → 指标条 → 适用阶段 Panel 铺满整行（每个阶段一张小卡：阶段名 + 大前四率 + 细条 + 样本；单阶段也要有视觉不显空）→ 视频。
- 羁绊：hero（含所属英雄头像）→ 描述（含「当前客串」chips）→ 指标条 → 激活档位 Panel 铺满整行（每档 = 官方档位六边形 32–40px + `TraitTierBadge` 阈值 + 档位说明；单档且文案与主描述相同时不重复显示说明）→ 视频。
- 任意 Panel 无数据就整块不渲染，不出现「暂无推荐英雄」「暂无档位数据」空卡。

## 5. 视频区

- `VideoSection` 在加载完成、无错误、无视频时整块（含「视频讲解」标题）不渲染，删掉「暂无相关视频」空卡。加载骨架与错误重试保留。

## 6. 验证与交付

- `nsh check` 0 错 → `nsh build` → `nsh test --target windows --headless` 全量通过。
- 更新 / 新增 `desktop/StatsDetail.test.tsx`：描述拆句、当前客串 picks、无视频时不出现视频标题、不出现「核心占比」。
- 浅 / 深色截图自查放 `desktop/tmp/round5/`（不提交）；测试一律无头，不弹前台窗口，不抢焦点。
- 只在分支 commit，不 push、不改 main、不改 `nsh.json`。
