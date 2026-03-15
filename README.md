# OpenClaw Workflow Management System

A Go-based workflow management system with OpenClaw Gateway integration, Gitea integration, and SQLite database.

## Architecture

- **Go Backend** (`web_go/`) - Gin-based web server on port 5001
- **OpenClaw Gateway** - Workflow execution engine
- **Gitea** - Repository creation and auto-commit
- **SQLite** - Workflow state storage

## Quick Start

### 1. Start Services

```bash
# Start Docker services (Gateway, Agents, Gitea)
docker-compose up -d

# Verify services are running
docker-compose ps
```

### 2. Start Go Backend

```bash
cd web_go

# Build
go build -o openclaw-web ./cmd/api/

# Run
ROOT_DIR=/home/tang/openclaw \
PORT=5001 \
GATEWAY_URL=http://localhost:18789 \
GATEWAY_WS=ws://localhost:18789 \
OPENCLAW_GATEWAY_TOKEN=your-token \
GITEA_URL=http://localhost:3000 \
GITEA_USER=tang \
GITEA_PASSWORD=12345678 \
./openclaw-web
```

Or use the provided script:
```bash
cd web_go && ./start.sh
```

### 3. Access Web UI

Open http://localhost:5001

## Features

- **New Workflow** - Create workflows with template selection (Default/Fast/Full)
- **Workflows** - View all workflows with DAG visualization
- **Agents** - View Gateway agents status

## API Endpoints

| Endpoint | Method | Description |
|----------|--------|-------------|
| `/api/gateway/health` | GET | Gateway health check |
| `/api/gateway/workflows` | GET | List all workflows |
| `/api/gateway/workflow` | POST | Create new workflow |
| `/api/gateway/workflow-run/:id` | GET | Get workflow details |
| `/api/gateway/agents` | GET | List Gateway agents |
| `/api/gitea/repos` | GET | List Gitea repositories |

## Project Structure

```
.
├── web_go/           # Go backend (main)
│   ├── cmd/api/      # Entry point
│   ├── internal/     # Handlers, DB, Gitea, Workflow
│   └── public/       # Frontend HTML/JS
├── config/           # OpenClaw config
├── data/             # SQLite database
├── scripts/          # Utility scripts
│   ├── workflow-release.sh   # Bash workflow (legacy)
│   └── approve-pending-devices.sh
├── docs/             # Architecture docs
└── docker-compose.yml
```

## Scripts

```bash
# Approve pending agent devices
./scripts/approve-pending-devices.sh

# Legacy bash workflow
./scripts/workflow-release.sh "Your requirement"
```

## Notes

- Gateway token: Check `.env` or `docker-compose.yml` for token
- Gitea: http://localhost:3000 (user: tang, password: 12345678)
- Gateway: http://localhost:18789
