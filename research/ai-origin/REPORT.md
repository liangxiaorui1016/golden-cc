# 两个金铲铲相关 GitHub 仓库的 AI 生成来源调查报告

- 调查时间：2026-12-30（Asia/Shanghai）
- 调查对象：`mikey0253z-spec/jcc-helper`、`TeamBreakerr/jcc-mcp`
- 旁证：`Nekodake/TFT_Decision_Engine`
- 方法：`gh api` 读取仓库/用户/完整提交列表；完整克隆后检查 `git log`、`git show`、全部文本文件与历史删除文件；对共享关键词做跨仓库扫描。未改动任何被调查仓库。
- 所有时间除特别注明外均为 UTC；仓库文档中出现的 CST 为 UTC+8。

## 评级口径（先说明）

| 等级 | 含义 |
|---|---|
| **已证实** | 有直接、可复核的证据证明 AI 工具实际参与或“接管”了开发（AI 共同作者、AI 会话交接文档等）；**不等于 100% 代码都由 AI 生成** |
| **高置信** | 无直接署名，但多项独立间接证据（规模、速度、文档形态、提交方式）共同指向 AI 主导 |
| **存疑** | 只有风格、速度等弱信号 |
| **未发现** | 没有证据 |

**“100% AI 做的”在公开信息层面不可证。** 没有逐行作者归属，也没有模型生成占比；两套材料反而都留下了人类提出需求、验收反馈、真机测试、部署发布的记录。下文严格区分“AI 参与/接管”与“AI 生成占比”。

## 0. 结论先行

| 仓库 | 评级（AI 参与） | AI 生成占比判断 | 最可能工具/模型 | 一句话依据 |
|---|---|---|---|---|
| **jcc-helper** | **已证实：ChatGPT 接管** | **AI 主导：高置信**；100% 未验证 | **ChatGPT（OpenAI）**；具体型号/agent 未知 | 被删除的《交接文档.md》写着“用户在 ChatGPT 接管后明确提出…”“新会话建议开场”“不要自动 commit/push” |
| **jcc-mcp** | **已证实：Claude 共同作者 + Codex 初始提交** | **AI 主导：已证实**；100% 未验证 | **Claude Code（Opus 5.5/5.6）+ Codex**；**T3 Code** 作为会话控制面 | 3/4 提交带 `Co-Authored-By: Claude Opus 5.5/5.6 <noreply@anthropic.com>`；初始提交作者/committer 为 `Codex <codex@localhost>` |
| **TFT_Decision_Engine**（旁证） | **已证实使用 Google Antigravity（Gemini 系 AI IDE）** | AI 全量生成：未发现、不可证 | **Antigravity / Gemini**（至少用于开发或验证流程） | 测试里硬编码 `.gemini/antigravity/brain/.../scratch/...` 路径与窗口标题 `TFT_Decision_Engine - Antigravity` |

**六个要点：**

1. 两个目标仓库都不是“未发现 AI 迹象”的人类手写仓库。`jcc-helper` 有内部文档明说 ChatGPT 接管；`jcc-mcp` 有提交级 Claude/Codex 署名。
2. `jcc-mcp` 的直接证据最硬：**4 个提交中有 3 个由 Claude 共同署名**，初始提交由 Codex 署名；README 还三处提到 T3 Code 会话。
3. `jcc-helper` 的直接证据藏得更深：AI 痕迹在**已被删除、但仍在 git 历史里的交接文档**中；当前公开树只剩 Next.js 自动生成的 `AGENTS.md`，所以只看 HEAD 容易漏掉。
4. 两个仓库**不是同一人/同一流水线**：作者邮箱、GitHub 账号、AI 工具、提交语言/风格、项目结构全都不同；只在题材（金铲铲）和建仓时间（相隔约 18 小时）上重合。没有发现互相引用或共同代码。
5. `jcc-helper` 另有“DeepSeek”线索，但**只出现在本地目录名** `E:\Deepseek\api\金铲铲助手`，没有 DeepSeek 署名或生成标记；不能据此认定 DeepSeek 参与。若一定要选一个工具，**ChatGPT 才有文档直接支持**。
6. TFT 的“MIT + NO CLAUDE”许可证是针对 Anthropic 的授权排除条款，**不是“没有用 AI”的证明**；它自己的测试目录反而带着 Gemini/Antigravity 的路径。

---

## 1. 仓库元数据与账号

### 1.1 三个仓库的元数据（GitHub API，2026-12-30 读取）

| 字段 | jcc-helper | jcc-mcp | TFT_Decision_Engine（旁证） |
|---|---|---|---|
| 全名 | `mikey0253z-spec/jcc-helper` | `TeamBreakerr/jcc-mcp` | `Nekodake/TFT_Decision_Engine` |
| 描述 | 金铲铲助手 | 金铲铲 / 云顶之弈国服只读 MCP：公开资料、DataJ 统计、掌盟战绩与单局复盘、TFT Fight Lab 导出、AstrBot 群聊接入 | 面向云顶之弈/金铲铲 PC 的纯本地 2D 视觉决策助手 |
| 创建 | 2026-12-17 09:29:17Z | 2026-12-18 03:13:15Z | 2026-12-20 01:09:02Z |
| 最后 push | 2026-12-18 09:05:33Z | 2026-12-27 14:02:16Z | 2026-12-30 06:32:20Z |
| star / fork | 0 / 0 | 0 / 0 | 79 / 9 |
| license | `null` | `null` | `Other`（SPDX `NOASSERTION`），自定义 MITNC-1.0 |
| default branch | `main` | **`jcc-mcp`**（非 main/master） | `main` |
| 语言（API） | TypeScript（另有 CSS/Java/PLpgSQL/Shell/PowerShell） | JavaScript（另有 Python/Shell） | Python（另有 Batchfile） |
| 是否 fork | 否 | 否 | 否 |
| 分支 / tag / release | 1 个分支；0 tag；0 release | 1 个分支；0 tag；0 release | 52 tag；35 release |
| 作者账号创建 | `mikey0253z-spec`：2026-10-02，4 个公开仓库，0 followers | `TeamBreakerr`：2018-09-10，35 个公开仓库，10 followers | `Nekodake`：2024-08-28，4 个公开仓库，2 followers |

补充：

- `mikey0253z-spec`：无姓名/简介/公司；4 个仓库中 2 个 fork（`CloudFlare-ImgBed`、`2077`），自建仓库除 `jcc-helper` 外只有 `xiaochuan-homepage`（2026-11-06 创建、次日前推完，54 个文件，1 star）。属**较新的低活跃账号**。
- `TeamBreakerr`：2018 年老账号，名称 `TeamBreaker`；有 388 star 的 `douyin-chat-export`、31 star 的 `gopeed-extension-pikpak` 等，属长期活跃开发者。
- `Nekodake`：名称 `Zixuan Jin`，公司 `Northeastern University`；TFT 是 2026-12-20 建的新仓库（截至调查时仅 11 天，已有 79 star）。
- `jcc-helper` 的 license 与 README 没有版权/开源许可；`jcc-mcp` 同样没有 license。
- `jcc-helper` 的 owner 账号和提交作者账号**不是同一个 GitHub 账号**：仓库属于 `mikey0253z-spec`，但 GitHub 把 21 条提交都归到 `135800hh`（作者名 `hs223`、邮箱 `1431858378@qq.com`）。同一邮箱在 `xiaochuan-homepage` 的提交作者显示为 `Xiao Chuan`，说明这两个账号/身份大概率对应同一个人，只是发布账号与 git 提交邮箱不同。
- `135800hh`：2025-11-09 创建，公开资料名 `1123`，1 个公开仓库 `hs`（无内容、0 star）。不是明显的机器人账号，但也几乎没有可交叉验证的活动。
- `jcc-mcp` 的 4 条提交全部**没有关联到 GitHub 账号**（API 的 `author` 字段为 `null`）：3 条作者/committer 为 `TeamBreaker <teambreaker@Mac-mini.local>`，1 条为 `Codex <codex@localhost>`；contributors API 返回空列表。提交来自本机 git 身份，而非 GitHub 账号。

### 1.2 作者其他仓库的相似性（用于判断“流水线”）

| 账号 | 仓库 | 关键事实 |
|---|---|---|
| `mikey0253z-spec` | `xiaochuan-homepage` | 4 条提交（`init` + `docs: rewrite README` + 2 次修整），全部在约 16 小时内；作者 `Xiao Chuan <1431858378@qq.com>`（与 jcc-helper 同一邮箱）；54 个文件；README 321 行；没有 AI 署名或 AI 配置文件。与 jcc-helper 的共同点是“完整成品一次性入库 + 详细 README”的交付方式，**没有直接 AI 证据**。 |
| `TeamBreakerr` | `loweve` | 83 条提交中 **79 条**带 `Co-Authored-By: Claude`（多为 Opus 5.5/5.6）。作者名为 `TeamBreakerr`/`TeamBreaker`。 |
| `TeamBreakerr` | `douyin-chat-export` | 取得 142 条提交，其中 **48 条**带 `Co-Authored-By: Claude`（4.6/5.5/5.6）；`teambreaker@Mac-mini.local` 这个本机身份在该仓库也出现 10 次。 |
| `TeamBreakerr` | `astrbot_plugin_draw_and_guess` | 12 条提交没有 Claude 署名，但提交信息里有 `Address second-round AI review feedback` 等，显示其流程中至少在“AI review”环节使用过 AI。 |

这说明 TeamBreakerr 长期使用 Claude Code；jcc-mcp 的 Claude 署名不是偶发，而是**既有工作流的一部分**。

---

## 2. `mikey0253z-spec/jcc-helper`

### 2.1 提交历史（全量 21 条）

所有 21 条的 author 与 committer 都是 **`hs223 <1431858378@qq.com>`**（GitHub 归属登录名 `135800hh`，不是仓库 owner），无 bot，无 AI 共同作者。下表按时间正序列出。

| # | SHA（前 10） | UTC 时间 | message 首行 |
|---|---|---|---|
| 1 | `215f2097cf` | 2026-12-17 09:30:22 | chore: baseline before first deploy |
| 2 | `df458a44fd` | 2026-12-17 10:55:50 | fix: mark tests as CommonJS for Node 24.24 |
| 3 | `bb00b2fb54` | 2026-12-17 10:57:14 | test: compare official data with sync report instead of pinned snapshot |
| 4 | `ec7c0a430b` | 2026-12-17 11:23:17 | docs: add production deployment guide and one-click deploy scripts |
| 5 | `c8dfb42977` | 2026-12-17 11:27:08 | fix(deploy): run npm commands from the app directory |
| 6 | `9c91438b7d` | 2026-12-17 11:48:15 | feat: add 20-minute official data change watcher |
| 7 | `1bf4ae677c` | 2026-12-17 11:59:53 | chore: clean internal docs from repository and rewrite README |
| 8 | `4eebafd706` | 2026-12-17 12:03:49 | feat: gate official data refresh by admin account or internal token |
| 9 | `225934eeae` | 2026-12-17 12:30:29 | feat: add Android WebView app and direct APK download |
| 10 | `59895bf19c` | 2026-12-17 12:40:09 | docs: note Android minimum version and build mirror |
| 11 | `62b10b9ed9` | 2026-12-17 13:08:07 | feat(android): add in-app update check and publish v1.0.1 |
| 12 | `ea9048c76a` | 2026-12-17 13:11:19 | fix(android): allow update check retry after install permission flow |
| 13 | `9ce027917a` | 2026-12-17 13:38:39 | feat(android): add splash, settings, back-to-top and app-only hero tips |
| 14 | `80158626ae` | 2026-12-17 13:44:21 | feat(android): check for updates immediately on cold start |
| 15 | `5895835a56` | 2026-12-17 14:24:15 | feat(android): add app-only modern theme and restyle dialogs |
| 16 | `307073dc39` | 2026-12-17 15:41:20 | feat(web): in-place login modal, email avatars, and home app banner |
| 17 | `17bf03130f` | 2026-12-17 15:47:24 | refactor(web): move app download entry into navigation bar |
| 18 | `3219929bde` | 2026-12-17 17:18:04 | feat(web): rebuild profile center and account settings |
| 19 | `f7fb9112bd` | 2026-12-17 17:59:23 | feat(web): redesign hot lineup codes page |
| 20 | `544bfb9624` | 2026-12-18 06:31:49 | feat(web): rebuild personal center pages and fix iPad touch navigation |
| 21 | `605ad488cf` | 2026-12-18 09:05:06 | fix(web): copy official zhangmeng lineup codes |

补充：

- 只有 `3219929bde` 有正文：`Independent /me profile center with hero banner, stats, recent favorites, battle plans, plan-mode recommendation entry, favorites tab URLs, sectioned account dialog, and profile verification scripts.` 其余只有首行。
- 21 条全部集中在 **23 小时 35 分**内（首条 2026-12-17 09:30:22Z，末条 2026-12-18 09:05:06Z）；其中 19 条发生在 UTC 12-17，2 条在 UTC 12-18。
- 仓库创建于 09:29:17Z，**第一条提交发生在 65 秒后**；首条 `215f2097cf` 一次性提交 **177 个文件、+57,457 行**（`chore: baseline before first deploy`）。
- 后续单提交规模很大（按 `git log --numstat`）：`544bfb9624` +6,370/-559 行（20 文件）；`3219929bde` +3,678/-458（19 文件）；`f7fb9112bd` +3,405/-208（12 文件）；`5895835a56` +1,482/-96（12 文件）。`1bf4ae677c` 删除 3,040 行/8 个文件（含 5 篇内部文档，见 2.3）。
- 没有 `github-actions[bot]` 提交，没有机器人 PR merge；GitHub API 的 contributors 只有 `135800hh`（21 次）。

### 2.2 AI 指令/配置文件与删除痕迹

**当前 HEAD 只有 `AGENTS.md` 这一个“AI 配置”文件，而且它是 Next.js 自动生成的，不是作者手写指令：**

```
<!-- BEGIN:nextjs-agent-rules -->
## This is NOT the Next.js you know
...
This block is written and re-added by `next dev` — verify at `node_modules/next/dist/server/lib/generate-agent-files.js`.
...
<!-- END:nextjs-agent-rules -->
```

- 位置：[AGENTS.md L1-L17](https://github.com/mikey0253z-spec/jcc-helper/blob/main/AGENTS.md#L1-L17)
- 仓库无 `CLAUDE.md`、`.cursorrules`、`.cursor/`、`.windsurfrules`、`.github/copilot-instructions.md`、`.gemini/`、`.claude/`、`opencode.json`（历史全路径扫描也没有）。
- 因此 `AGENTS.md` 的存在**不能**当作“作者主动使用了 AI”的证据，它是 Next.js 16 agent rules 的自动产物。

**真正的直接证据在已删除、但仍在 git 历史里的 5 篇内部文档：**

清理提交为 [`1bf4ae677c`](https://github.com/mikey0253z-spec/jcc-helper/commit/1bf4ae677c)（2026-12-17 11:59:53Z），message 是 `chore: clean internal docs from repository and rewrite README`。`git show --name-status` 显示：

```
M  .gitignore
M  README.md
M  scripts/deploy.ps1
D  交接文档.md
D  图鉴页面对照审计.md
D  对标站点页面样式与交互清单.md
D  整站对照审计-2026-12-16.md
D  金铲铲助手-竞品拆解与完整实现方案.md
```

同一提交还给 `.gitignore` 追加了：

```
# 内部资料（保留本地，不提交 GitHub）
交接文档.md
整站对照审计-2026-12-16.md
图鉴页面对照审计.md
对标站点页面样式与交互清单.md
金铲铲助手-竞品拆解与完整实现方案.md
```

[`.gitignore` L32-L37](https://github.com/mikey0253z-spec/jcc-helper/blob/main/.gitignore#L32-L37)。5 篇内部文档共 **2,915 行**；`交接文档.md` 是 762 行/48,982 字符，`竞品拆解与完整实现方案.md` 是 818 行/35,973 字符，另有 650 行样式交互清单、483 行整站审计、202 行图鉴审计。相关截图/自动化脚本不在仓库，放在被 `.gitignore` 忽略的 `research/` 中。

这 5 篇文档在删除前的版本保存在父提交 **`9c91438b7d`** 中（也是 `1bf4ae677c^`）。以下是关键原文，均可在 [交接文档.md @ 9c91438b7d](https://github.com/mikey0253z-spec/jcc-helper/blob/9c91438b7d/%E4%BA%A4%E6%8E%A5%E6%96%87%E6%A1%A3.md) 核对：

| 行 | 原文（节选） | 说明 |
|---|---|---|
| L4 | “项目路径：`E:\Deepseek\api\金铲铲助手`” | 目录名含 Deepseek；目前只有这一类线索，不构成 DeepSeek 生成证据 |
| L28 | “项目目录已于 2026-12-17 初始化为 Git 仓库并推送到 …；**后续不要自动 commit/push，除非用户明确要求**。” | 直接对“会自动执行操作的一方”说话 |
| L337 | “**## 13. 新会话建议开场**” → “读取本文件与 `DESIGN.md` 后，先执行：…” | 明显的 AI 会话交接格式（“新会话”“开场”） |
| L475 | “**用户在 ChatGPT 接管后**明确提出‘未满足专属海克斯门槛的阵容不进首位’…” | 全文唯一直接点名的 AI 工具：**ChatGPT** |
| L622 | “部署指南没有生成独立文档，**仍只在上一轮对话中**。” | “上一轮对话”指 AI 聊天会话 |
| L625 | “**不要自动创建视频工程、自动部署、自动 git commit/push；所有删除操作先确认用户明确要求。**” | 典型的 agent 行为约束 |
| L735 | “SMTP 使用 Nodemailer `verify()` 验证成功（连接 + 登录）；**用户实测**能收到验证码邮件并完成注册。” | 有人工验收环节 |

这份文档还有大量“本轮已完成”“按用户反馈修复”“按用户截图反馈继续修正”“接管后追加调整”的段落（L474-L504 一带），与上面 5 处合并起来，指向一个**由 AI 会话执行、人类提出需求/给反馈/验收**的工作模式。

**文档时间线（说明“不是仓库建立当天才开始”）：**

- `金铲铲助手-竞品拆解与完整实现方案.md` 标注“调研时间 2026-12-15”；
- `整站对照审计-2026-12-16.md` / `图鉴页面对照审计.md` 标注 2026-12-16；
- `交接文档.md` 更新时间 2026-12-17 17:20（CST，仓库创建前约 9 分钟）；
- 仓库 2026-12-17 09:29Z 创建，09:30Z 首个 baseline 提交。
- 因此“单日从 0 到成品”未被证实；至少 12-15 至 12-17 已在进行调研/改版/审计。**已证实的是**：仓库化后 23.5 小时内完成 21 次提交、多次单提交数千行，且内部文档记录了 ChatGPT 接管。

**扫描结果（防误报）：**

- 21 条提交信息对 `Co-Authored-By`、`Generated with`、`Claude`、`Codex`、`Cursor`、`DeepSeek`、`Copilot`、`🤖` 等做正则扫描：**0 命中**。
- 当前文件扫描：`codex` 的 176 次命中全部是页面名“图鉴 `/codex`”及其 CSS/组件/API 路径（不是 OpenAI Codex）；`deepseek` 3 次命中都是 `E:\Deepseek\...` 路径；`generated with` 1 次是 Android `gradlew` 的 Gradle 注释。无真实 AI 署名。
- 删除文档扫描：`ChatGPT` 仅 1 次（L475）；`Claude` 0 次；`AI` 在《竞品拆解与完整实现方案》中出现 3 次（其中 1 次为“自建/AI 辅助抽取仅作运营校对”的产品边界说明，不是生成署名）。

### 2.3 工程特征

| 维度 | 数据 |
|---|---|
| 跟踪文件 / 字节 | 224 个 / 17,322,373 字节（约 17.3 MB） |
| 大文件 | 6 个 APK 共 11,008,057 字节（11 MB，版本 1.0.0–1.0.4 及 latest）；还有 1 个 `.jar`（43,504 字节，Gradle wrapper） |
| 主要代码量 | CSS 38,425 行（26 文件）；TSX 16,955 行（73 文件）；TS 5,580 行（41 文件）；MJS 1,490 行；Java 1,231 行；SQL 557 行；YAML 1,656 行；JSON 3,196 行（含数据快照）；合计文本约 6.7 万行（含文档/配置） |
| 文档 | README 209 行/15,661 字节（8,595 字符）；DESIGN.md 533 行/67,723 字节；`android/README.md` 100 行；AGENTS.md 17 行；Markdown 共 859 行 |
| 测试 | 只有 1 个测试源文件 `tests/official-data.test.ts`（414 行，静态数出 24 个 `test(`）；内部文档记载 12-16 为 18/18、随后 19/19。无组件/API 测试 |
| OpenAPI | `api/openapi.yaml` 1,656 行、34 个 path；README 称其为“接口契约参考，不是当前运行时的直接依赖” |
| 构建/质量 | `next.config.ts` 关闭构建内 TypeScript 检查（README L77）；`package.json` 无 lint 脚本；`npm test` 只跑上述一个测试文件 |
| 依赖 | Next.js ^16.5.1、React ^19.3.1、Node 24（内置 sqlite）、nodemailer、pinyin-pro、tailwindcss、playwright-core（dev） |
| 发布产物 | 仓库内直接提交了 6 个 APK；Android 是 WebView 壳（包名 `com.syuii.chanyiju`，加载 `https://jcc.syuii.com/`） |

文风与系统性：

- README 是一张“模块 → 说明”大表（首页、官方阵容库、详情、智能推荐、阵容码、公告、图鉴、收藏账号、PWA、Android 共 10 行），之后依次是范围说明、设计基准、数据来源、快速开始、环境变量、Android、命令、更新、部署、目录结构、开发约定、声明，结构非常完整。
- `DESIGN.md` 包含 13 个编号章节、检查清单、颜色/圆角/断点精确值、版本号口径、移动端/深色模式规则、v3 重构清单等；文风与内部审计文档一致。
- 内部计划/审计文档有 P0/P1/P2/P3 分级表、逐页证据、精确 CSS 数值（如 `.page { max-width: 1320px; ... }`），一份 818 行的“竞品拆解与完整实现方案”甚至估算“2 人约 8–10 周”。如果只看仓库创建时间，会以为数天内完成了这份方案里的全部内容；实际交付显然由 AI 高度加速。
- `api/openapi.yaml` 大而全且一次性出现在初始 baseline；但 OpenAPI 本身也是常见的代码生成物，无法据此单独证明是 AI 写的。

### 2.4 判断

- **AI 参与：已证实。** 直接证据是删除前内部文档中“用户在 ChatGPT 接管后”“新会话建议开场”“不要自动 commit/push”等原文；说明项目至少经历过 ChatGPT 的会话式接管。
- **AI 主导：高置信。** 21 次提交在 23.5 小时内完成，初始提交 57k 行、多次单提交 3.4k–6.4k 行，文档量/测试覆盖/设计规范与一个个人项目在 2–3 天内的产出不匹配；内部文档还要求“不要自动…”这类 agent 约束。
- **最可能工具：ChatGPT（OpenAI）。** 文档只写“ChatGPT”，未写 GPT 版本或 ChatGPT 的哪个 agent 模式；无法证明具体是 GPT-5.x、Codex 还是 ChatGPT 内建编码 agent。
- **DeepSeek：仅有弱线索。** `E:\Deepseek` 目录名不能证明生成工具；仓库无 DeepSeek 署名/注释。可能在 ChatGPT 之前使用过 DeepSeek，也可能只是个人目录命名，**未验证**。
- **100% AI：不可证。** 文档记录了不少人类输入（用户提出门槛排序、按截图反馈修改、用户实测 SMTP 注册），提交时间与推送也由人类账号执行；AI 共同作者/会话痕迹不提供逐行归属。

---

## 3. `TeamBreakerr/jcc-mcp`

### 3.1 提交历史（全量 4 条）

| # | SHA（前 10） | UTC 时间 | 作者 / committer | message 首行 | 署名行 |
|---|---|---|---|---|---|
| 1 | `3f6d885370` | 2026-12-15 23:46:22 | `Codex <codex@localhost>` | 初始化金铲铲国服 MCP，纳入公开数据查询、复盘和实验性掌盟适配 | 无 |
| 2 | `65784efcd7` | 2026-12-17 08:06:10 | `TeamBreaker <teambreaker@Mac-mini.local>` | 接入掌盟登录、好友排行、单局复盘和模拟器导出 | `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>` |
| 3 | `c6e6189f47` | 2026-12-18 02:51:38 | 同上 | QQ 绑定取代手工好友名单，接入云顶之弈，减少掌盟搜索 | `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>` |
| 4 | `f0073cfe24` | 2026-12-27 14:02:15 | 同上 | 加入对局出图，绑定改为按游戏分开的多账号，补上被 @ 群友的 QQ 号 | `Co-Authored-By: Claude Opus 5.6 <noreply@anthropic.com>` |

完整正文见附录 A。四条提交的规模：

| SHA | 文件数 | 新增 | 删除 |
|---|---|---|---|
| `3f6d885370` | 10 | +1,667 | 0 |
| `65784efcd7` | 24 | +3,312 | -55 |
| `c6e6189f47` | 24 | +905 | -590 |
| `f0073cfe24` | 13 | +972 | -93 |

时间簇：

- 仓库创建 **2026-12-18 03:13:15Z**；前三条提交发生在 12-15 至 12-18 02:51，**早于仓库创建**（初始提交早约 2 天 3.5 小时）；说明代码先在本地存在，之后建库并首次 push。
- 12-18 02:51 提交后 21 分 37 秒建库；最后一次 push 在 12-27 14:02:16Z，与最后一条提交只差 1 秒。
- 没有 bot，没有 `github-actions`；contributors API 为空；无合并提交、无 tag、无 release。
- 默认分支是 **`jcc-mcp`**，不是 `main`；全仓库只有这一条分支。结合“本地已有 3 条提交后建库”看，这是一个本地分支原样推上去的仓库，不是标准 GitHub-flow 建库。

### 3.2 直接 AI 证据

**提交级署名：**

- `f0073cfe24`（12-27）：`Co-Authored-By: Claude Opus 5.6 <noreply@anthropic.com>`
- `c6e6189f47`、`65784efcd7`（12-18、12-17）：`Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`
- `3f6d885370`（12-15）：author 与 committer 都是 `Codex <codex@localhost>`，message `初始化金铲铲国服 MCP，纳入公开数据查询、复盘和实验性掌盟适配`。

`Co-Authored-By: Claude Opus ...` 是 Claude Code 默认提交尾注的典型格式；3/4 条提交都带，覆盖了仓库绝大多数代码（+3,312、+905、+972 行）。`Codex` 那一条初始提交 +1,667 行，署名身份是本地 `codex@localhost`，**只能确认提交身份写作 Codex，不能仅凭一条提交证明是 Codex CLI**；但结合同一仓库的 T3 Code 自述与 OpenAI 的 Codex 命名，判断为 Codex 驱动有较高合理性。

**README 自述：**

jcc-mcp 的 README（默认分支 `jcc-mcp`）3 处提到 T3 Code：

- L12：`共 11 个工具。当前 T3 Code 会话无权修改项目的 MCP 设置，可在项目内直接调用。`
- L97：`T3 Code 尚未注册服务时也可以运行以下命令。`
- L107：`要在 T3 Code 中长期启用，可在有环境设置权限的会话里要求注册名为 jcc 的 stdio MCP。`

链接：[README L12](https://github.com/TeamBreakerr/jcc-mcp/blob/jcc-mcp/README.md#L12)、[L97](https://github.com/TeamBreakerr/jcc-mcp/blob/jcc-mcp/README.md#L97)、[L107](https://github.com/TeamBreakerr/jcc-mcp/blob/jcc-mcp/README.md#L107)。

T3 Code 是开源的“多编码 agent 控制面”，支持 Claude Code、Codex、Cursor 等；官方描述为 “The best way to control Claude Code, Codex and more from any computer or phone”（[t3code.org](https://t3code.org/)，仓库 [pingdotgg/t3-code](https://github.com/pingdotgg/t3-code)）。“当前 T3 Code 会话”说明这个仓库是在一个 T3 Code 的编码 agent 会话里开发/维护的；T3 Code 本身不指定具体模型，提交署名说明实际使用的是 Claude（以及初始的 Codex）。

**不是 AI 配置文件的项：**

- 当前树没有 `AGENTS.md`、`CLAUDE.md`、`.cursorrules`、`.windsurfrules`、`opencode.json`、`.claude/`、`.gemini/` 等；历史全路径也没有。
- 对全部 27 个跟踪文件扫描 `claude|codex|chatgpt|openai|anthropic|gemini|deepseek|cursor|copilot|generated with|🤖`：**0 命中**。AI 痕迹只存在于提交尾注与 README。

### 3.3 工程特征

| 维度 | 数据 |
|---|---|
| 跟踪文件 / 字节 | 27 个 / 331,506 字节 |
| 代码 | 19 个 `.mjs`，3,277 行；1 个 Python（AstrBot 插件）140 行；1 个 Shell 脚本 47 行 |
| README | 129 行 / 19,033 字节（9,270 字符）；描述 11 个 MCP 工具、掌盟/微信/QQ 登录协议、AstrBot 部署与权限边界 |
| 测试 | `test/` 下 9 个文件，其中 7 个 `*.test.mjs`，合计静态 48 个 `test(`；`test/env.mjs` 是环境、`test/live.mjs` 是 smoke |
| 依赖 | `@modelcontextprotocol/sdk`、`@resvg/resvg-wasm`、`zod`；可选 `playwright-core`；要求 Node >=22 |
| 应用结构 | 根目录 `server.mjs`（stdio MCP）、`query.mjs`、`player.mjs`、`battle.mjs`、`simlink.mjs`、`render.mjs`、`bindings.mjs`、`login.mjs`、`public.mjs`，`astrbot/astrbot_plugin_jcc`、`scripts/`、`test/` |
| 测试命令 | `node --test --import ./test/env.mjs test/*.test.mjs`；另有 `npm run smoke` |

文风与系统性：

- 4 条提交承载 3,277 行 mjs 和 48 个测试，单条提交 +900 至 +3,300 行，没有小步提交；这是典型的“agent 一次完成一个功能块后提交”。
- README 对工具语义、掌盟限流、设备互踢、AstrBot 容器部署、隐藏参数 `_sender/_group` 权限模型解释得非常细，文字量大（129 行覆盖 11 个工具与完整部署路径），与 4 条提交的节奏形成反差。
- 测试设计（临时状态目录、Fight Lab 编解码对齐、渲染快照）不像随手 demo；但这只能说明工程质量/测试意识，不能说明是否手写。

### 3.4 判断

- **AI 参与：已证实。** 3/4 条提交 `Co-Authored-By: Claude Opus 5.5/5.6`；初始提交作者 `Codex <codex@localhost>`；README 3 处承认在 T3 Code 会话里工作。
- **AI 主导：已证实（高）。** 4 次提交覆盖整个仓库，3 次署名 Claude，1 次 Codex；单次提交 +1,667 到 +3,312 行；没有其他人类署名。
- **最可能工具/模型：** Claude Code（Opus 5.5 / Opus 5.6）+ OpenAI Codex（初始提交）；T3 Code 是会话界面/控制面。无法从公开信息确定 T3 Code 里的具体 agent 配置、系统提示、是否有人工编辑夹在期间。
- **作者流水线：** TeamBreakerr 的 `loweve`（79/83 条带 Claude 共同署名）和 `douyin-chat-export`（48/142 条）是同类模式；jcc-mcp 完全符合该账号既有 Claude Code 工作流，进一步支持“不是偶然”。

---

## 4. 旁证：`Nekodake/TFT_Decision_Engine`

**为什么看它：** 它也是金铲铲/云顶工具，许可证写着“MIT + NO CLAUDE”，容易被当成“作者反 AI / 纯手写”的旁证。实际情况更复杂。

| 维度 | 数据 |
|---|---|
| 创建 / 最后 push | 2026-12-20 01:09:02Z / 2026-12-30 06:32:20Z |
| 社区 | 79 star、9 fork、1 open issue |
| 提交 | GitHub API 列 167 条；`git log` 含合并共 182 行；作者主要为 `Nekodake`（122 条）+ 同邮箱 `Zixuan Jin`（4 条），**`github-actions[bot]` 36 条**；其他贡献者 Shiqiyan330 2、Qinruiy 1、Passtar44 1、yingshiguiqi 1 |
| 时间聚集 | 12-23 起加速：12-23 17 条、12-24 20 条、12-25 18 条、12-27 33 条、**12-28 51 条**、12-29 5 条、12-30 3 条 |
| 规模 | 136 文件、9.68 MB；102 个 `.py` / 64,192 行；12 个 JSON / 84,760 行（含数据/镜像） |
| 测试 | `tests/` 42 个文件；35 个 `test_*.py`，静态 434 个 `def test_` |
| 文档 | README 240 行/22,542 字节（11,742 字符），含固定徽章、emoji、版本亮点清单；USER_GUIDE 135 行；ROADMAP 36 行；另有 1 篇 docs |
| 许可证 | 自定义 `MIT + NO CLAUDE License (MITNC-1.0)`，SPDX GitHub 识别为 `Other` |

### 4.1 AI 工具证据

**已证实作者使用 Google Antigravity（Gemini 驱动的 AI IDE）参与开发/验证：**

- `tests/test_auto_resolution_calibration.py` L21-L23：
  ```python
  SAMPLE = Path(os.environ.get("JCC_AUDIT_SAMPLE", Path.home() / (
      ".gemini/antigravity/brain/d457049e-88d1-4ff2-96d2-04adc6a1428b/scratch/audit_1630/sample_1500s.jpg"
  )))
  ```
- `tests/test_jcc_anvil.py` L17-L19：
  ```python
  FRAMES = Path(
      r"C:\Users\93545\.gemini\antigravity\brain\d457049e-88d1-4ff2-96d2-04adc6a1428b"
      r"\scratch\audit_2018"
  )
  ```
- `tests/test_match_audit_fixes.py` L2046（窗口过滤测试）：
  ```python
  ide_win = Window(102, "TFT_Decision_Engine - Antigravity", 2560, 1400, "Chrome_WidgetWin_1")
  ```

这个路径形态与 Antigravity 的本地工作目录一致（`.gemini/antigravity/...`），且测试里的窗口标题直接包含 `TFT_Decision_Engine - Antigravity`。Google Antigravity 是 2025-11 发布的 agentic 开发平台/IDE，使用 Google DeepMind 的 Gemini 模型（见 [Antigravity 发布博客](https://antigravity.google/blog/introducing-google-antigravity) 与 [官方文档](https://antigravity.google/docs/overview)）。因此至少能证明：**作者的开发/验证流程使用过 Antigravity（Gemini），测试环境里留下了它的路径**；不能据此证明 64k 行全部是 Gemini 生成的。

**许可证不是“反 AI”，是“反 Anthropic / 反自动游戏操作”：**

- `LICENSE` L24-L43 定义了 “NO CLAUDE EXCLUSION”：排除 Anthropic, PBC 及其关联方、ClaudeBot/Claude-Web/Claude-User/Claude-SearchBot/anthropic-ai 等爬虫，以及由 Anthropic 开发、托管或运营的产品（“including Claude, Claude Code, and related systems”）。
- L66 起重申禁止自动化对局操作（自动留牌、自动 D 牌等）。
- 这更可能是对 Anthropic 训练/爬取政策的抵制，以及对“游戏助手不得自动操作”的产品边界声明；它**没有**写“AI 不得参与开发”，作者的开发流程中也有 Gemini/Antigravity 痕迹。

### 4.2 与两个目标仓库的关系

- 作者、邮箱、平台、语言、架构都不同：TFT 是 Python + PySide6 桌面视觉识别项目；jcc-helper 是 Next.js + Android WebView；jcc-mcp 是 Node stdio MCP。
- 未发现相互引用：jcc-helper 用过 `jcc.datatft.com` 等公开数据源，jcc-mcp 用过 DataJ 和 `vitalogism/tft-fight-lab`，TFT 也用 `dataj.cc` + `jcc.datatft.com`；这些只是同一个游戏生态的公共上游。
- **注意不要混淆**：jcc-mcp README 中的 “TFT Fight Lab” 是 `vitalogism/tft-fight-lab`（公开战斗模拟器），不是 Nekodake 的 `TFT_Decision_Engine`（TDE）。两者名称相近但代码/作者无关联。
- TFT 的 role 是“对照/校准”：它说明在这个生态里，**活跃维护、有测试、有 79 star 的项目同样可以有 AI IDE 痕迹**；也说明“MIT + NO CLAUDE”不能当作“人类手写”的证据。

---

## 5. 相似性、关联与“同一流水线”

### 5.1 两个目标仓库之间

| 维度 | jcc-helper | jcc-mcp | 是否相同 |
|---|---|---|---|
| 仓库所有者 | `mikey0253z-spec`（2026-10-02） | `TeamBreakerr`（2018-09-10） | 否 |
| 提交作者 | `hs223 <1431858378@qq.com>`（GitHub `135800hh`） | `TeamBreaker <teambreaker@Mac-mini.local>` / `Codex <codex@localhost>` | 否 |
| 提交语言/格式 | 英文 conventional commits，21 条，无正文居多 | 中文 + bullet body + `Co-Authored-By`，4 条 | 否 |
| AI 工具 | ChatGPT（文档明说“接管”） | Claude Code（Opus 5.5/5.6）+ Codex | 否 |
| 代码结构 | Next.js App Router + Android WebView + SQLite + OpenAPI | Node MCP（stdio）+ AstrBot 插件 | 否 |
| 建仓节奏 | 本地基线一次性 push 后 23.5 小时内快速迭代 | 本地先有 3 条提交，后建库并 push | 类似（本地先做、后建 GitHub） |
| 题材 | 金铲铲网页/安卓助手 | 金铲铲/云顶 MCP | 是（同领域） |
| 建仓时间 | 2026-12-17 09:29Z | 2026-12-18 03:13Z | 相隔约 17 小时 44 分 |
| 许可 | 无 | 无 | 相同（均无） |
| star/fork | 0/0 | 0/0 | 相同 |

**结论：未发现同一人、同一账号或同一 AI 流水线的直接证据。** 账号、邮箱、工具、提交风格、代码结构都不同；共同点只有同题材、几乎同时建库、都无 license/star，以及“本地先做、后建 GitHub”的交付习惯。这种“同一热点领域、同一周出现多个 AI 生成仓库”的现象，不能用来证明两个仓库同源。

**未验证项：** 未做代码级相似度/AST 比对（只做了字符串/引用扫描：互相搜索账号名、仓库名、作者名均无命中），因此“代码互相抄”既不能被证实也不能完全排除；但语言/架构差异使直接互抄的可能性不高的判断仍是**未验证**。

### 5.2 与各自作者其他仓库

- **jcc-helper 的 owner**：`xiaochuan-homepage` 与 jcc-helper 使用同一邮箱；前者 4 条提交、54 个文件、约 1 天内完成，README 321 行。两者的“成品完整、README 详尽、提交非常集中”模式相似，但 `xiaochuan-homepage` 没有 AI 署名或 AI 配置文件，不能据此给 `xiaochuan-homepage` 也判“已证实 AI”；只能说明这个账号有**快速交付/集中提交**的习惯。
- **jcc-mcp 的 owner**：`loweve` 79/83 条 Claude Co-Authored-By、`douyin-chat-export` 48/142 条、`astrbot_plugin_draw_and_guess` 有“AI review”提交；同账号、同工具、同 5.5/5.6 版本号，且 `teambreaker@Mac-mini.local` 也是其常用提交身份之一。jcc-mcp 的 Claude/Codex 署名与这个长期工作流高度一致。
- **TFT**：与上述两个作者无账号/邮箱/代码关联；其 AI 工具（Antigravity/Gemini）也与前两者不同。

---

## 6. “100% AI”能证明什么、不能证明什么

### 6.1 能证明的

- `jcc-helper`：至少存在一个由 **ChatGPT 接管**的阶段；有 agent 交接文档、`新会话`开场指引、对自动 commit/push 的禁止约束；在极短时间内由 1 个作者账号完成 21 次提交、数万行初始代码与 5 篇内部审计/方案文档。最稳健的表述是“**ChatGPT 接管并主导，AI 高度参与**”。
- `jcc-mcp`：至少 3 条提交由 **Claude Opus 5.5/5.6 共同署名**，初始提交由 **Codex** 身份提交；README 自述在 **T3 Code** 会话中工作。最稳健的表述是“**Claude Code 主导、Codex 初始化的 AI 协作开发**”。
- `TFT`：至少用过 **Google Antigravity（Gemini）** 的开发/验证流程；其“NO CLAUDE”许可证是品牌/政策选择，不是“无 AI”证明。

### 6.2 不能证明的

1. **“100%”没有可验证的数据来源。** 公共 GitHub 不提供逐行模型归属；`Co-Authored-By` 只说明 AI 是共同作者，不说明每一行的比例；ChatGPT 的“接管”也不等于“全部从零生成”。
2. **jcc-helper 的 ChatGPT 具体型号/模式未知。** 文档只写“ChatGPT”，未写 GPT 版本、Codex、operator/agent 模式。目录名 `E:\Deepseek\...` 不能证明 DeepSeek 参与；也没有 DeepSeek 署名。
3. **jcc-mcp 的 Codex 身份不能 100% 确认为 Codex CLI。** 能确认的是提交作者字符串 `Codex <codex@localhost>`；`codex@localhost` 是本地 git 身份，不是 OpenAI 官方邮箱。
4. **人类参与明确存在。** jcc-helper 交接文档记载“用户在 ChatGPT 接管后明确提出…”“按用户截图反馈修正”“用户实测注册”；jcc-mcp README 记载真实账号的 QQ、微信扫码登录实测、158/158 棋盘比对等。这些都需要人类提供需求、凭据、验收和部署。
5. **“仓库建立当天从 0 到成品”未验证。** jcc-helper 的文档日期至少到 12-15；jcc-mcp 的前三条提交早于建库 2 天以上。代码在本地存在多久、由谁写过，GitHub 历史只能看到提交时间。
6. **TFT 的“全部由 AI 生成”没有证据。** Antigravity 路径只证明使用过该 AI IDE；没有逐文件署名。
7. **两个目标仓库同源/互抄未验证。** 只做了字符串级互相搜索，未做代码相似度比对；若需要，可进一步做 AST/结构相似度与提交时间关联分析。
8. **《交接文档》的“AI 会话”属性来自文本判断，文档本身未署名。** 我们依据“新会话建议开场”“ChatGPT 接管后”“不要自动 commit/push”等措辞判断它由/面向 AI 会话，而没有作者自述或原始会话日志作二次确认；该证据很强，但不等同于连续的 ChatGPT 会话记录。

**建议对外措辞：** 不要说“这两个仓库 100% 是 AI 做的”；更准确的说法是：

> `jcc-mcp` 的提交中有明确的 Claude 共同作者与 Codex 初始提交，且 README 自述在 T3 Code 会话中开发，AI 主导开发可以直接证明；`jcc-helper` 的已删除交接文档记录了 ChatGPT 接管和 agent 式工作约束，结合 23.5 小时内 21 次提交、初始 5.7 万行的规模，可判定为 AI 主导（高置信），但无法给出“100%”的生成比例。

---

## 附录 A：jcc-mcp 四条提交完整 message

以下按时间正序，来自 GitHub API / `git log` 原文；作者与 committer 见 3.1 表。

```
初始化金铲铲国服 MCP，纳入公开数据查询、复盘和实验性掌盟适配
```

```
接入掌盟登录、好友排行、单局复盘和模拟器导出

- 掌盟 QQ / 微信扫码登录，会话自动续期，默认账号从本机 profile 读取
- 战绩按掌盟 ID 或昵称查询，大区可选，同名多角色时自动选段位最高的
- 好友名单（含截图识别）与好友段位排行榜
- jcc_battle：单局逐回合血量、金币、人口、对手、阵容与装备上场时间，及同局其他 7 人概况
- jcc_simulate：把某回合对位导出为 TFT Fight Lab 分享链接；对照表由 scripts/fightlab-map.mjs 生成
- AstrBot 部署脚本

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
```

```
QQ 绑定取代手工好友名单，接入云顶之弈，减少掌盟搜索

- 删除手工好友名单、截图识别和 jcc_friends；群友把自己的 QQ 和掌盟账号绑定（jcc_bind），
  「我的战绩」查发消息人绑定的账号，jcc_leaderboard 改为群内排行
- AstrBot 插件 astrbot_plugin_jcc 在调用 jcc 工具前写入真实发消息人和群号（隐藏参数 _sender/_group），
  模型无法替别人绑定或解绑
- 云顶之弈：jcc_player、jcc_battle、jcc_simulate 等加 tft=true，走掌盟 exploit 接口；
  对手棋盘按 180° 旋转还原，导出 Fight Lab 时直接用 Riot 英文 ID
- 掌盟搜索限流：缓存掌盟 ID 和昵称对应的账号、先用通用搜索、被限流后按搜索类型冷却 10 分钟
- 测试改用临时状态目录

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
```

```
加入对局出图，绑定改为按游戏分开的多账号，补上被 @ 群友的 QQ 号

- 新工具 jcc_battle_image：画结算图和某回合双方站位图，由 AstrBot 插件直接发到聊天里
- 金铲铲和云顶之弈分开绑定，每个游戏可绑多个账号，支持切换默认和单独解绑；旧绑定自动转换
- 插件在请求模型前补上被 @ 的人的 QQ 号，避免把群昵称当成游戏昵称去搜
- 修复插件认不出被权限代理包住的 MCP 工具，导致群里无法绑定

Co-Authored-By: Claude Opus 5.6 <noreply@anthropic.com>
```

## 附录 B：可复核命令

```bash
# 元数据与全部提交
gh api repos/mikey0253z-spec/jcc-helper
gh api --paginate --slurp 'repos/mikey0253z-spec/jcc-helper/commits?per_page=100'
gh api repos/TeamBreakerr/jcc-mcp
gh api --paginate --slurp 'repos/TeamBreakerr/jcc-mcp/commits?per_page=100'

# 克隆后检查被删除的内部文档（jcc-helper）
git clone https://github.com/mikey0253z-spec/jcc-helper
git -C jcc-helper show --name-status 1bf4ae677c
git -C jcc-helper show '9c91438b7d:交接文档.md' | grep -n -E 'ChatGPT|新会话|不要自动 commit'
git -C jcc-helper show --stat 215f2097cf

# jcc-mcp 提交尾注与 README
git -C jcc-mcp log --all --format=fuller
git -C jcc-mcp grep -n 'T3 Code'

# TFT 的 Antigravity 路径
git -C TFT_Decision_Engine grep -n -i 'antigravity'
```

（完）
