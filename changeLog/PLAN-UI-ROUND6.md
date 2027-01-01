# 金铲铲助手 · UI 第七轮（2027-01-01 凌晨）

三件事，两条 lane 并行（各自 git worktree + 分支，只改自己列的文件，不改 `nsh.json`，不新增代码注释，颜色只用 theme token，不新增运行时外链域名，不 push、不改 main）。

## lane A · 设置项：明暗主题切换

- 侧边栏「更多」分组新增「设置」入口（放「关于」之前），新页面 `desktop/src/pages/SettingsPage.tsx`，`App.tsx` 加路由。设置页只做一件事：外观 —— 三个选项「跟随系统 / 浅色 / 深色」单选（胶囊或分段控件，用 nsh-ui 组件），带一句说明。不要额外塞别的设置项。
- 切换立即生效并持久化：用 NSH 的 `setColorScheme`；参考 `E:\workspace\lol-dashboard\src\store.ts` 的写法（`Storage("appearance")` + 信号 + 启动时恢复 + `setColorScheme`）。不选的时候默认跟随系统（`nsh.json` 的 `appearance: "system"` 保持不动）。
- 存 `src/store.ts`；不要和其它页面的状态打架。
- 测试：新增 `desktop/settings.test.tsx`（进入设置页、切换浅/深色后断言界面颜色或 colorScheme、持久化恢复），不改已有测试除非必须。
- `desktop/README.md` / `DESIGN.md` 同步新增的设置页。

## lane B · 详情页返回按钮 + 激活档位官方档位美术

1. **返回按钮看不见**：`DetailHero.tsx` 左上角的返回按钮在深色 hero 上几乎看不见（`text-hero-foreground` 被 ghost 按钮的 muted 前景色压掉，截图见 `C:\Users\lr\AppData\Roaming\alma\attachments\f910ff3c0dcb8b9c\image.png` 右上那块圆形几乎空白的按钮）。改成在浅色/深色 hero 上都清晰可辨（例如给按钮一个可见的浅色圆底或 secondary 变体，箭头和底色对比明确），浅色 + 深色截图自查。
2. **激活档位每档图标**（截图 `C:\Users\lr\AppData\Roaming\alma\attachments\4e771aad9b105c2b\image.png`，K/DA 6 档）：现在每行左边是官方羁绊图（每档同一张，外面套自绘的档位色描边）+ 官方档位六边形 `assets/trait-tier-*.png`（阈值数字压在上面）。
   - 先实查官方有没有「每档专属」的羁绊/档位美术（官方 S20 traits 数据各字段、官方阵容工具 JS/CSS 里的图标路径、官方资料库站点、`game.gtimg.cn/images/lk/...` / `jkzlk` 等目录、Riot/TFT 官方素材）；每个候选 URL 必须 200 且肉眼确认是官方图。
   - 找到每档专属官方图 → 本地打包进 `desktop/assets/` 并用上（替换每档的羁绊图或档位徽章，按层级突出当前档）。
   - 找不到 → 每档就用官方档位六边形（`trait-tier-*.png`，字号随档位/尺寸放大到 36–40px 可读）作为该档主图标，删掉每行重复的同一张羁绊图，也删掉自绘的档位色环（羁绊大图只保留在顶部 hero）；同时给出搜索证据说明官方没有分档图标。行内保持：官方档位图（带阈值）+ 档位说明。
   - 羁绊图取 `icon_dark` 还是 `picture` 由现有 `traitTiers` 决定，不改数据结构。
- 测试：更新 `desktop/StatsDetail.test.tsx` 里相关的断言（如「棱彩档」label 计数）。
- 截图自查浅 / 深色：K/DA 6 档 + 音乐总监单档 + 装备/海克斯回归各一张，落 `desktop/tmp/round6/`（不提交）。
- `desktop/DESIGN.md` / `README.md` 同步说明。

## 公共硬规则（写进每个 lane 的 prompt）

- 所有项目代码一律不写注释（新增代码零注释；删旧注释不算错）。
- 改 UI 必须浅色 + 深色无头截图自查（`nsh test --target windows --headless`，严禁起可见窗口、严禁抢前台焦点，测完关进程）。
- 验证：`nsh check` 0 错 → `nsh build` → `nsh test --target windows --headless` 相关测试 + 全量通过（当前 58 个测试）。
- 只在各自分支 commit（中文 commit message，末尾空行 `Powered-by: Alma <https://alma.now>`），不 push、不改 main。
- 找文件优先 everything-search MCP，联网优先 magpie MCP（ai-search 等），不可用再退回命令行并说明。
- Git Bash；python 一律 `python -X utf8`，多行走 heredoc；不写 /tmp 路径；长输出落盘只回读摘要；不做前台 sleep 轮询；下载/克隆放 run_in_background。
