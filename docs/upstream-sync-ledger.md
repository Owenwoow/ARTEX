# 上游同步账本（Upstream Sync Ledger）

本仓库（`Owenwoow/ARTEX`）为基于上游开源项目 `BaaRai/ARTEX` 独立演进的中文维护版。
我们**不做全量 `git merge upstream/main`**，而是以本文件为唯一状态真相，定期由 Agent 对照 `baseline_commit..upstream/main` 进行语义级分诊与选择性移植。

---

## 当前同步基线（Machine-Readable Header）

```yaml
upstream_repo: https://github.com/BaaRai/ARTEX.git
upstream_branch: upstream/main
baseline_commit: ffca91ccf2c2cb0382546226de43335e00419d06
baseline_summary: "feat(traffic): stop sterile path sweeps and back off on rate limits (#2045)"
last_synced_at: 2026-12-24
```

---

## 本地刻意分叉清单（Local Divergences）

Agent 在评估任何上游变更前**必须先阅读本清单**，严禁让上游同步覆盖或破坏以下自研决策：

1. **简体中文为第一公民（默认全链路中文）**
   - 二进制入口（`cmd/artex/main.go`）、`Dockerfile`、`start.sh`、`start.bat`、`docker-compose.yml`、`.env.example` 均默认激活 `ARTEX_OUTPUT_LANG=zh-CN`；仅显式设 `ARTEX_OUTPUT_LANG=en` 时回退英文。
   - 中文外挂层位于：`agent/locale_zh.go`、`report/i18n_zh.go`、`sidequestion/locale_zh.go`、`server/locale_zh.go`、`intercept/locale_zh.go`。
   - 上游若新增 Agent 角色、Prompt 模板、英文锁死语句（如 `Write in English`）、报告字段或系统步骤文案，同步时必须同步补齐中文适配。
2. **独立精简中文 README**
   - `README.md` 为本项目的精简中文安装与变更说明；上游对原版 `README.md` / `README.id.md` / `INSTALL*.md` 的纯文案修改默认跳过（除非涉及重要新参数或破坏性变更，再按需摘录核心条目）。
3. **原生 Linux 部署、实时调试与项目专属开发技能**
   - `scripts/deploy-systemd.sh`、`scripts/dev-linux.sh`、`scripts/release-local.sh`、`scripts/air.toml` 以及 `.agents/skills/artex-dev-deploy/` 为本项目自有开发运维资产，不与上游文件冲突。
4. **同步机制与辅助脚本**
   - `docs/upstream-sync-ledger.md`、`scripts/check-upstream-zh.ps1`、`scripts/check-upstream-zh.sh` 属于本仓库自有资产。

---

## 历史同步决策记录（Sync Decisions）

状态约定：`adopted`（直接移植）｜`adapted`（语义重写接入）｜`skipped`（明确跳过，后续不再重复建议）

| 审阅日期 | 上游范围 / Commit / PR | 主题摘要 | 决策 | 说明 / 对应本地 Commit |
| --- | --- | --- | --- | --- |
| 2026-12-24 | `<= ffca91cc` (`#2045`) | 独立演进初始基线 | `adopted` | 初始全量对齐至 `ffca91cc`，随后建立中文第一公民与独立维护体系 |
