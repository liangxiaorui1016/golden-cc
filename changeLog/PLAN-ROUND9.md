# 第 9 轮：仓库清理 + 过程文件归档

## A. worktree 与已合并分支
- `git worktree list` 现有 7 个额外 worktree（golden-cc-wt-board/detail/f03/f17/integration/predict/video），全部干净且分支已合入 main。
- 逐个 `git worktree remove --force <path>`，之后 `git worktree prune`，确认对应目录已消失。
- 删除已合并的本地分支：`feat/board-hex`、`feat/detail-layout`、`feat/f03-changes`、`feat/f17-draw-research`、`feat/media-video`、`research/predict-mechanism`、`tickets/integration`、`feat/artwork-prewarm`、`feat/tier-badge-v2`。保留 `main`。

## B. 过程文件归档到 `纯之log/`（仓库根目录，名字照用户原话）
- 新建 `E:\workspace\golden-cc\纯之log\`。
- `git mv desktop/PLAN-*.md 纯之log/`（13 个：PLAN-ROUND7、PLAN-ROUND8、PLAN-TOOLS、PLAN-TOOLS-ROUND2..6、PLAN-UI-ROUND2..6，加本轮 PLAN-ROUND9）。
- `mv refs 纯之log/refs`（未跟踪的参考图 + MANIFEST，随后 `git add` 一起提交）。
- 写 `纯之log/README.md` 一句话说明：每轮迭代的计划与参考图存档。

## C. 删除中间产物（只删这些）
- `desktop/tmp/`（10M：round7 截图、check/test 日志、临时截图）
- `desktop/.nsh/`（6M 构建缓存，nsh 会重建）
- `.pytest_cache/`、`src/jcc_cli/__pycache__/`、`src/jcc_cli/sources/__pycache__/`、`tests/__pycache__/`
- 保留：`.venv/`（jcc CLI 运行环境）、`.alma-snapshots/`（Alma 管理，不碰）、`desktop/assets/`、所有源码与测试、DESIGN.md / README.md / TEST.md / CLI-REFERENCE.md。

## D. 验证与收尾
- `git worktree list` 只剩主工作树；`git branch` 只剩 main；`ls desktop` 无 PLAN-* 与 tmp；`ls 纯之log` 有 13 个 PLAN + refs + README。
- `cd desktop && nsh check` 0 错。
- `git status --short` 只剩本次移动/新增的变更，无残留垃圾。
- 提交（我在审核后统一 commit + push，子代理不要自己提交/推送）。
