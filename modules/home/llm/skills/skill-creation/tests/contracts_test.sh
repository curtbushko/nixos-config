#!/usr/bin/env bash
set -euo pipefail
root="$(cd "$(dirname "${BASH_SOURCE[0]}")/../../.." && pwd)"
# Keep this established entry point on the current shared skill/ownership contract.
bash "$root/tests/agent-skill-contracts_test.sh"
