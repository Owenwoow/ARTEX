# ARTEX（中文独立维护版）

基于开源项目 [BaaRai/ARTEX](https://github.com/BaaRai/ARTEX) 独立演进的自主渗透测试平台（Go 单二进制 + 内嵌 Next.js 前端 + PostgreSQL），面向中文渗透测试工作流深度适配，默认以**简体中文**输出每一步规划、执行过程与最终报告，并通过独立同步账本按需引入上游高价值更新。

> 本项目遵循原仓库 **AGPL-3.0** 协议，完整保留 [LICENSE](LICENSE) 与上游版权声明。

---

## 相对原版做了哪些改动

1. **全链路默认简体中文（无需额外配环境变量）**
   - **二进制与容器入口默认开启 `zh-CN`**：无论使用 Docker Compose、`docker run`、`install.sh`、`start.sh` 还是 `systemd`，开箱即为中文输出；如需临时切回英文对比，显式设置 `ARTEX_OUTPUT_LANG=en` 即可。
   - **中文渗透测试报告与导出**：单漏洞详细报告正文（`reporter` Agent）直接撰写简体中文章节（概述、影响与危害、量化影响、受影响范围、复现步骤、证据、PoC、根因分析、修复建议），同时保留原始抓包 `evidence_quotes` 原文以确保自动核验通过；任务总报告、漏洞汇总、单漏洞导出、CSV 表头、资产类型名称及覆盖率缺口全部中文化。
   - **每一步执行过程与审批说明中文化**：目标拆解、每轮规划、Worker 思考/事实/发现/复测、强制收尾、记忆压缩、侧边问答、后端系统步骤事件（轮次标题、排队/超时/预算结算、防循环转向与人工介入提示）以及拦截审批裁判理由均适配简体中文（同时保留工具名、JSON 键、枚举值、`DEBRIEF` 结构头与原始流量不变）。
2. **原生 Linux 一键部署脚本**
   - 新增 [`scripts/deploy-systemd.sh`](scripts/deploy-systemd.sh)，一条命令在原生 Linux 上创建独立 PostgreSQL 库、符合 `uid 10001` 隔离自检要求的 `/opt/<service>` 目录、编译单二进制并注册开机自启 `systemd` 服务，适合小磁盘或直接复用宿主机工具链的环境。
3. **独立演进与上游选择性同步机制**
   - 新增 [`docs/upstream-sync-ledger.md`](docs/upstream-sync-ledger.md) 记录对应的上游基线 Commit、本地刻意分叉清单与历史同步决策，配合 [`scripts/check-upstream-zh.ps1`](scripts/check-upstream-zh.ps1) / [`scripts/check-upstream-zh.sh`](scripts/check-upstream-zh.sh) 与本机 Agent Skill，按需筛选并语义移植上游修复或新特性，不再受限于强制全量 merge。

---

## 安装与部署

### 方式一：Docker Compose 部署（推荐，含完整沙箱与工具镜像）

需要安装 Docker Engine + Compose v2 + buildx（建议磁盘剩余空间 ≥ 15 GB）：

```bash
git clone https://github.com/Owenwoow/ARTEX.git
cd ARTEX
./install.sh
```

选择 **1) All-Docker install**，脚本会自动生成 `.env`（默认已含 `ARTEX_OUTPUT_LANG=zh-CN`）、构建镜像并启动。

若需从局域网其他机器访问，在 `.env` 中设置：

```dotenv
ARTEX_BIND_ADDR=0.0.0.0
```

然后执行 `docker compose up -d artex`。

### 方式二：Linux 原生单二进制 + systemd 部署（轻量、省磁盘）

需要 Ubuntu/Debian Linux，已安装 **Go ≥ 1.26**、**Node.js ≥ 20.9（推荐 22 LTS）**、**PostgreSQL 16+** 和 **rsync**：

```bash
git clone https://github.com/Owenwoow/ARTEX.git
cd ARTEX

# 默认部署到 /opt/artex，监听 0.0.0.0:8787（代理 127.0.0.1:8788）
./scripts/deploy-systemd.sh

# 如需指定端口、服务名或与旧实例并行运行：
SERVICE=artex-v2 PORT=8790 PROXY_PORT=8791 ./scripts/deploy-systemd.sh
```

> 若使用国内网络拉取 Go 工具链/依赖较慢，可先执行 `go env -w GOPROXY=https://goproxy.cn,direct`。

### 方式三：手动源码编译运行

```bash
cd web && npm ci --ignore-scripts && npm run build:static && cd ..
mkdir -p server/webui/dist && cp -r web/out/. server/webui/dist/
CGO_ENABLED=0 go build -tags embedui -o artex ./cmd/artex
cp config.example.json config.json   # 填写 PostgreSQL 连接信息
sudo ./start.sh -addr 0.0.0.0:8787 -proxy 127.0.0.1:8788
```

---

## 首次登录与常用配置

1. **初始化管理员密码**：启动后访问 `http://<你的IP>:<端口>/setup`，查看控制台日志中的一次性 `Setup token` 完成初始化：
   - Docker 部署：`docker compose logs artex | grep "Setup token"`
   - systemd 部署：`sudo grep "Setup token" /opt/<服务名>/<服务名>.log`
2. **配置大模型**：登录后进入 **系统 → LLM** 添加 Anthropic / OpenAI 兼容接口或本地 Ollama。
3. **中英文输出切换**：
   - 默认无需配置即为简体中文（`zh-CN`）；
   - 如需切换回上游英文输出，设置环境变量 `ARTEX_OUTPUT_LANG=en` 并重启服务。

---

## 维护、Linux 实时调试与上游同步

- **Linux 虚拟机实时调试与本地发布**（配合项目专属技能 `.agents/skills/artex-dev-deploy/SKILL.md`）：
  ```bash
  ./scripts/dev-linux.sh start     # 启动热重载调试栈：前端 :3000 (HMR) + 后端 :8792 (air)
  ./scripts/dev-linux.sh stop      # 停止调试栈（不影响正式服务）
  ./scripts/release-local.sh       # 编译内嵌单二进制并原子发布至正式 systemd 服务
  ```
- 同步账本与本地分叉清单见 [`docs/upstream-sync-ledger.md`](docs/upstream-sync-ledger.md)。
- 拉取上游参考提交（仅只读 fetch，不做全量 merge）：
  ```bash
  git remote add upstream https://github.com/BaaRai/ARTEX.git   # 首次配置
  git remote set-url --push upstream DISABLE                     # 防止误推到上游
  git fetch upstream
  ```
- 之后使用本机 Agent 的 `artex-upstream-sync` Skill 对比 `baseline_commit..upstream/main`，按价值分诊并选择性移植。
