#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
OUT_BASE="${ROOT_DIR}/runs"

if [[ $# -lt 1 ]]; then
  echo "Usage:"
  echo "  $0 \"your requirement text\""
  echo "  $0 --file /path/to/requirement.md"
  exit 1
fi

if [[ "${1:-}" == "--file" ]]; then
  if [[ $# -lt 2 ]]; then
    echo "Missing file path after --file"
    exit 1
  fi
  REQUIREMENT_TEXT="$(<"$2")"
else
  REQUIREMENT_TEXT="$*"
fi

if [[ -z "${REQUIREMENT_TEXT// }" ]]; then
  echo "Requirement text is empty."
  exit 1
fi

if ! command -v docker >/dev/null 2>&1; then
  echo "docker is required."
  exit 1
fi

gateway_running="false"
while IFS= read -r name; do
  if [[ "${name}" == "openclaw-gateway" ]]; then
    gateway_running="true"
    break
  fi
done < <(docker ps --format '{{.Names}}')

if [[ "${gateway_running}" != "true" ]]; then
  echo "openclaw-gateway container is not running."
  echo "Run: docker-compose up -d"
  exit 1
fi

RUN_ID="$(date +%Y%m%d-%H%M%S)"
RUN_DIR="${OUT_BASE}/${RUN_ID}"
mkdir -p "${RUN_DIR}"

write_file() {
  local path="$1"
  local content="$2"
  printf '%s\n' "${content}" > "${path}"
}

read_or_empty() {
  local path="$1"
  if [[ -f "${path}" ]]; then
    cat "${path}"
  fi
}

json_to_text() {
  local json_file="$1"
  python3 - <<'PY' "${json_file}"
import json
import sys

path = sys.argv[1]
with open(path, "r", encoding="utf-8") as f:
    data = json.load(f)

priority_keys = ("reply", "message", "text", "output", "content")

def first_text(node):
    if isinstance(node, str):
        s = node.strip()
        return s if s else None
    if isinstance(node, list):
        for item in node:
            found = first_text(item)
            if found:
                return found
        return None
    if isinstance(node, dict):
        for k in priority_keys:
            if k in node:
                found = first_text(node[k])
                if found:
                    return found
        for v in node.values():
            found = first_text(v)
            if found:
                return found
    return None

text = first_text(data)
if text:
    print(text)
else:
    print(json.dumps(data, ensure_ascii=False, indent=2))
PY
}

call_stage() {
  local stage="$1"
  local session="$2"
  local prompt_file="$3"
  local out_file="$4"

  local json_file="${RUN_DIR}/${stage}.json"
  local prompt_text
  prompt_text="$(<"${prompt_file}")"

  echo "==> Running stage: ${stage}"
  if ! docker exec openclaw-gateway openclaw agent \
      --session-id "${session}" \
      --message "${prompt_text}" \
      --json > "${json_file}"; then
    echo "Stage failed: ${stage}"
    echo "See output: ${json_file}"
    exit 1
  fi

  json_to_text "${json_file}" > "${out_file}"
}

REQ_FILE="${RUN_DIR}/requirement.md"
ARCH_FILE="${RUN_DIR}/arch.md"
DESIGN_FILE="${RUN_DIR}/design.md"
CODING_FILE="${RUN_DIR}/coding.md"
TEST_FILE="${RUN_DIR}/test.md"
RELEASE_FILE="${RUN_DIR}/release.md"

write_file "${REQ_FILE}" "${REQUIREMENT_TEXT}"

P1="${RUN_DIR}/prompt-requirement.txt"
P2="${RUN_DIR}/prompt-arch.txt"
P3="${RUN_DIR}/prompt-design.txt"
P4="${RUN_DIR}/prompt-coding.txt"
P5="${RUN_DIR}/prompt-test.txt"
P6="${RUN_DIR}/prompt-release.txt"

cat > "${P1}" << EOF
You are the requirement agent.

Requirement:
$(cat "${REQ_FILE}")

Task:
1) Rewrite the requirement into a clear implementation backlog.
2) Add acceptance criteria.
3) List assumptions and risks.
Output markdown with sections: Scope, Acceptance Criteria, Risks.
EOF

cat > "${P2}" << EOF
You are the architecture agent.

Requirement:
$(cat "${REQ_FILE}")

Task:
1) Propose architecture and module boundaries.
2) Define APIs/contracts.
3) Identify technical risks.
Output markdown with sections: Architecture, APIs, Risks.
EOF

cat > "${P3}" << EOF
You are the design agent.

Inputs:
- Requirement:
$(cat "${REQ_FILE}")
- Architecture:
$(cat "${ARCH_FILE}" 2>/dev/null || echo "")

Task:
1) Produce implementation design.
2) Break into tasks with order and owners.
Output markdown with sections: Design, Task Breakdown, Dependencies.
EOF

cat > "${P4}" << EOF
You are the coding agent.

Inputs:
- Requirement:
$(cat "${REQ_FILE}")
- Architecture:
$(cat "${ARCH_FILE}" 2>/dev/null || echo "")
- Design:
$(cat "${DESIGN_FILE}" 2>/dev/null || echo "")

Task:
1) Provide concrete implementation plan and patch strategy.
2) Include key files and test updates.
Output markdown with sections: Code Plan, Files, Patch Notes.
EOF

cat > "${P5}" << EOF
You are the test agent.

Inputs:
- Requirement:
$(cat "${REQ_FILE}")
- Coding Plan:
$(cat "${CODING_FILE}" 2>/dev/null || echo "")

Task:
1) Create test plan (unit/integration/e2e where relevant).
2) Define pass/fail gates.
Output markdown with sections: Test Plan, Test Cases, Gates.
EOF

cat > "${P6}" << EOF
You are the release agent.

Inputs:
- Requirement:
$(cat "${REQ_FILE}")
- Architecture:
$(cat "${ARCH_FILE}" 2>/dev/null || echo "")
- Design:
$(cat "${DESIGN_FILE}" 2>/dev/null || echo "")
- Coding Plan:
$(cat "${CODING_FILE}" 2>/dev/null || echo "")
- Test Plan:
$(cat "${TEST_FILE}" 2>/dev/null || echo "")

Task:
1) Produce release checklist.
2) Draft release notes.
3) List rollback strategy.
Output markdown with sections: Checklist, Release Notes, Rollback.
EOF

call_stage "requirement" "wf-${RUN_ID}-requirement" "${P1}" "${RUN_DIR}/requirement-refined.md"
call_stage "arch" "wf-${RUN_ID}-arch" "${P2}" "${ARCH_FILE}"
call_stage "design" "wf-${RUN_ID}-design" "${P3}" "${DESIGN_FILE}"
call_stage "coding" "wf-${RUN_ID}-coding" "${P4}" "${CODING_FILE}"
call_stage "test" "wf-${RUN_ID}-test" "${P5}" "${TEST_FILE}"
call_stage "release" "wf-${RUN_ID}-release" "${P6}" "${RELEASE_FILE}"

echo
echo "Workflow completed."
echo "Run directory: ${RUN_DIR}"
echo "Key outputs:"
echo "  - ${RUN_DIR}/requirement-refined.md"
echo "  - ${ARCH_FILE}"
echo "  - ${DESIGN_FILE}"
echo "  - ${CODING_FILE}"
echo "  - ${TEST_FILE}"
echo "  - ${RELEASE_FILE}"
