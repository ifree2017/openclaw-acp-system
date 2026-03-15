# OpenClaw 使用指南

## 1. OpenClaw 概述

OpenClaw 是一个 AI 驱动的软件自动化开发系统，通过多 Agent 协作完成项目开发。

### 核心组件

| 组件 | 描述 |
|------|------|
| **Gateway** | 核心编排引擎，管理 Agent 连接、任务分发、会话管理 |
| **Agents** | 执行具体任务的 AI Agent（8个预设） |
| **Web UI** | Go 后端 + 前端，管理工作流 |
| **Gitea** | 代码托管仓库 |

## 2. 快速开始

### 2.1 启动所有服务

```bash
# 启动 Docker 服务
docker-compose up -d

# 查看服务状态
docker-compose ps
```

### 2.2 批准 Agent 配对（首次启动）

```bash
# 首次启动后需要批准待定的 Agent 设备
./scripts/approve-pending-devices.sh
```

### 2.3 启动 Web 后端

```bash
cd web_go

# 方式一：使用环境变量
ROOT_DIR=/home/tang/openclaw \
PORT=5001 \
GATEWAY_URL=http://localhost:18789 \
GATEWAY_WS=ws://localhost:18789 \
OPENCLAW_GATEWAY_TOKEN=84ec668c3406c167dc7ca508dbda748938f5fc5dcc9d9d0b \
GITEA_URL=http://localhost:3000 \
GITEA_USER=tang \
GITEA_PASSWORD=12345678 \
./openclaw-web

# 方式二：使用 .env 文件
source ../.env
ROOT_DIR=/home/tang/openclaw PORT=5001 ./openclaw-web
```

### 2.4 访问 Web UI

```
http://localhost:5001
```

## 3. Gateway 登录与配置

### 3.1 Gateway Token

Token 已配置在 `.env` 文件中：
```
OPENCLAW_GATEWAY_TOKEN=84ec668c3406c167dc7ca508dbda748938f5fc5dcc9d9d0b
```

### 3.2 Gateway Web UI

Gateway 提供 Web 控制台，但需要通过 OpenClaw CLI 访问：

```bash
# 需要在宿主机安装 OpenClaw CLI
# 然后运行：
openclaw dashboard
```

或者直接访问 Gateway API：

```bash
# 健康检查
curl http://localhost:18789/health

# 获取 Agent 列表
curl -X POST http://localhost:18789/tools/invoke \
  -H "Authorization: Bearer 84ec668c3406c167dc7ca508dbda748938f5fc5dcc9d9d0b" \
  -H "Content-Type: application/json" \
  -d '{"name":"agents_list","parameters":{}}'
```

### 3.3 配置模型

模型配置在 `config/openclaw.json` 中：

```json
{
  "models": {
    "providers": {
      "minimax": {
        "baseUrl": "https://api.minimaxi.com/v1",
        "apiKey": "${MINIMAX_API_KEY}",
        "models": [
          {
            "id": "MiniMax-M2.5",
            "name": "MiniMax M2.5 Coding",
            "reasoning": true
          }
        ]
      }
    }
  }
}
```

API Key 配置在 `.env` 中：
```
MINIMAX_API_KEY=sk-cp-xxx
```

## 4. Agent 管理

### 4.1 预设 Agent

| Agent | Session | Capabilities | 说明 |
|-------|---------|-------------|------|
| agent:requirement | agent:requirement | requirement,analysis | 需求分析 |
| agent:arch | agent:arch | architecture,design | 架构设计 |
| agent:design | agent:design | design,detailed-design | 详细设计 |
| agent:coding | agent:coding | coding,programming | 通用编码 |
| agent:web | agent:web | web,frontend | Web 前端 |
| agent:android | agent:android | android,mobile | Android 开发 |
| agent:test | agent:test | testing,qa | 测试 |
| agent:release | agent:release | release,cicd | 发布运维 |

### 4.2 查看 Agent 状态

```bash
# 通过 Gateway API
curl -X POST http://localhost:18789/tools/invoke \
  -H "Authorization: Bearer 84ec668c3406c167dc7ca508dbda748938f5fc5dcc9d9d0b" \
  -H "Content-Type: application/json" \
  -d '{"name":"agents_list","parameters":{}}'

# 通过 Web UI
# 访问 http://localhost:5001 → Agents 标签页
```

### 4.3 批准待定设备

首次启动 Agent 后，需要批准配对：

```bash
./scripts/approve-pending-devices.sh
```

或者手动批准：

```bash
# 查看待定设备
docker exec openclaw-gateway openclaw devices list

# 批准指定设备
docker exec openclaw-gateway openclaw devices approve <UUID>
```

## 5. 工作流

### 5.1 创建工作流

通过 Web UI 创建：
1. 访问 http://localhost:5001
2. 点击 "New Workflow" 标签
3. 选择模板（Default/Fast/Full）
4. 输入需求描述
5. 点击 "Start Workflow"

### 5.2 模板说明

**Default (6 阶段)**:
```
requirement → arch → design → coding → test → release
    └──────────────┬────────────────────────────┘
                   └──────────┬───────────────────┘
```

**Fast Track (3 阶段)**:
```
requirement → coding → release
```

### 5.3 监控工作流

```bash
# 查看工作流输出
ls -la runs/<workflow-id>/

# 查看 Docker 日志
docker-compose logs -f agent-requirement
docker-compose logs -f agent-coding
```

## 6. 后续优化

### 6.1 已完成

- [x] Go 后端替换 Python Flask
- [x] 自定义 Agent 能力管理
- [x] Agent 能力 UI（横排网格、选择、编辑）
- [x] 优化自动刷新逻辑

### 6.2 待实现

- [ ] **WebSocket 实时状态** - 推送工作流状态更新
- [ ] **多任务并行** - 同一工作流中不依赖的 stage 并行执行
- [ ] **Agent 协作** - Agent 之间通信和共享上下文
- [ ] **CI/CD 集成** - 工作流完成后自动触发 CI/CD
- [ ] **自定义模板** - 用户创建自己的工作流模板
- [ ] **Gitea 自动创建仓库** - 工作流启动时自动创建 Gitea 仓库
- [ ] **日志增强** - 更详细的执行日志
- [ ] **错误重试策略** - 智能重试失败的任务

### 6.3 优化建议

1. **Gateway 高可用**
   - 配置多个 Gateway 实例
   - 使用负载均衡

2. **Agent 扩展**
   - 添加更多专业领域的 Agent
   - 支持 Agent 动态注册

3. **监控告警**
   - 集成 Prometheus metrics
   - 失败告警通知

4. **安全性**
   - API Token 管理
   - 仓库访问权限控制

## 7. 常见问题

### Q: Gateway 显示红色无法连接
A: 
```bash
# 检查 Gateway 是否运行
docker-compose ps

# 检查 Gateway 健康
curl http://localhost:18789/health
```

### Q: Agent 未连接
A:
```bash
# 批准待定设备
./scripts/approve-pending-devices.sh

# 查看 Agent 日志
docker-compose logs agent-requirement
```

### Q: 模型调用失败
A:
```bash
# 检查 API Key 配置
docker exec openclaw-gateway env | grep MINIMAX
```

### Q: Web UI 无法访问
A:
```bash
# 检查后端是否运行
curl http://localhost:5001/health

# 查看后端日志
tail -f /tmp/openclaw-web.log
```

## 8. 相关文件

| 文件 | 说明 |
|------|------|
| `.env` | 环境变量（Token、API Key） |
| `config/openclaw.json` | OpenClaw 配置 |
| `docker-compose.yml` | Docker 服务定义 |
| `data/openclaw.db` | SQLite 数据库 |
| `runs/` | 工作流输出目录 |
| `web_go/` | Go 后端代码 |
