# OpenClaw 系统架构设计

## 1. 系统概述

OpenClaw 是一个 AI 驱动的软件自动化开发系统，通过多 Agent 协作完成项目开发。

### 核心组件

| 组件 | 职责 |
|------|------|
| Go Web 后端 | 项目管理、Workflow 控制、任务发布、Web UI |
| OpenClaw Gateway | Agent 连接管理、任务分发、会话管理 |
| Gitea | 代码托管、版本管理、Release |
| SQLite | Workflow 状态持久化 |

## 2. 架构设计

### 2.1 整体架构

```
┌─────────────────────────────────────────────────────────────────┐
│                        Web UI (Port 5001)                       │
│  ┌─────────────────────────────────────────────────────────────┐ │
│  │  New Workflow        │  Workflows         │  Agents       │ │
│  │  - Template DAG      │  - DAG 视图        │  - 状态监控   │ │
│  │  - 创建表单          │  - 阶段详情        │               │ │
│  └─────────────────────────────────────────────────────────────┘ │
└────────────────────────────────┬────────────────────────────────┘
                                 │
                                 ▼
┌─────────────────────────────────────────────────────────────────┐
│                    Go Backend (web_go/)                         │
│  ┌─────────────────────────────────────────────────────────────┐ │
│  │  HTTP Handlers      │  Workflow Engine    │  Gateway Proxy  │ │
│  │  - /api/gateway/*  │  - 阶段编排         │  - /tools/invoke│ │
│  │  - /api/gitea/*    │  - 依赖检查         │  - Agent 状态   │ │
│  └─────────────────────────────────────────────────────────────┘ │
│  ┌─────────────────────────────────────────────────────────────┐ │
│  │  SQLite DB             │  Gitea Client                       │ │
│  │  - workflows          │  - 创建仓库                          │ │
│  │  - stages             │  - 自动提交                          │ │
│  └─────────────────────────────────────────────────────────────┘ │
└────────────────────────────────┬────────────────────────────────┘
                                 │
                                 ▼
┌─────────────────────────────────────────────────────────────────┐
│                OpenClaw Gateway (Port 18789)                    │
│  ┌───────────────────────────────────────────────────────────────┐ │
│  │  Agent Manager          │  Task Queue                        │ │
│  │  - WebSocket 连接       │  - requirement                     │ │
│  │  - 会话管理             │  - architecture                    │ │
│  │  - 能力匹配             │  - design                         │ │
│  │                         │  - coding / test / release        │ │
│  └───────────────────────────────────────────────────────────────┘ │
└────────────────────────────────┬────────────────────────────────┘
            ▲                    │
            │ Agent 能力标签      │ 拉取任务
            │                    │
┌──────────┴──────────┐         ┌────────────┴───────────┐
│   Agent Group 1     │         │    Agent Group 2       │
│ ┌────────────────┐  │         │ ┌───────────────────┐  │
│ │agent:requirement│ │         │ │agent:coding       │  │
│ │agent:arch      │  │         │ │agent:web          │  │
│ │agent:design    │  │         │ │agent:android      │  │
│ │agent:release   │  │         │ └───────────────────┘  │
│ └────────────────┘  │         └─────────────────────────┘
└─────────────────────┘
```

### 2.2 Agent 能力体系

| Agent 类型 | Session 名称 | 能力标签 |
|-----------|--------------|----------|
| agent:requirement | agent:requirement | requirement, analysis |
| agent:arch | agent:arch | architecture, design |
| agent:design | agent:design | design, detailed-design |
| agent:coding | agent:coding | coding, programming |
| agent:web | agent:web | web, frontend |
| agent:android | agent:android | android, mobile |
| agent:test | agent:test | testing, qa |
| agent:release | agent:release | release, cicd |

## 3. API 设计

### 3.1 Web Backend → Gateway

使用 `/tools/invoke` 接口调用 Gateway：

| Tool | 说明 |
|------|------|
| `sessions_list` | 获取会话列表 |
| `agents_list` | 获取 Agent 列表 |
| `tasks_create` | 创建任务 |
| `tasks_get` | 获取任务状态 |

### 3.2 任务格式

```json
{
  "name": "tasks_create",
  "parameters": {
    "task_id": "20260314-xxxxx-requirement",
    "task_type": "requirement",
    "project": "项目名",
    "requirement": "需求描述",
    "context": {
      "previous_stage": "上一阶段输出",
      "gitea_repo": "仓库地址"
    },
    "agent_capabilities": ["requirement", "analysis"]
  }
}
```

## 4. 工作流程

### 4.1 创建 Workflow 流程

```
1. 用户提交需求
   ↓
2. Go 后端创建 Workflow 记录 (SQLite)
   ↓
3. 发布 requirement 任务到 Gateway (/tools/invoke)
   ↓
4. Gateway 分发给 agent:requirement
   ↓
5. Agent 处理完成，提交结果到 Gitea
   ↓
6. Gateway 回调/后端轮询获取结果
   ↓
7. 后端更新 stage 状态，发布下一阶段任务
   ↓
8. 重复 3-7，直至所有阶段完成
```

### 4.2 Workflow 阶段依赖

```
Default Template:
┌────────────┐     ┌─────────┐     ┌────────┐     ┌────────┐     ┌───────┐
│requirement │────▶│   arch  │────▶│ design │────▶│ coding │────▶│ test  │
└────────────┘     └─────────┘     └────────┘     └────────┘     └───────┘
       │                                                       │
       └───────────────────────────┬───────────────────────────┘
                                   │
                                   ▼
                                ┌────────┐
                                │ release│
                                └────────┘

Fast Template:
┌────────────┐     ┌────────┐     ┌────────┐
│requirement │────▶│ coding │────▶│ release│
└────────────┘     └────────┘     └────────┘
```

## 5. 数据模型

### 5.1 Workflow 表 (workflows)

| 字段 | 类型 | 说明 |
|------|------|------|
| id | TEXT | Workflow ID |
| requirement | TEXT | 需求描述 |
| status | TEXT | pending/running/completed/failed |
| template | TEXT | 使用的模板 |
| created_at | TEXT | 创建时间 |
| updated_at | TEXT | 更新时间 |

### 5.2 Stage 表 (stages)

| 字段 | 类型 | 说明 |
|------|------|------|
| workflow_id | TEXT | 所属 Workflow |
| name | TEXT | 阶段名 |
| status | TEXT | pending/running/completed/failed |
| content | TEXT | 阶段输出内容 |
| agent_id | TEXT | 执行的 Agent ID |
| gitea_commit | TEXT | Gitea 提交 hash |
| started_at | TEXT | 开始时间 |
| completed_at | TEXT | 完成时间 |

## 6. 部署配置

### 6.1 Docker Compose

```yaml
services:
  openclaw-gateway:
    image: ghcr.io/openclaw/openclaw:latest
    command: gateway --allow-unconfigured --bind lan
    
  openclaw-gitea:
    image: gitea/gitea:1.21
    
  # 8 Agents
  agent-requirement:
    # 连接 Gateway，处理 requirement 任务
  agent-arch:
    # 连接 Gateway，处理 architecture 任务
  # ... 其他 agents
```

### 6.2 Go Backend 启动

```bash
cd web_go
go build -o openclaw-web ./cmd/api/

ROOT_DIR=/home/tang/openclaw \
PORT=5001 \
GATEWAY_URL=http://localhost:18789 \
GATEWAY_WS=ws://localhost:18789 \
OPENCLAW_GATEWAY_TOKEN=xxx \
GITEA_URL=http://localhost:3000 \
GITEA_USER=tang \
GITEA_PASSWORD=12345678 \
./openclaw-web
```

## 7. Web UI 功能

### 7.1 New Workflow 页面
- 模板选择 (Default/Fast/Full)
- 模板 DAG 可视化
- 需求输入框
- 启动按钮

### 7.2 Workflows 页面
- 所有 Workflow 列表
- DAG 流程图显示
- 阶段详情查看
- 阶段重试功能

### 7.3 Agents 页面
- Gateway Agent 状态
- 配置状态显示

## 8. 技术栈

| 组件 | 技术 |
|------|------|
| Web 框架 | Gin (Go) |
| 前端 | Vanilla JS + HTML |
| 数据库 | SQLite |
| Gateway | OpenClaw Gateway |
| 代码托管 | Gitea |
| 容器 | Docker Compose |

## 9. 后续扩展

- [ ] WebSocket 实时状态更新
- [ ] 自定义 Agent 能力
- [ ] 多任务并行处理
- [ ] Agent 协作机制
- [ ] CI/CD 集成
