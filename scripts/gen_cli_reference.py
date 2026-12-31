"""从 Click 命令树内省生成 CLI-REFERENCE.md 的命令表部分。"""

from __future__ import annotations

import sys
from pathlib import Path

import click

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT / "src"))

from jcc_cli.cli import cli  # noqa: E402


def _cmd_name(path: list[str]) -> str:
    return " ".join(path)


def _param_row(param: click.Parameter) -> list[str]:
    help_text = (param.help or "").replace("|", "\\|").replace("\n", " ")
    if isinstance(param, click.Option):
        names = ", ".join([f"`{o}`" for o in param.opts + param.secondary_opts])
        if param.is_flag:
            kind = "flag"
            default = "false"
        else:
            metavar = param.metavar or param.type.name or "TEXT"
            names += f" {metavar}"
            kind = param.type.name or "TEXT"
            default = "—" if param.default in (None, ()) else str(param.default)
    else:
        names = f"`{param.metavar or param.name}`"
        if param.required:
            default = "必填"
        elif param.default in (None, ()) or str(param.default) == "Sentinel.UNSET":
            default = "—"
        else:
            default = str(param.default)
        kind = param.type.name or "TEXT"
    return [names, kind, default, help_text]


def _walk(cmd: click.Command, path: list[str], out: list[str]) -> None:
    params = list(getattr(cmd, "params", []))
    out.append(f"### `{_cmd_name(path)}`\n")
    help_text = getattr(cmd, "help", "") or ""
    if help_text:
        out.append(help_text.strip() + "\n")
    if params:
        out.append("| 参数 | 类型 | 默认 | 说明 |\n|---|---|---|---|")
        for p in params:
            if isinstance(p, click.Option) and p.name == "help":
                continue
            if isinstance(p, click.Option) and p.name == "version" and p.is_eager:
                continue
            row = _param_row(p)
            out.append("| " + " | ".join(row) + " |")
        out.append("")
    if isinstance(cmd, click.Group):
        for name in sorted(cmd.commands):
            sub = cmd.commands[name]
            _walk(sub, path + [name], out)


def build() -> str:
    out: list[str] = []
    out.append("# CLI-REFERENCE — jcc 作业手册（SOP）\n")
    out.append(
        "> 由 `scripts/gen_cli_reference.py` 从 Click 命令树内省生成命令表；"
        "改 CLI 后重跑本脚本。\n"
    )
    out.append("## 1. 入口与安装\n")
    out.append(
        "- 免安装运行：`./jcc.cmd <命令>`（仓库根，自动设置 `PYTHONPATH=src`）\n"
        "- 或：`PYTHONPATH=src python -X utf8 -m jcc_cli <命令>`\n"
        "- 安装后（可选）：`pip install -e .` → `jcc <命令>` 与 `jcc-mcp`\n"
    )
    out.append("## 2. 全局契约\n")
    out.append(
        "- 全局选项必须放在子命令前：`jcc --json comps --limit 3`\n"
        "- JSON 成功：`{\"ok\": true, ...service 字段}`；失败：`{\"ok\": false, \"error\": \"...\"}`\n"
        "- 退出码：`0` 成功；`1` 上游/数据错误（JccError）；`2` 用法错误（Click）\n"
        "- 缓存：默认写入 `%LOCALAPPDATA%\\jcc-cli\\cache`（可用 `JCC_CACHE_DIR` 改）；"
        "`--no-cache` 禁用、`--refresh` 强制刷新、`--cache-ttl N` 设置有效期；`JCC_NO_CACHE` 等价禁用\n"
        "- 默认赛季：`JCC_SET` 环境变量，缺省 19；`--set N` 覆盖\n"
        "- 版本口径：dataj `19.2d` 与官方 `19.19.4 S20` 分开返回，不合并\n"
    )
    out.append("## 3. 全部命令（内省自代码）\n")
    _walk(cli, ["jcc"], out)
    out.append("## 4. 场景 SOP\n")
    out.append(
        "### S1 确认环境可用\n"
        "- 触发：开工前、报错后先核对数据源。\n"
        "- 步骤：`jcc status` → 看三行状态；失败行看说明。\n"
        "- 判据：dataj 与 official 为 OK 即可用；maomi 失败不影响前两者，"
        "也可能是 UA/风控（稍后重试）。\n\n"
        "### S2 找当前版本强势阵容\n"
        "- 触发：想知道版本梯度或抄阵容。\n"
        "- 步骤：`jcc comps --limit 10` → 记下 S 级阵容 ID → `jcc comp <ID> --full`。\n"
        "- 判据：输出含 均排/前四/登顶/出场/样本、阵容码、核心海克斯/装备表。\n\n"
        "### S3 按手里棋子/装备反查阵容\n"
        "- 触发：已有主C或核心装，想找可转型阵容。\n"
        "- 步骤：`jcc explorer --hero 娑娜 --equip 蓝霸符`（可重复多个 `--hero/--equip/--trait/--hex`）。\n"
        "- 判据：输出 `样本/均排/前四/登顶` 与阵容表；结果太少时减少过滤条件或改用数字 ID。\n\n"
        "### S4 查官方阵容库与公告\n"
        "- 触发：需要官方阵容码/运营原文/版本改了什么。\n"
        "- 步骤：`jcc official lineups --share-code-only --limit 10` → `jcc official lineup <ID>`；\n"
        "  `jcc official news --limit 5` → `jcc official news-detail <iDocID>`；\n"
        "  `jcc official data champions 金克丝`（或 items/augments/traits）。\n"
        "- 判据：lineup 输出含 shareCode 与 hero_location/levelMap；公告正文为非空纯文本；\n"
        "  官方版本为 `19.19.4`（S20）。\n\n"
        "### S5 对照 maomi 静态页（分阶段海克斯/更新公告）\n"
        "- 触发：需要 maomi 视角的阵容排行或公告原文。\n"
        "- 步骤：`jcc maomi comps --tier T0`；`jcc maomi updates`；`jcc maomi update 19-2d`。\n"
        "- 判据：31 套阵容；9 条公告；正文含版本改动项。注意：只走 robots 允许的 `/jcc/` 静态页。\n\n"
        "### S6 给 AI 助手接入（MCP）\n"
        "- 触发：要让其他 AI/客户端调用这些数据。\n"
        "- 步骤：配置 stdio MCP 命令 `python -X utf8 -m jcc_cli.mcp`（需 `PYTHONPATH=仓库\\src`）"
        "或安装后直接用 `jcc-mcp`。\n"
        "- 判据：`initialize` 返回 `serverInfo.name=jcc`；`tools/list` 返回 17 个 `jcc_*` 工具；"
        "`tools/call jcc_status` 返回 `isError:false` 且含三个 source 状态。\n\n"
        "### S7 机器可读输出\n"
        "- 触发：脚本/pipeline 消费。\n"
        "- 步骤：一律 `jcc --json <命令>`，用 `jq` 或 Python 解析。\n"
        "- 判据：成功 `ok=true`，失败退出码 1 且 `ok=false`。\n"
        "\n"
        "### S8 看两个版本改了什么\n"
        "- 触发：版本更新后想结构化核对英雄/装备/羁绊/海克斯/机制的新增、移除与数值调整。\n"
        "- 步骤：`jcc changes`（当前版 vs 上一版）或 `jcc changes <FROM> <TO>`；"
        "按需加 `--category hero --keyword 安妮 --only nerf`。\n"
        "- 判据：每条带公告 id/版本数据与日期；方向/解析不确定的标「待确认」；"
        "公告无调整章节或缺失时输出「解析提示」，不生成解读/摘要/玩法建议。\n"
        "\n"
        "### S9 抽牌规律研究（只读，不预测）\n"
        "- 触发：要手动记录/导入商店序列并做统计检验；**不是**预测下一刷。\n"
        "- 步骤：`jcc draw-log add --session s1 --level 7 --slots \"A:4|B:1|C:2|D:3|E:2\"`"
        "（写 JSONL）；`jcc draw-log import <csv>`；`jcc --json draw-log analyze --file <数据>`。\n"
        "- 判据：输出含证据状态、样本量、多重检验与结论；合成数据只验证流程；"
        "真实样本未采集时不写有/无偏差结论。协议见 `research/draw-pattern/REPORT.md`。\n"
    )
    out.append("## 5. 错误码速查\n")
    out.append(
        "| 现象 | 含义 / 处置 |\n|---|---|\n"
        "| `HTTP 404: ...` | 资源/ID 不存在（如 comp 999999）或上游路径变了 |\n"
        "| `dataj 业务错误 code=...` | dataj 业务码非 200；重试或看 message |\n"
        "| `dataj 页面响应里没有 initialRows` | dataj 页面结构变更，需更新 `extract_initial_rows` |\n"
        "| `网络错误 ...` | 超时/连接失败，已自动重试 2 次；检查网络或稍后再试 |\n"
        "| `maomi 只允许访问 /jcc/ 静态页` | 违反 robots 的路径被代码层拦截 |\n"
        "| MCP `-32601` | method 不存在；`-32602` | 工具名/参数错误；工具执行失败看 `result.isError=true` |\n"
        "| MCP 工具返回 `错误: ...` | 上游失败，按对应 CLI 命令同样排查 |\n"
    )
    out.append("## 6. 坑表\n")
    out.append(
        "- dataj `comp` 类接口缺 `gameVersion` 会 400；explorer 用 `version` 字段。\n"
        "- dataj 检索器返回 HTTP 201 但 body `code=200`，不要按 HTTP 200 判断成功。\n"
        "- dataj 的 `/hero`、`/equip`、`/hex`、`/trait` 统计没有 JSON API，只能解析 SSR `initialRows`。\n"
        "- 同名英雄在 dataj 可能有多行（如娑娜 6 个 heroId）；按名字过滤时工具取 sampleCount 最大的一行，"
        "要精确指定请传数字 ID。\n"
        "- maomi 需要浏览器 UA；裸 curl 会 403。\n"
        "- datatft 未接入（探测期间触发 IP 风控，提示约 1h56m 解封）。\n"
    )
    return "\n".join(out) + "\n"


if __name__ == "__main__":
    target = ROOT / "CLI-REFERENCE.md"
    # 固定写 LF，避免 Windows 文本模式把整个文件转成 CRLF。
    target.write_bytes(build().encode("utf-8"))
    print(f"wrote {target}")
