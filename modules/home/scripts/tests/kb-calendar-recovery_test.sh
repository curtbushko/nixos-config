#!/usr/bin/env bash
set -euo pipefail
root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
# shellcheck source=modules/home/scripts/kb-calendar
source "$root/kb-calendar"
real_editor="$(command -v nvim)"
work="$(mktemp -d)"
mkdir -p "$work/bin" "$work/kb/daily"
export CAL_LOG="$work/calls" CAL_SOCKET="$work/nvim.sock" REX_BLOCK=block:calendar
cat >"$work/bin/rex" <<'MOCK'
#!/usr/bin/env bash
set -euo pipefail
jq -cn --args '$ARGS.positional' -- "$@" >>"$CAL_LOG"
shift 2
case "$1" in
block)
	if [[ "$2" == call ]]; then
		[[ "$*" == 'block call -s session:kb -b block:calendar size' || "$*" == 'block call -s session:kb -b block:new size' ]]
		printf '%s\n' '{"columns":29,"owner":"client:test"}'
		exit
	fi
	[[ "$2" == ls ]]
	case "$CAL_STATE" in
	gone) printf '%s\n' '{"blocks":[{"block_id":"block:calendar","window_id":"window:calendar"}]}' ;;
	present) printf '%s\n' '{"blocks":[{"block_id":"block:calendar","window_id":"window:calendar"},{"block_id":"block:old","window_id":"window:calendar"}]}' ;;
	moved) printf '%s\n' '{"blocks":[{"block_id":"block:calendar","window_id":"window:calendar"},{"block_id":"block:old","window_id":"window:other"}]}' ;;
	invalid) printf '{}\n' ;;
	esac
	;;
split)
	[[ "${CAL_SPLIT:-}" != uncertain ]] || exit 9
	[[ "${CAL_SPLIT:-}" != malformed ]] || { printf '{}\n'; exit; }
	printf '%s\n' '{"block_ids":["block:new"]}'
	;;
focus) [[ "$*" == 'focus -s session:kb block:new' ]] ;;
*) exit 9 ;;
esac
MOCK
cat >"$work/bin/nvim" <<'MOCK'
#!/usr/bin/env bash
set -euo pipefail
jq -cn --args '$ARGS.positional' -- nvim "$@" >>"$CAL_LOG"
[[ "$2" != */old.sock ]]
MOCK
cat >"$work/bin/mktemp" <<'MOCK'
#!/usr/bin/env bash
set -euo pipefail
printf '%s\n' "${CAL_SOCKET%/*}"
MOCK
chmod +x "$work/bin/"*
export PATH="$work/bin:$PATH"
kb="$work/kb" editor="$work/bin/nvim" session=session:kb window=window:calendar today=20261124
rex_args=(-S unix:///test/rex.sock)
printf 'Existing yesterday\n' >"$kb/daily/20261123.md"
# The real socket is used only for readiness; RPC itself is mocked above.
"$real_editor" --headless -u NONE -i NONE --listen "$CAL_SOCKET" >"$work/editor.log" 2>&1 &
pid=$!
trap 'kill "$pid" 2>/dev/null || true; wait "$pid" 2>/dev/null || true' EXIT
for ((i = 0; i < 50; i++)); do
	[[ -S "$CAL_SOCKET" ]] && break
	sleep 0.1
done
[[ -S "$CAL_SOCKET" ]]
export CAL_STATE=gone
socket="$work/old.sock" editor_block=block:old recovery_uncertain=false
calendar_open 20261123
[[ "$editor_block" == block:new && "$socket" == "$CAL_SOCKET" ]]
jq -se '
	(map(select(.[2] == "split")) | length) == 1 and
	any(.[]; .[2:12] == ["split","-s","session:kb","-b","block:calendar","--split=right","--ratio","75","--label","Notes"]) and
	.[-1] == ["-S","unix:///test/rex.sock","focus","-s","session:kb","block:new"]
' "$CAL_LOG" >/dev/null
calendar_open 20261123
jq -se '(map(select(.[2] == "split")) | length) == 1' "$CAL_LOG" >/dev/null
grep -qx 'Existing yesterday' "$kb/daily/20261123.md"
for state in present moved invalid; do
	: >"$CAL_LOG"
	export CAL_STATE="$state"
	socket="$work/old.sock" editor_block=block:old recovery_uncertain=false
	if calendar_open 20261123; then exit 1; fi
	jq -se 'all(.[]; .[2] != "split")' "$CAL_LOG" >/dev/null
done
for failure in uncertain malformed; do
	: >"$CAL_LOG"
	export CAL_STATE=gone CAL_SPLIT="$failure"
	socket="$work/old.sock" editor_block=block:old recovery_uncertain=false
	if calendar_open 20261123; then exit 1; fi
	if calendar_open 20261123; then exit 1; fi
	jq -se '(map(select(.[2] == "split")) | length) == 1' "$CAL_LOG" >/dev/null
done
printf 'kb-calendar missing editor recovery: passed\n'
