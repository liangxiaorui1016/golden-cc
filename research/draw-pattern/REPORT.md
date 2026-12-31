# F17 抽牌规律研究（探索型）：协议、工具与流程验证报告

- 日期：2026-12-31（Asia/Shanghai）
- 范围：验证「伪随机 / 牌浪 / 预测下一刷」是否有可利用的统计规律；先做采集、统计与实验，**不承诺上线产品、不下发预测功能**。
- 分支：`feat/f17-draw-research`（基线 `main`）
- 真实游戏数据：**尚未采集**。本报告中的检验数字全部来自**合成数据**，只证明分析流程可运行，不是对金铲铲/云顶游戏机制的结论。

## 0. 证据状态

| 项目 | 状态 | 说明 |
|---|---|---|
| 记录/导入/分析工具与离线测试 | **已验证** | `jcc draw-log add/import/analyze`、纯标准库统计、pytest |
| 合成数据流程自检（零假设/植入偏差各 600 店） | **已验证（仅流程）** | 公平合成数据未检出、植入保底偏差被检出；**不是游戏结论** |
| 金铲铲国服真实抽牌的费用分布/序列相关/保底 | **未验证** | 没有真实样本；不能判断有偏差或无偏差 |
| 「牌浪 / 预测下一刷」可被利用 | **未验证、无证据** | 不实现、不承诺，不把猜测做成功能 |
| 公开等级概率模型可直接代表国服 | **未验证** | 当前对照模型为云顶 S19 参考口径，国服/当前赛季未核对 |
| 合规边界（不读游戏、不做预测） | **代码与文档约束** | 不读取内存/不注入/不自动操作；Riot/腾讯规则见 `research/feature-proposals/REPORT.md` 第 5 节 |

**当前不能说的结论**：不能说「已验证有偏差」，也不能说「已证伪、绝对不可预测」。本报告只交付可复现的研究方法、数据格式和待采集的真实数据入口。

## 1. 交付物

| 路径 | 作用 |
|---|---|
| `src/jcc_cli/drawstats.py` | 纯标准库统计：Wilson/Newcombe 置信区间、卡方拟合/列联表、Fisher 精确检验、游程检验、Holm、Cochran–Armitage 趋势、置换相关、功效/样本量近似 |
| `src/jcc_cli/drawlog.py` | 商店记录 schema、JSONL/CSV 读写、来源追溯、只读分析入口 `analyze_records` |
| `src/jcc_cli/cli.py` | `jcc draw-log add/import/analyze` |
| `tests/test_drawstats.py`、`tests/test_drawlog.py` | 统计公式、输入校验、CSV/JSONL、CLI、只读性、合成偏差检测 |
| `research/draw-pattern/generate_synthetic.py` | 可复现生成合成数据集（固定种子） |
| `research/draw-pattern/run_analysis.py` | **只读**可复现分析入口；读合成数据并打印检验摘要 |
| `research/draw-pattern/data/` | 合成数据集（`source=synthetic`，文件内 `notes` 也标明），以及 CSV 导入示例 |
| `research/feature-proposals/REPORT.md` | 既有的规则/机制调研来源（本票不改动） |

分析入口只读；`add`/`import` 只写用户指定的本地 JSONL，不联网、不读取游戏。真实数据目录 `research/draw-pattern/real/` 与 `raw/` 已加入 `.gitignore`，避免把个人对局样本误提交。

## 2. 如何采集真实样本

### 2.1 手动记录 / CSV 导入协议

1. **一个 session = 同一局（或同一段连续刷新）内的连续商店序列**。记录 `session`、`seq`（会话内从 1 递增）、`level`（刷新前等级）、`recordedAt`（本地时间）、`source`、`setId`/`gameVersion`（可选但建议）、5 格商店的费用与英雄名。
2. **固定等级段**：同一 session 尽量在同一等级连续刷新（如 7 级 D 牌）；每次商店都记录，**不跳过、不择优记录**。升级/变等级时另开 session 或明确记录等级变化。
3. 至少记录 5 格费用；英雄名用于 `name:英雄` 事件，不写名字则该事件不可用。截图/证据路径写入 `evidence`（可选）。
4. **不要用「事后觉得有牌浪才记」的选择性采样**；不要只记录命中目标的商店。选择性采样会让所有条件概率失真。
5. 建议每次采集前先写下：固定等级、事件定义（如 `cost>=4`）、计划样本量、停止规则。不要边看 p 值边提前停止。

### 2.2 CSV 格式

一行一个商店，必需列 `session, level, slots`；可选列 `seq, recorded_at, source, set_id, game_version, notes, evidence`。`slots` 用 `|` 分隔，如：

```csv
session,seq,level,slots,source,recorded_at,notes
s1,1,7,"娑娜:5|盖伦:1|艾希:2|剑姬:3|拉克丝:2",manual,2026-12-31T18:00:00+08:00,示例
```

缺 `seq` 时按会话从 1 递增。导入会拒绝与已有 JSONL 或 CSV 内重复的 `(session, seq)`；中途校验失败不会写入。示例见 `data/synthetic-fair-sample.csv`（**合成数据**）。

### 2.3 JSONL 记录 schema

```json
{
  "session": "s1",
  "seq": 1,
  "level": 7,
  "source": "manual",
  "recordedAt": "2026-12-31T18:00:00+08:00",
  "slots": [
    {"slot": 1, "name": "娑娜", "cost": 5}
  ],
  "setId": 19,
  "gameVersion": "19.2d",
  "evidence": "screenshots/20261231-1800.png",
  "notes": ""
}
```

`source` 允许 `manual / csv / ocr / synthetic`。分析保留未知字段，便于以后加字段。

### 2.4 F14 / OCR 预留接口

F14 实时识别尚未定，不在此实现识别器；未来识别/采集端只需产出同一 schema：

- `source="ocr"`；`recordedAt` 记录采集时间；`evidence` 记录截图路径/哈希或 captureId；
- `level` 必须是**该商店生成时**的等级，不能用识别时或结果后的等级倒推；
- 5 格按界面顺序写入 `slot` 1–5；缺格/不确定时不要伪造，应丢弃该条并记录原因；
- OCR 结果只能作为**记录输入**，分析端仍只做历史统计，**不把任何模型输出接回游戏或变成下一刷预测**。

## 3. 统计设计

默认事件 `cost>=4`（5 格中至少 1 格 4/5 费）；也可用 `cost:4` 或 `name:英雄名`。默认在出现最多的等级（focusLevel）上做序列/保底检验，避免等级变化混杂；可用 `--focus-level` 指定。

### 3.1 检验清单

| 问题 | 检验 | 原假设 | 单位/备注 |
|---|---|---|---|
| 费用比例是否符合公开等级模型 | 按等级分层卡方拟合；相邻期望 <5 的类别自动合并；合并卡方作为汇总 | 实际费用分布 = 等级概率模型 | 每个费用格为 1 个观测；等级 1–3 可能因类别过少不可检验 |
| 事件命中率是否符合模型 | 观测命中数 vs 各店模型命中概率之和的正态近似 z 检验；同时给 Wilson 95% CI | 命中率 = 模型 | 仅 `cost>=N` / `cost=N` 事件；`name:` 无模型对照 |
| 槽位（第 1–5 格）是否影响费用 | focusLevel 内槽位×费用列联表卡方 | 槽位与费用独立 | 期望 <5 时标记 `validApproximation=false`，不纳入主检验族 |
| 相邻商店是否相关（lag） | 每会话内 intensity（命中张数）序列，lag 1..10 的 Pearson 相关；会话内置换，取最大 \|r\| 的 max-stat p | 各 lag 相关为 0 | 置换次数默认 1000；默认事件 `cost>=4` |
| 上一店命中→下一店命中 | 2×2 Fisher 精确检验；两比例 Newcombe 差置信区间 | 独立 | 同时给出 `P(下一命中\|上一命中)` 与 `P(下一命中\|上一未命中)` |
| 上一店命中强度→下一店 | 强度桶 0/1/2+ 的 2×k 列联表卡方 | 下一命中率与上一店强度无关 | 小样本桶会合并；稀疏时标 `validApproximation=false` |
| 命中序列是否随机 | 各会话二值序列的 Wald–Wolfowitz 游程检验（合并计数） | 随机序列 | 会话内至少含 0 和 1 |
| 保底/周期（命中后间隔） | 上次命中后间隔 gap 的风险集；按 gap 分桶的同质卡方 + Raw gap 的 Cochran–Armitage 趋势检验 | 命中率与 gap 无关 | 风险集从每会话第一次命中之后开始；同时给完成等待时间描述统计 |
| 周期性 | 由 lag 1..10 相关与 max-stat 置换覆盖；不另设固定周期检验 | 无周期 | 会话起点/phase 未知，固定 `seq mod k` 检验不可靠 |

公开模型当前使用 `src/jcc_cli/odds.py` 的云顶 S19 参考口径（等级 7：`19/30/35/15/1`，牌池 30/25/18/10/9，英雄数 15/18/16/22/19）。**国服金铲铲和当前赛季未必相同**；在拿真实数据做「偏差」结论前，必须先用游戏内可见概率/官方资料核对模型并把模型写进报告。模型错会把「模型不符」误报成「抽牌偏差」。

### 3.2 置信区间

- 比例：Wilson 区间（默认 95%，与 `--alpha` 联动：`1-alpha`）；
- 两比例差：Newcombe 混合得分区间；
- 相关：给出 r 与配对数；显著性用会话内置换；
- 卡方：给出统计量、自由度、p 值；期望频数不足会被合并或标无效。

### 3.3 Type I error 与多重检验

- 默认 `alpha=0.05`。
- 三个预置族：`modelFit`（费用拟合/事件校准/槽位）、`sequence`（lag、相邻转移、游程）、`pity`（间隔同质/趋势）。族内用 Holm–Bonferroni；lag 族内本身用 max-stat 置换控制。
- **主判据**：所有主检验再做一个全局 Holm 校正，只有全局校正后 `p < alpha` 才标记为「检出信号」。输出同时保留原始 p、族内 Holm p 和全局 Holm p。
- 这是探索型研究；预注册、固定事件/等级/样本量、禁止看结果后换事件或提前停止，才能降低 p-hacking。确认阶段必须用**新的独立样本**复现，不能在同一份数据上反复挑检验。
- 由于会话内观测相关，置换只在会话内打乱；这保留了每会话的边际分布，但不保证所有相关结构。若未来需要更严格推断，可按会话 bootstrap/分层置换。

### 3.4 样本量规划（近似）

以下由 `run_analysis.py` 用 `drawstats` 计算（`alpha=0.05`、功效 0.8；比例 CI 为 Wald 近似）：

| 目标 | 需要量 | 说明 |
|---|---:|---|
| 4 费比例 95% CI 半宽 ±1%（p=0.15） | 4898 格 ≈ **980 店** | 仅比例 CI，不含多重比较 |
| 4 费比例 95% CI 半宽 ±2% | 1225 格 ≈ **245 店** | 粗筛 |
| 4 费比例 95% CI 半宽 ±3% | 545 格 ≈ **109 店** | 很粗的检查 |
| 两店命中率 0.582→0.632（每组） | **1497 店/组** | 两比例检验 |
| 两店命中率 0.582→0.682（每组） | **364 店/组** | 效应较大时 |
| 卡方拟合 df=4，w=0.05 | 4775 格 ≈ **955 店** | 小效应 |
| 卡方拟合 df=4，w=0.08 | 1865 格 ≈ **373 店** | 中等效应 |
| 卡方拟合 df=4，w=0.10 | 1194 格 ≈ **239 店** | 较大效应 |
| lag 相关 \|r\|=0.10 | **783 个有效相邻配对** | Fisher z 近似 |
| lag 相关 \|r\|=0.15 / 0.20 | **347 / 194 个配对** | 会话内配对数 |

脚本的 `adequacy` 用 500 店 / 200 转移 / 100 命中作为**最低提示线**，不是统计保证。实际拿到真实数据时，若目标是判断「有无可利用偏差」，建议**每个等级至少 1000 店**（约 5000 格），并覆盖多个独立 session；要检出很小效应需按上表继续增加。没有达到对应功效时，结果只能写「未检出」，不能写「不存在」。

## 4. 结论分支（预注册）

- **① 发现可复现偏差**：全局 Holm p<alpha 且样本量足够 → 先核对等级概率模型/记录方式 → 用**新采集的独立样本**、相同事件与检验复现 → 若方向/幅度一致，写出「候选偏差」报告与最小验证方案（例如针对某费用/某 gap 的预注册复制研究）。仍**不**把偏差包装成「预测下一刷」功能；需要额外合规与因果机制评估。
- **② 没有检出偏差**：归档本数据集与报告，结论措辞限定为「在本次样本与检验功效内未检出偏差」；不能证明「不可预测」，也不能据此上线预测。
- **③ 未验证/证据不足**：真实数据未采集、样本量不足、模型未核对、来源混合（合成+观测）→ 明确标「未验证」，不写结论。

## 5. 合成数据流程验证

`generate_synthetic.py` 生成：公平数据集按等级 7 概率独立抽 5 格；偏差数据集在连续 2 店未命中 `cost>=4` 后把 4/5 费概率提升到 45%（仅用于验证检测流程）。两者均为 30 session × 20 店 = 600 店。**它们是合成数据，不代表任何真实游戏数据。**

`run_analysis.py` 当前输出（`--permutations 1000`，seed 20261231）：

| 数据集 | 证据状态 | 店/会话/转移/命中 | 结论状态 | 全局 Holm 最小 p |
|---|---|---|---:|---:|
| synthetic-fair | synthetic-only | 600 / 30 / 570 / 323 | `synthetic-pipeline-no-detection` | 0.2784 |
| synthetic-pity | synthetic-only | 600 / 30 / 570 / 371 | `synthetic-pipeline-detected` | 4.768e-10 |

关键明细：

- fair：费用分布卡方 p=0.7976；事件命中率校准原始 p=0.0309（族内 Holm 0.0928、全局 Holm 0.2784）；lag max-stat 原始 p=0.0949；间隔同质 p=0.6536；间隔趋势 p=0.2785。
- pity：费用分布卡方 p=4.768e-11；间隔同质 p=9.356e-11；间隔趋势 p=2.33e-7；lag max-stat p=0.001998（族内 Holm 0.007992）；命中→下一命中 Fisher p=0.003744。**这些是植入合成信号被流程抓到，不是真实牌浪证据。**

## 6. 复现

在 worktree 根目录（`E:/workspace/golden-cc-wt-f17`）：

```bash
# 生成合成数据（已提交的数据可用同一种子复现）
/e/workspace/golden-cc/.venv/Scripts/python.exe -X utf8 research/draw-pattern/generate_synthetic.py

# 只读分析（不写任何文件；退出码 1 表示合成流程自检不符合预期）
/e/workspace/golden-cc/.venv/Scripts/python.exe -X utf8 research/draw-pattern/run_analysis.py
/e/workspace/golden-cc/.venv/Scripts/python.exe -X utf8 research/draw-pattern/run_analysis.py --json

# CLI 手动记录 / 导入 / 分析（真实数据建议写 gitignore 的 real/ 目录）
PYTHONPATH=src /e/workspace/golden-cc/.venv/Scripts/python.exe -X utf8 -m jcc_cli draw-log add \
  --file research/draw-pattern/real/s1.jsonl --session s1 --level 7 \
  --slots "娑娜:5|盖伦:1|艾希:2|剑姬:3|拉克丝:2"
PYTHONPATH=src /e/workspace/golden-cc/.venv/Scripts/python.exe -X utf8 -m jcc_cli draw-log import \
  research/draw-pattern/data/synthetic-fair-sample.csv --file research/draw-pattern/real/imported.jsonl
PYTHONPATH=src /e/workspace/golden-cc/.venv/Scripts/python.exe -X utf8 -m jcc_cli --json draw-log analyze \
  --file research/draw-pattern/data/synthetic-fair.jsonl --permutations 1000

# 测试
PYTHONPATH=src /e/workspace/golden-cc/.venv/Scripts/python.exe -X utf8 -m pytest -q
```

## 7. 限制与风险

1. 当前没有真实游戏数据；任何「游戏存在/不存在偏差」的表述都不成立。
2. 对照模型是云顶 S19 参考口径，国服金铲铲/当前赛季未核对；需先确认等级概率和费用池。
3. 只分析可见商店与费用/英雄名；没有 8 人共享牌池、其他玩家已持牌、自己已买牌等状态信息。牌池状态缺失会削弱检验功效，但不能仅凭商店序列反推下一刷。
4. 记录偏差（漏记、只记命中、等级记录错误）比统计方法本身影响更大；必须保留原始截图/时间与来源。
5. 会话内样本相关；探索性多重检验已做全局 Holm，但功效与模型假设仍是近似。
6. 结论分支①也仅限于「候选偏差 + 最小验证」，不会、也不能变成预测功能。
7. 合规：不读取/修改游戏内存、不注入、不抓包、不自动拿牌/D 牌；不对外提供「预测未来抽牌」能力。Riot 官方对预测未来商店/掉落、动态对局信息和自动化有明确限制（来源与判定状态见 `research/feature-proposals/REPORT.md` 第 5 节；国服细则尚未公开核实，属未验证）。

## 8. 结论

- **已验证**：分析代码、统计公式、输入校验、只读性、合成数据流程自检。
- **未验证**：真实游戏抽牌的分布、序列相关性、保底/周期、是否存在可利用偏差，以及任何预测能力。
- **不下结论**：在拿到真实数据并核对模型之前，不写「有牌浪」「无牌浪」「可预测」「不可预测」。本票交付的是研究协议与可复现入口，不是预测产品。
