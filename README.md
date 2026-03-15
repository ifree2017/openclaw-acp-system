# 查看所有服务状态
docker-compose ps

# 实时看日志（Gateway + 所有Agent）
docker-compose logs -f

# 只看网关日志
docker-compose logs -f gateway

# 重启全部（如果需要）
docker-compose restart

# 关闭全部
docker-compose down

# 启动全部
docker-compose up -d

# ---------------------------------------------------
# 自动化需求 -> 实现 -> 发布（MVP 工作流）
# ---------------------------------------------------

# 1) 先确认网关和 6 个 agent 都 healthy
docker-compose ps

# 2) 发布一条需求并执行完整流水线
./scripts/workflow-release.sh "做一个用户注册与登录模块，支持邮箱验证码，包含接口、测试和发布说明"

# 或从文件读取需求
./scripts/workflow-release.sh --file ./my-requirement.md

# 3) 查看产出（按时间戳分目录）
ls -la runs/
# 目录内包含：
# requirement-refined.md / arch.md / design.md / coding.md / test.md / release.md

# 首次或重建 agent 后需在网关上批准配对（否则 agent 会反复 Restarting）：
#   ./scripts/approve-pending-devices.sh

# 注意：
# 如果脚本报 "No API key found for provider ...", 说明 OpenClaw 网关尚未配置模型鉴权。
# 需要先在网关内完成 provider 配置，再执行脚本。

# ---------------------------------------------------
# Gateway 控制台 / Dashboard (18789、18791)
# ---------------------------------------------------
# 当前镜像 (ghcr.io/openclaw/openclaw:latest) 的 18789、18791 均不提供普通 HTTP 页面，
# 浏览器访问会报 ERR_CONNECTION_RESET (-101)。如需 Web 控制台，请在主机安装 OpenClaw CLI 后执行：
#   openclaw dashboard
# 日常跑流水线无需打开控制台，直接执行 workflow-release.sh 即可。
