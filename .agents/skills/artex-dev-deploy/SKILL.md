---
name: artex-dev-deploy
description: ARTEX 项目专属的开发、Linux 实时调试与正式发布技能。在开发新功能、修改前后端代码或内容、于 Linux 虚拟机（:3000/:8792）实时热调试验证，以及将完成后的版本编译同步发布到 Linux 正式服务（artex-v2 :8790）时使用。
---

# ARTEX 专属开发与 Linux 同步发布工作流（artex-dev-deploy）

本技能是 ARTEX 项目的独立开发与交付规范，覆盖**代码开发 → Linux 实时热调试 → 自动化测试 → 正式服务原子发布**全链路。

---

## 一、环境拓扑与安全红线

| 环境 | 路径 | 端口 / 代理 | PostgreSQL 库 | 角色与规则 |
| --- | --- | --- | --- | --- |
| **Linux 正式运行环境** | `/opt/artex-v2`（`artex-v2.service`） | `0.0.0.0:8790` / `127.0.0.1:8791` | `artex_v2` | 生产服务（`root` 启动 + `uid 10001` 完整隔离）；**严禁直接手改 `/opt/artex-v2/data`、`keys`、`config.json`** |
| **Linux 实时调试环境** | `/home/owen/artex-dev` | 前端 `0.0.0.0:3000`<br>后端 `0.0.0.0:8792`（代理 `127.0.0.1:8793`） | `artex_dev` | 独立开发库与热重载环境（`next dev` + `air`），随时启停，不污染正式任务与数据 |
| **Windows 控制机（可选）** | `e:\Projects\artex\ARTEX` | 无本地渲染 | 无 | 如在 Windows 侧修改代码，同步至 Linux 端调试与编译，**不在 Windows 执行前端页面预渲染调试** |

**必须遵守的 5 条红线：**
1. **严格隔离两类技能目录**：本项目开发/运维技能固定位于 `.agents/skills/`；仓库根目录的 `skills/` 是 ARTEX 渗透测试 Agent 的安全手册，**严禁将开发运维技能写入 `skills/`**。
2. **绝不在 Windows 做效果预渲染调试**：所有界面效果预览与接口调试均直接在 Linux 虚拟机的 `:3000`（`next dev` HMR）和 `:8792`（`air` 热重载）完成。
3. **守护简体中文第一公民契约**：
   - 二进制与容器入口默认 `ARTEX_OUTPUT_LANG=zh-CN`；
   - 新增或改动 Prompt、Agent 角色、报告导出字段、系统步骤事件或拦截审批文案时，必须同步维护 `*_zh.go` 中文外挂层与前端 `web/src/i18n/locales/zh-CN.json`，同时确保不破坏上游英文单测与结构解析器（如 `DEBRIEF` 键名、`evidence_quotes` 原文、审批三段式解析）。
4. **发布必须经原子替换与验活**：只通过 `./scripts/release-local.sh` 更新 `/opt/artex-v2`（先编译、再 `mv -f` 原子替换二进制、同步 `skills/` 与 `wordlists/` 权限 `root:root 0755/0644`、重启 `artex-v2.service`、校验 `/api/health` 与 `[isolation] self-test passed`）。
5. **Git 边界与自动提交推送**：按用户对本项目的明确预设授权，每次完成代码/内容更新、测试与发布验收通过后，自动整理规范 `git commit`（**严禁添加任何 AI 署名**）并执行 `git push origin main` 推送至独立仓库 `Owenwoow/ARTEX`；严禁向只读 `upstream` 推送，严禁对 `main` 执行 `--force`。

---

## 二、标准 5 步开发与发布流程

### 步骤 1：识别当前工作环境

判断当前 Agent 是在 **Linux 虚拟机内（Remote-SSH 直接打开 `/home/owen/artex-dev`）** 运行，还是在 **Windows 本机（`e:\Projects\artex\ARTEX`）** 运行：
- **Linux 模式（主推）**：直接在 `/home/owen/artex-dev` 编辑代码、启动调试、跑测试、执行发布。
- **Windows 协作模式**：编辑 `e:\Projects\artex\ARTEX` 后，先将代码增量同步到 `192.168.200.132:/home/owen/artex-dev`（排除 `.git`、`web/node_modules`、`web/.next`、`web/out`、`data`、`keys`、`config.json`、`tmp`），由 Linux 端实时热重载调试与发布。

先确认工作区干净或明确当前未提交改动（`git status -sb`），确认不要误动正式服务 `/opt/artex-v2`。

### 步骤 2：实施代码与内容改动

按需求修改对应模块，并同步核查：
- **改后端 Go 代码**（`agent/`、`server/`、`report/`、`intercept/`、`cmd/` 等）：
  - 如新增用户可见文案或提示词，同步更新对应 `locale_zh.go` / `i18n_zh.go`；
  - 补充或更新对应 `*_test.go`。
- **改前端代码**（`web/src/`）：
  - 所有可见文案走 `t("...")`，并在 `web/src/i18n/locales/zh-CN.json`（以及其他 locale 字典）补齐对应键；
  - 跑 `cd web && npm run test:i18n` 确认无缺失/重复 key。
- **仅改渗透技能或字典**（`skills/`、`wordlists/`）：
  - 保持文件权限规范，不写入任何明文密钥。

### 步骤 3：在 Linux 虚拟机实时热调试验证

所有效果直接在 Linux 虚拟机内验证，不在 Windows 预渲染：

```bash
cd /home/owen/artex-dev

# 1. 启动全栈实时调试（前端 :3000 HMR + 后端 :8792 air 自动重编译，连独立库 artex_dev）
./scripts/dev-linux.sh start

# 2. 查看调试服务状态与日志
./scripts/dev-linux.sh status
./scripts/dev-linux.sh logs

# 可选模式：
# - 仅调前端 UI（直接反代到正式 8790 后端查看真实数据）：
DEV_FRONTEND_ONLY=1 ./scripts/dev-linux.sh start
# - 仅调后端 Go 接口/Agent（不起前端）：
DEV_BACKEND_ONLY=1 ./scripts/dev-linux.sh start
# - 前台运行（Ctrl-C 一键退出）：
./scripts/dev-linux.sh fg
```

验证地址（直接从 Windows 浏览器访问）：
- 实时调试界面：`http://192.168.200.132:3000`
- 调试后端健康检查：`http://192.168.200.132:3000/api/health` 或 `http://192.168.200.132:8792/api/health`

调试结束后如需释放内存与端口，随时停止调试栈（不影响 `8790` 正式服务）：
```bash
./scripts/dev-linux.sh stop
```

### 步骤 4：Linux 端自动化测试

发布前在 Linux `/home/owen/artex-dev` 中执行对应测试（全部绿灯后才允许发布）：

```bash
cd /home/owen/artex-dev

# 1. 受影响的 Go 单元测试（至少覆盖本次改动包及中文核心包）
go test ./cmd/artex ./report ./sidequestion ./intercept ./agent
go test ./server -run 'TestServerLocale'

# 2. 若改动了前端：运行 i18n 校验与静态构建检查
(cd web && npm run test:i18n)
```

### 步骤 5：正式同步发布到 Linux 生产服务（`:8790` `artex-v2`）

开发与调试验收完成后，在 Linux `/home/owen/artex-dev` 中一键发布到正式服务 `/opt/artex-v2`（`artex-v2.service`）：

```bash
cd /home/owen/artex-dev

# 完整发布（含前端静态构建 + Go 单二进制编译 + 原子替换 + 重启 + 验活）
./scripts/release-local.sh

# 若本次仅改了 Go 后端、前端 web/ 未变动，可跳过前端重建加速发布（约 15 秒）：
SKIP_FRONTEND=1 ./scripts/release-local.sh

# 若本次仅改了 skills/ 或 wordlists/，可只同步内容目录：
CONTENT_ONLY=1 ./scripts/release-local.sh
```

**发布后必查 3 项验收：**
1. `systemctl is-active artex-v2` 为 `active`；
2. `curl -fsS http://127.0.0.1:8790/api/health` 返回 `{"ok":true}`；
3. `sudo tail -n 30 /opt/artex-v2/artex-v2.log` 确认版本号与 `[isolation] self-test passed` 正常输出。

---

## 三、自动提交与推送 GitHub（验收通过后自动执行）

完成步骤 4（测试通过）与步骤 5（正式服务 `8790` 发布验活通过）后，自动执行 Git 提交与推送：

1. **检查变更范围**：执行 `git status -sb` 与 `git diff --stat`，确认无临时文件、明文密钥或 `config.json` / `keys/` / `data/` 混入暂存区。
2. **规范提交（严禁 AI 署名）**：按 Conventional Commits 风格提交（如 `feat(...)`、`fix(...)`、`docs(...)`），不写 `Co-Authored-By` 等任何 AI 署名。
3. **推送至独立仓库 `origin/main`**：
   - 在具备 GitHub 连通性与凭据的环境（如 Windows 本机，或已启用 SSH Agent Forwarding / 代理的 Linux）：直接执行 `git push origin main`。
   - 若在 Linux Remote-SSH 中因无 GitHub 网络或无推送凭据导致 `git push` 失败：**保留 Linux 本地 commit**，如实汇报推送受阻原因，并在 Windows 端拉回该提交后执行 `git push origin main`（绝不把私钥写入仓库）。
4. **最终汇报**：清晰列出修改的文件、调试与测试结果、正式服务 `8790` 当前版本与健康状态、Git Commit SHA 与推送结果、以及磁盘剩余空间（低于 2 GB 时主动提醒）。
