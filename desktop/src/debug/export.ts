import { signal } from "nsh";
import { mkdir, readFile, unlink, writeFile } from "fs/promises";
import process from "process";
import { annotations, screenKey, type Annotation } from "./store";
import { DEV_APP_DIR, NSH_PORT } from "./mode";
import {
  buildIndexMarkdown,
  buildScreenMarkdown,
  fileNameFor,
  navLabelFor,
  screenTitleOf,
  type CaptureMeta,
  type TreeNode,
} from "./export-shared";

export const exporting = signal(false);

const ATTACH_TIMEOUT_MS = 40000;
const POLL_INTERVAL_MS = 400;

interface Capture {
  texts: string[];
  tree: TreeNode[];
}

function pad2(n: number): string {
  return n.toString().padStart(2, "0");
}

async function gitInfo(): Promise<{ hash: string; branch: string }> {
  const fallback = { hash: "unknown", branch: "unknown" };
  try {
    const hash = await process.run("git", ["-C", DEV_APP_DIR, "rev-parse", "--short", "HEAD"], { timeoutMs: 10000 });
    const branch = await process.run("git", ["-C", DEV_APP_DIR, "rev-parse", "--abbrev-ref", "HEAD"], { timeoutMs: 10000 });
    return {
      hash: hash.stdout.trim() || "unknown",
      branch: branch.stdout.trim() || "unknown",
    };
  } catch {
    return fallback;
  }
}

export function exportSummary(): { total: number; open: number; done: number } {
  const list = annotations();
  return {
    total: list.length,
    open: list.filter((a) => a.status === "open").length,
    done: list.filter((a) => a.status === "done").length,
  };
}

async function writeLastError(message: string, stderrTail: string) {
  const body = stderrTail.trim() ? `${message}\n--- stderr ---\n${stderrTail.trim()}` : message;
  await writeFile(`${DEV_APP_DIR}\\.review\\last-error.txt`, body).catch(() => {});
}

function captureScript(label: string, pngPath: string | null, jsonPath: string | null): string {
  const lines = [`await app.press("role:button[${label}]");`, `await app.wait(900);`];
  if (pngPath && jsonPath) {
    lines.push(
      `const texts = await app.texts();`,
      `const tree = await app.layoutTree();`,
      `await app.window("main").screenshot(${JSON.stringify(pngPath)});`,
      `const fs = await import("fs/promises");`,
      `await fs.writeFile(${JSON.stringify(jsonPath)}, JSON.stringify({ texts, tree }));`,
    );
  }
  lines.push(`console.log("X:capture-ok");`);
  return lines.join("\n");
}

async function runAttach(label: string, pngPath: string | null, jsonPath: string | null): Promise<{ ok: boolean; stderrTail: string; note: string }> {
  let stderrTail = "";
  const exit = { ok: false, note: null as string | null };
  let child: ReturnType<typeof process.spawn>;
  try {
    child = process.spawn("nsh", ["test", `--attach=${NSH_PORT}`], { stdin: "pipe", lines: true, cwd: DEV_APP_DIR, timeoutMs: ATTACH_TIMEOUT_MS });
  } catch (e) {
    return { ok: false, stderrTail: "", note: `抓取进程启动失败：${(e as Error).message}` };
  }
  child.on("stderr", (line: string) => {
    stderrTail = `${stderrTail}\n${line}`.slice(-800);
  });
  child.on("exit", (result) => {
    exit.ok = result.code === 0;
    exit.note = result.error || (result.signal ? `子进程被 ${result.signal} 结束` : `子进程退出 code=${result.code ?? "null"}`);
  });
  child.write(captureScript(label, pngPath, jsonPath));
  child.end();
  const deadline = Date.now() + ATTACH_TIMEOUT_MS + 5000;
  for (;;) {
    await new Promise((resolve) => setTimeout(resolve, POLL_INTERVAL_MS));
    if (exit.note !== null) break;
    if (Date.now() > deadline) {
      child.kill();
      return { ok: false, stderrTail, note: "抓取超时" };
    }
  }
  const ok = exit.ok && stderrTail.includes("X:capture-ok");
  return { ok, stderrTail, note: ok ? "" : exit.note ?? "抓取未完成" };
}

export async function runExport(): Promise<string> {
  const list = annotations();
  if (list.length === 0) throw new Error("当前没有批注");
  if (exporting()) throw new Error("正在导出");
  exporting.set(true);
  try {
    const now = new Date();
    const stamp = `${now.getFullYear()}-${pad2(now.getMonth() + 1)}-${pad2(now.getDate())}_${pad2(now.getHours())}${pad2(now.getMinutes())}`;
    const display = `${now.getFullYear()}-${pad2(now.getMonth() + 1)}-${pad2(now.getDate())} ${pad2(now.getHours())}:${pad2(now.getMinutes())}`;
    const git = await gitInfo();
    const relDir = `.review/history/${stamp}_${git.hash}`;
    const outDir = `${DEV_APP_DIR}\\${relDir.replace(/\//g, "\\")}`;
    await mkdir(outDir, { recursive: true });
    const meta: CaptureMeta = { hash: git.hash, branch: git.branch, display };

    const groups = new Map<string, Annotation[]>();
    for (const a of list) {
      const group = groups.get(a.screen);
      if (group) group.push(a);
      else groups.set(a.screen, [a]);
    }

    const restoreScreen = screenKey();
    const rows: { title: string; screen: string; png: string; md: string; count: number }[] = [];
    const skipped: string[] = [];
    let failed: string | null = null;
    for (const [screen, group] of groups) {
      const label = navLabelFor(screen);
      if (!label) {
        skipped.push(`${screenTitleOf(group[0])}（${screen}）`);
        continue;
      }
      const pngName = `${fileNameFor(screen)}.png`;
      const pngPath = `${outDir}\\${pngName}`;
      const jsonPath = `${DEV_APP_DIR}\\.review\\capture-${fileNameFor(screen)}.json`;
      try {
        const result = await runAttach(label, pngPath, jsonPath);
        if (!result.ok) throw new Error(`${result.note}${result.stderrTail.trim() ? `：${result.stderrTail.trim().split("\n").pop()}` : ""}`);
        const raw = await readFile(jsonPath, "utf8");
        const capture = JSON.parse(raw) as Capture;
        if (!Array.isArray(capture.tree) || capture.tree.length === 0) throw new Error("layoutTree 为空");
        await writeFile(`${outDir}\\${fileNameFor(screen)}.md`, buildScreenMarkdown(group, capture.tree, capture.texts ?? [], meta));
        rows.push({ title: screenTitleOf(group[0]), screen, png: pngName, md: `${fileNameFor(screen)}.md`, count: group.length });
      } catch (e) {
        failed = `${screenTitleOf(group[0])}：${(e as Error).message.slice(0, 160)}`;
      } finally {
        await unlink(jsonPath).catch(() => {});
      }
      if (failed) break;
    }

    if (failed === null && rows.length > 0) {
      const restoreLabel = navLabelFor(restoreScreen);
      if (restoreLabel) await runAttach(restoreLabel, null, null);
      const summary = {
        total: list.length,
        open: list.filter((a) => a.status === "open").length,
        done: list.filter((a) => a.status === "done").length,
      };
      await writeFile(`${outDir}\\index.md`, buildIndexMarkdown(rows, summary, meta, skipped));
      return `${relDir}/`;
    }
    const message = failed ?? "没有可导出的界面";
    await writeLastError(`导出失败：${message}`, "");
    throw new Error(message);
  } finally {
    exporting.set(false);
  }
}
