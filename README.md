# OpenClaw Workflow Management System

An AI-driven software automation development system using multi-Agent collaboration to complete project development.

## Overview

```
┌─────────────────────────────────────────────────────────────────┐
│                      Web UI (Port 5001)                         │
│   - New Workflow (Template selection & DAG visualization)       │
│   - Workflows (DAG view, stage details)                        │
│   - Agents (Gateway status)                                      │
└───────────────────────────┬─────────────────────────────────────┘
                            │
                            ▼
┌─────────────────────────────────────────────────────────────────┐
│                  Go Backend (web_go/)                           │
│   - Gin web server                                              │
│   - Workflow engine (stage orchestration)                        │
│   - SQLite database (state persistence)                         │
│   - Gitea client (auto-commit)                                  │
└───────────────────────────┬─────────────────────────────────────┘
                            │
                            ▼
┌─────────────────────────────────────────────────────────────────┐
│              OpenClaw Gateway (Port 18789)                      │
│   - Agent connection management                                  │
│   - Task distribution                                            │
│   - Session management                                          │
└───────────────────────────┬─────────────────────────────────────┘
                            │
        ┌───────────────────┼───────────────────┐
        ▼                   ▼                   ▼
┌───────────────┐   ┌───────────────┐   ┌───────────────┐
│ Agent Group 1 │   │ Agent Group 2 │   │ Agent Group N │
│ - requirement │   │ - coding      │   │ - design      │
│ - arch       │   │ - web         │   │ - test        │
│ - release    │   │ - android     │   │ - ...         │
└───────────────┘   └───────────────┘   └───────────────┘
```

## Quick Start

### 1. Start Docker Services

```bash
# Start all services (Gateway, 8 Agents, Gitea)
docker-compose up -d

# Verify services
docker-compose ps
```

### 2. Approve Agent Pairing (First Time)

```bash
./scripts/approve-pending-devices.sh
```

### 3. Start Go Backend

```bash
cd web_go

# Build
go build -o openclaw-web ./cmd/api/

# Run with environment variables
ROOT_DIR=/home/tang/openclaw \
PORT=5001 \
GATEWAY_URL=http://localhost:18789 \
GATEWAY_WS=ws://localhost:18789 \
OPENCLAW_GATEWAY_TOKEN=$(grep TOKEN .env | cut -d= -f2) \
GITEA_URL=http://localhost:3000 \
GITEA_USER=tang \
GITEA_PASSWORD=12345678 \
./openclaw-web
```

Or use the start script:
```bash
cd web_go && ./start.sh
```

### 4. Access Web UI

Open http://localhost:5001

## Features

| Feature | Description |
|---------|-------------|
| **New Workflow** | Create workflows with template selection (Default/Fast/Full) |
| **Workflow DAG** | Visual workflow stages with dependencies |
| **Stage Details** | View stage content, retry failed stages |
| **Gitea Integration** | Auto-create repos, commit stage outputs |
| **Agent Status** | Monitor Gateway agents |

## Workflow Templates

### Default (6 stages)
```
requirement → arch → design → coding → test → release
    └──────────────┬────────────────────────────┘
                   └──────────┬───────────────────┘
```

### Fast Track (3 stages)
```
requirement → coding → release
```

## API Endpoints

### Gateway API
| Endpoint | Method | Description |
|----------|--------|-------------|
| `/api/gateway/health` | GET | Gateway health check |
| `/api/gateway/workflows` | GET | List all workflows |
| `/api/gateway/workflow` | POST | Create new workflow |
| `/api/gateway/workflow/:id` | GET | Get workflow status |
| `/api/gateway/workflow-run/:id` | GET | Get workflow details |
| `/api/gateway/workflow-run/:id/retry/:stage` | POST | Retry a stage |
| `/api/gateway/workflow-run/:id` | DELETE | Delete workflow |
| `/api/gateway/agents` | GET | List Gateway agents |
| `/api/gateway/sessions` | GET | List Gateway sessions |

### Gitea API
| Endpoint | Method | Description |
|----------|--------|-------------|
| `/api/gitea/repos` | GET | List repositories |
| `/api/gitea/repos/:owner/:repo/releases` | GET | List releases |
| `/api/gitea/repos/:owner/:repo/archive/:fmt` | GET | Download archive |

## Project Structure

```
.
├── web_go/                    # Go backend (main)
│   ├── cmd/api/               # Entry point
│   │   └── main.go
│   ├── internal/
│   │   ├── handlers/          # HTTP handlers
│   │   │   └── gateway.go
│   │   ├── proxy/            # Gateway API proxy
│   │   │   └── gateway.go
│   │   ├── workflow/         # Workflow engine
│   │   │   └── engine.go
│   │   ├── db/               # SQLite database
│   │   │   └── database.go
│   │   └── gitea/            # Gitea client
│   │       └── client.go
│   ├── public/               # Frontend static files
│   │   └── index.html
│   └── start.sh              # Start script
│
├── config/                    # OpenClaw configuration
│   └── openclaw.json         # Model config (Minimax M2.5)
│
├── data/                     # Data storage
│   └── openclaw.db           # SQLite database
│
├── scripts/                  # Utility scripts
│   ├── approve-pending-devices.sh
│   └── workflow-release.sh   # Legacy bash workflow
│
├── docs/                     # Documentation
│   └── architecture.md
│
├── gitea/                    # Gitea data (volume mount)
│
├── agents/                   # Agent configurations
│   └── main/
│
└── docker-compose.yml        # Docker services
```

## Configuration

### Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `PORT` | Web server port | 5001 |
| `ROOT_DIR` | OpenClaw root directory | - |
| `GATEWAY_URL` | Gateway HTTP URL | http://localhost:18789 |
| `GATEWAY_WS` | Gateway WebSocket URL | ws://localhost:18789 |
| `OPENCLAW_GATEWAY_TOKEN` | Gateway authentication token | - |
| `GITEA_URL` | Gitea URL | http://localhost:3000 |
| `GITEA_USER` | Gitea username | tang |
| `GITEA_PASSWORD` | Gitea password | 12345678 |

### Gateway Token

Check `.env` file:
```bash
cat .env | grep TOKEN
```

## Services

| Service | Port | Description |
|---------|------|-------------|
| Web UI | 5001 | Go backend web interface |
| Gateway | 18789 | OpenClaw Gateway HTTP/WS |
| Gateway (Alt) | 18791 | OpenClaw Gateway alt port |
| Gitea | 3000 | Git repository hosting |
| Gitea SSH | 2222 | Git SSH access |

## Agent Capabilities

| Agent | Capabilities |
|-------|--------------|
| agent:requirement | requirement, analysis |
| agent:arch | architecture, design |
| agent:design | design, detailed-design |
| agent:coding | coding, programming |
| agent:web | web, frontend |
| agent:android | android, mobile |
| agent:test | testing, qa |
| agent:release | release, cicd |

## Troubleshooting

### Gateway shows red status
```bash
# Check Gateway health
curl http://localhost:18789/health

# Check backend health
curl http://localhost:5001/api/gateway/health
```

### Agents not connecting
```bash
# Approve pending agents
./scripts/approve-pending-devices.sh

# Check agent logs
docker-compose logs agent-requirement
```

### Gitea issues
```bash
# Check Gitea
curl http://localhost:3000

# Login: tang / 12345678
```

## Development

### Rebuild backend
```bash
cd web_go
go build -o openclaw-web ./cmd/api/
```

### View logs
```bash
# Backend logs
tail -f /tmp/openclaw-web.log

# Docker logs
docker-compose logs -f gateway
```

### Database
```bash
# SQLite database location
ls -la data/openclaw.db
```
