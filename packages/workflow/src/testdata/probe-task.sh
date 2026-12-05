#!/usr/bin/env bash
set -euo pipefail

"$GIT_TEST_REAL_TASK" "$@"
touch "$GIT_TEST_MARKER"
