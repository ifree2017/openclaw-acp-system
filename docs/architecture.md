# OpenClaw 系统架构设计

## 1. 系统概述

OpenClaw 是一个 AI 驱动的软件自动化开发系统，通过多 Agent 协作完成项目开发。

### 核心组件

| 组件 | 职责 |
|------|------|
| Flask 主程序 | 项目管理、Workflow 控制、任务发布 |
| OpenClaw Gateway | Agent 连接管理、任务分发、会话管理 |
| Gitea | 代码托管、版本管理、Release |

## 2. 架构设计

### 2.1 整体架构

```
┌─────────────────────────────────────────────────────────────┐
│                        Flask 主程序 (Web)                     │
│  ┌─────────────────────────────────────────────────────────┐ │
│  │  Project Manager        │  Workflow Engine           │ │
│  │  - 项目 CRUD             │  - 阶段管理                │ │
│  │  - 运行记录              │  - 任务生成                │ │
│  └─────────────────────────────────────────────────────────┘ │
│  ┌─────────────────────────────────────────────────────────┐ │
│  │  Gateway Client            │  Task Publisher          │ │
│  │  - 获取Agent状态           │  - 发布任务到Gateway      │ │
│  │  - 注册/注销Agent          │  - 任务格式标准化         │ │
│  └─────────────────────────────────────────────────────────┘ │
└─────────────────────────────────────────────────────────────┘
           │                                    │
           ▼                                    ▼
┌─────────────────────────────────────────────────────────────┐
│                    OpenClaw Gateway (18789)                │
│  ┌───────────────────────────────────────────────────────┐ │
│  │  Agent Manager          │  Task Queue               │ │
│  │  - WebSocket连接        │  - requirement            │ │
│  │  - 会话管理              │  - architecture           │ │
│  │  - 能力匹配              │  - design                │ │
│  │                          │  - coding/test/release   │ │
│  └───────────────────────────────────────────────────────┘ │
└─────────────────────────────────────────────────────────────┘
           ▲                                    ▲
           │ Agent能力标签                      │ 拉取任务
           │                                    │
┌──────────┴──────────┐           ┌────────────┴───────────┐
│   Agent Group        │           │    Agent Group        │
│  ┌────────────────┐  │           │  ┌─────────────────┐  │
│  │agent:requirement│  │           │  │agent:coding     │  │
│  │agent:arch      │  │           │  │(通用编码)       │  │
│  │agent:design    │  │           │  ├─────────────────┤  │
│  │agent:release   │  │           │  │agent:android   │  │
│  └────────────────┘  │           │  │agent:web       │  │
└─────────────────────┘           │  └─────────────────┘  │
                                  └────────────────────────┘
```

### 2.2 Agent 能力体系

| Agent类型 | 能力标签 | 说明 |
|-----------|----------|------|
| agent:requirement | requirement, analysis | 需求分析 |
| agent:arch | architecture, design | 架构设计 |
| agent:design | design, ui/ux | 详细设计 |
| agent:release | release, cicd | 发布运维 |
| agent:coding | coding, programming | 通用编码 |
| agent:android | android, mobile | Android开发 |
| agent:web | web, frontend | Web开发 |
| agent:test | testing, qa | 测试 |

## 3. API 设计

### 3.1 Flask → Gateway

| API | 方法 | 说明 |
|-----|------|------|
| `POST /api/gateway/tasks` | POST | 发布任务到Gateway |
| `GET /api/gateway/agents` | GET | 获取Gateway中所有Agent状态 |
| `GET /api/gateway/sessions` | GET | 获取Gateway会话列表 |

### 3.2 任务格式

```json
{
  "task_id": "20260314-xxxxx-requirement",
  "task_type": "requirement",
  "project": "项目名",
  "requirement": "需求描述",
  "context": {
    "previous_stage": "架构阶段输出",
    "gitea_repo": "仓库地址"
  },
  "agent_capabilities": ["requirement", "analysis"]
}
```

## 4. 工作流程

### 4.1 项目启动流程

```
1. 用户提交需求
   ↓
2. Flask 创建项目记录和Workflow
   ↓
3. Flask 发布 requirement 任务到 Gateway
   ↓
4. Gateway 分发给 agent:requirement
   ↓
5. Agent 处理完成，提交结果到 Gitea
   ↓
6. Gateway 通知 Flask 任务完成
   ↓
7. Flask 发布下一阶段任务 (architecture)
   ↓
8. 重复 3-7，直至所有阶段完成
```

### 4.2 Agent 任务处理流程

```
1. Agent 连接 Gateway (WebSocket)
   ↓
2. Gateway 分配任务 (根据 capability 匹配)
   ↓
3. Agent 执行任务
   ↓
4. Agent 提交结果到 Gitea
   ↓
5. Agent 报告完成给 Gateway
   ↓
6. Gateway 通知 Flask
```

## 5. 数据模型

### 5.1 项目表 (projects)

| 字段 | 类型 | 说明 |
|------|------|------|
| id | TEXT | 项目ID |
| requirement | TEXT | 需求描述 |
| status | TEXT | running/completed/failed |
| created_at | TEXT | 创建时间 |

### 5.2 阶段表 (stages)

| 字段 | 类型 | 说明 |
|------|------|------|
| project_id | TEXT | 所属项目 |
| stage_name | TEXT | 阶段名 |
| status | TEXT | pending/running/completed/failed |
| agent_id | TEXT | 执行的Agent |
| output | TEXT | 输出内容 |
| gitea_url | TEXT | Gitea仓库地址 |

## 6. 部署配置

### 6.1 Docker Compose

```yaml
services:
  openclaw-gateway:
    image: ghcr.io/openclaw/openclaw:latest
    command: gateway
    
  openclaw-web:
    # Flask 主程序
    # 连接 Gateway API 获取 Agent 状态
    # 发布任务到 Gateway
    
  agent-requirement:
    # 连接 Gateway
    # 监听 requirement 任务
    
  agent-coding:
    # 连接 Gateway
    # 监听 coding 任务
```

## 7. 后续扩展

- [ ] Agent 能力自定义
- [ ] Agent 赋能机制 (学习)
- [ ] 多任务并行处理
- [ ] Agent 协作机制
