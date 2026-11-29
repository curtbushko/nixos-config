#!/usr/bin/env bash
# No paid model calls: the stub reports only current launcher acceptance criteria.
set -euo pipefail
unset AGENT_ROLE AGENT_CONTEXT_FILE AGENT_PACKAGED AGENT_BIN_DIR AGENT_SKILL_ROOT AGENT_RUN_ID
for tool in bash git jq mktemp mkdir mv chmod dirname sleep find; do command -v "$tool" >/dev/null || exit 1; done
root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
repo="$(cd "$root/../../.." && pwd)"
work="$(mktemp -d "${TMPDIR:-/tmp}/agent-retention.XXXXXX")"
trap 'mkdir -p "$repo/.trash/agent-retention-tests"; mv "$work" "$repo/.trash/agent-retention-tests/"' EXIT
mkdir -p "$work/repo" "$work/bin"
git init -q -b main "$work/repo"
printf 'Approved no-history launcher fixture\n' >"$work/repo/plan.md"
git -C "$work/repo" add plan.md
git -C "$work/repo" -c user.name=Fixture -c user.email=fixture@example.invalid commit -qm 'Fixture'
cat >"$work/bin/pi" <<'STUB'
#!/usr/bin/env bash
set -euo pipefail
no_session=false
for arg in "$@"; do
  case "$arg" in
    --no-session) no_session=true ;;
    --session-dir|--session-id|--session|--continue|--resume) exit 21 ;;
  esac
done
[[ "$no_session" == true ]] || exit 22
printf 'This output must not be saved as an activity transcript.\n'
STUB
chmod +x "$work/bin/pi"
export PATH="$work/bin:$PATH" AGENT_STATE_ROOT="$work/state" AGENT_CONTRACT_ROOT="$root/agent-contracts" AGENT_SKILL_ROOT="$root/skills"
bash "$repo/modules/home/scripts/agent-dispatch" --repo "$work/repo" coordinator start --run current --assignment-file "$work/repo/plan.md" --provider process --model fixture >/dev/null
for ((attempt = 0; attempt < 100; attempt++)); do
	jq -e '.exitCode==0' "$work/state/coordinator/exit.json" >/dev/null 2>&1 && break
	sleep 0.1
done
jq -e '.exitCode==0' "$work/state/coordinator/exit.json" >/dev/null
[[ -z "$(find "$work/state" \( -name '*.log' -o -name '*.jsonl' -o -name native-sessions \) -print)" ]]
# An explicitly new attempt is safe only after a positively exited, uninitialized startup.
printf '#!/usr/bin/env bash\nexit 7\n' >"$work/fail-start"
AGENT_STATE_ROOT="$work/failed-state" bash "$repo/modules/home/scripts/agent-dispatch" --repo "$work/repo" coordinator start --run failed --assignment-file "$work/repo/plan.md" --provider process --runner "$work/fail-start" >/dev/null
for ((attempt = 0; attempt < 100; attempt++)); do
	AGENT_STATE_ROOT="$work/failed-state" bash "$repo/modules/home/scripts/agent-dispatch" --repo "$work/repo" coordinator status --run failed | jq -e '.processState=="exited" and .exitCode==7' >/dev/null && break
	sleep 0.1
done
AGENT_STATE_ROOT="$work/failed-state" bash "$repo/modules/home/scripts/agent-dispatch" --repo "$work/repo" coordinator start --run retry --assignment-file "$work/repo/plan.md" --provider process --model fixture >/dev/null
for ((attempt = 0; attempt < 100; attempt++)); do
	AGENT_STATE_ROOT="$work/failed-state" bash "$repo/modules/home/scripts/agent-dispatch" --repo "$work/repo" coordinator status --run retry | jq -e '.processState=="exited" and .exitCode==0' >/dev/null && break
	sleep 0.1
done
AGENT_STATE_ROOT="$work/failed-state" bash "$repo/modules/home/scripts/agent-dispatch" --repo "$work/repo" coordinator status --run retry | jq -e '.processState=="exited" and .exitCode==0' >/dev/null
printf 'Managed launcher retention passed: in-memory session, no activity log or native transcript, explicit stopped pre-init retry.\n'
