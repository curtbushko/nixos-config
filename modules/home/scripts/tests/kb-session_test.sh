#!/usr/bin/env bash
set -euo pipefail

command -v jq >/dev/null
script="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)/kb-session"
work="$(mktemp -d)"
mkdir -p "$work/bin"
export HOME="$work/home with spaces"
kb="$HOME/workspace/github.com/curtbushko/kb"
export KB_TEST_STATE="$work/state.json" KB_TEST_LOG="$work/calls"
export REX_SERVER=https://remote.example REX_SESSION=session:unrelated
cat >"$work/bin/rex" <<'MOCK'
#!/usr/bin/env bash
set -euo pipefail
[[ -z "${REX_SERVER:-}" ]] || exit 90
printf '%s\n' "$*" >>"$KB_TEST_LOG"
if [[ "$*" == 'whoami --json' ]]; then
	[[ "${KB_TEST_FAIL:-}" != identity ]] || exit 9
	if [[ -n "${KB_TEST_IDENTITY:-}" ]]; then
		printf '%s\n' "$KB_TEST_IDENTITY"
	else
		printf '%s\n' '{"principal":{"transport":"unix"},"endpoint":"unix:///test/rex.sock"}'
	fi
	exit
fi
[[ "$1" == -S && "$2" == unix:///test/rex.sock ]] || exit 91
shift 2
case "$*" in
'ls --json')
	[[ "${KB_TEST_FAIL:-}" != sessions ]] || exit 9
	jq '{sessions}' "$KB_TEST_STATE"
	;;
"new kb --window daily -c $HOME/workspace/github.com/curtbushko/kb --json")
	[[ $# == 7 && "$6" == "$HOME/workspace/github.com/curtbushko/kb" ]]
	[[ "${KB_TEST_FAIL:-}" != create ]] || exit 9
	jq --arg cwd "$6" '.sessions += [{session_id:"session:kb",label:"kb"}] |
		.windows = [{window_id:"window:daily",label:"daily",cwd:$cwd}]'  "$KB_TEST_STATE" >"$KB_TEST_STATE.next"
	mv "$KB_TEST_STATE.next" "$KB_TEST_STATE"
	printf '%s\n' '{"session_id":"session:kb"}'
	;;
'session move session:kb --index 1')
	[[ "${KB_TEST_FAIL:-}" != move ]] || exit 9
	jq '.sessions |= (map(select(.session_id == "session:kb")) + map(select(.session_id != "session:kb")))' "$KB_TEST_STATE" >"$KB_TEST_STATE.next"
	mv "$KB_TEST_STATE.next" "$KB_TEST_STATE"
	;;
'window ls -s session:kb --json')
	[[ "${KB_TEST_FAIL:-}" != windows ]] || exit 9
	jq '{windows}' "$KB_TEST_STATE"
	;;
"window new -s session:kb daily -c $HOME/workspace/github.com/curtbushko/kb --json")
	[[ $# == 8 && "$7" == "$HOME/workspace/github.com/curtbushko/kb" ]]
	jq --arg cwd "$7" '.windows += [{window_id:"window:daily",label:"daily",cwd:$cwd}]' "$KB_TEST_STATE" >"$KB_TEST_STATE.next"
	mv "$KB_TEST_STATE.next" "$KB_TEST_STATE"
	printf '%s\n' '{"window_id":"window:daily"}'
	;;
*) printf 'Unexpected Rex command: %s\n' "$*" >&2; exit 92 ;;
esac
MOCK
chmod +x "$work/bin/rex"
export PATH="$work/bin:$PATH"

reset_state() {
	printf '%s\n' "$1" >"$KB_TEST_STATE"
	: >"$KB_TEST_LOG"
}
assert_no_creation() {
	if grep -Eq ' new | new$' "$KB_TEST_LOG"; then
		printf 'Unexpected creation\n' >&2
		exit 1
	fi
}

# Missing session: use its initial tab for daily, then reuse both on rerun.
reset_state '{"sessions":[{"session_id":"session:other","label":"kb-other"}],"windows":[]}'
bash "$script"
jq -e '.sessions | length == 2 and .[0].session_id == "session:kb" and .[1].session_id == "session:other"' "$KB_TEST_STATE" >/dev/null
jq -e --arg kb "$kb" '.windows | length == 1 and .[0].cwd == $kb' "$KB_TEST_STATE" >/dev/null
: >"$KB_TEST_LOG"
bash "$script"
assert_no_creation
jq -e '.sessions[0].session_id == "session:kb"' "$KB_TEST_STATE" >/dev/null

# Existing session: exact tab label matching, preserving other tabs.
reset_state '{"sessions":[{"session_id":"session:other","label":"other"},{"session_id":"session:kb","label":"kb"}],"windows":[{"label":"daily-old"}]}'
bash "$script"
jq -e --arg kb "$kb" '.windows | length == 2 and .[1].label == "daily" and .[1].cwd == $kb' "$KB_TEST_STATE" >/dev/null
if grep -q ' new kb ' "$KB_TEST_LOG"; then
	exit 1
fi

jq -e '.sessions[0].session_id == "session:kb"' "$KB_TEST_STATE" >/dev/null

# Reorder an existing session even when the daily tab already exists.
reset_state '{"sessions":[{"session_id":"session:other","label":"other"},{"session_id":"session:kb","label":"kb"}],"windows":[{"label":"daily"}]}'
bash "$script"
assert_no_creation
jq -e '.sessions[0].session_id == "session:kb"' "$KB_TEST_STATE" >/dev/null
if KB_TEST_FAIL=move bash "$script" >"$work/output" 2>&1; then
	exit 1
fi

# Listing/identity errors must not be mistaken for missing resources.
for failure in identity sessions windows; do
	reset_state '{"sessions":[{"session_id":"session:kb","label":"kb"}],"windows":[]}'
	if KB_TEST_FAIL="$failure" bash "$script" >"$work/output" 2>&1; then
		printf 'Expected failure for %s\n' "$failure" >&2
		exit 1
	fi
	assert_no_creation
done

# Refuse a nonlocal endpoint and ambiguous session names.
reset_state '{"sessions":[],"windows":[]}'
if KB_TEST_IDENTITY='{"principal":{"transport":"https"},"endpoint":"https://remote"}' bash "$script" >"$work/output" 2>&1; then
	exit 1
fi
assert_no_creation
reset_state '{"sessions":[{"session_id":"session:one","label":"kb"},{"session_id":"session:two","label":"kb"}],"windows":[]}'
if bash "$script" >"$work/output" 2>&1; then
	exit 1
fi
assert_no_creation

reset_state '{"sessions":[],"windows":[]}'
if KB_TEST_FAIL=create bash "$script" >"$work/output" 2>&1; then
	exit 1
fi
printf 'kb-session tests passed\n'
