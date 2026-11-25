#!/usr/bin/env bash
set -euo pipefail
for tool in jq bash nvim; do command -v "$tool" >/dev/null; done
root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
work="$(mktemp -d /tmp/kbd-test.XXXXXXXX)"
KB_DAILY_NVIM="$(command -v nvim)"
export KB_DAILY_NVIM KB_DAILY_WORK="$work"
export KB_DAILY_STATE="$work/state.json" KB_DAILY_CALLS="$work/calls"
mkdir -p "$work/bin"
cleanup() {
	local pid
	while read -r pid; do kill "$pid" 2>/dev/null || true; done <"$work/pids"
}
trap cleanup EXIT
: >"$work/pids"
ln -s "$root/kb-session" "$work/bin/kb-session"
cat >"$work/bin/date" <<'MOCK'
#!/usr/bin/env bash
set -euo pipefail
case "$1" in
+%Y%m%d) printf '%s\n' "${KB_DAILY_DAY:-20261123}" ;;
+%H:%M) printf '12:24\n' ;;
+%B) printf 'November\n' ;;
*) exit 9 ;;
esac
MOCK
cat >"$work/bin/nvim" <<'MOCK'
#!/usr/bin/env bash
set -euo pipefail
exec "$KB_DAILY_NVIM" "$@"
MOCK
cat >"$work/bin/rex" <<'MOCK'
#!/usr/bin/env bash
set -euo pipefail
[[ -z "${REX_SERVER:-}" ]]
jq -cn --args '$ARGS.positional' -- "$@" >>"$KB_DAILY_CALLS"
if [[ "$*" == 'whoami --json' ]]; then
	printf '%s\n' '{"principal":{"transport":"unix"},"endpoint":"unix:///test/rex.sock"}'
	exit
fi
[[ "$1" == -S && "$2" == unix:///test/rex.sock ]]
shift 2
shell_window='{"window_id":"window:daily","label":"daily","focused_block_id":"block:shell","layers":[{"blocks":[{"block_id":"block:shell","label":"shell"}]}]}'
case "$*" in
'ls --json') jq '{sessions}' "$KB_DAILY_STATE" ;;
"new kb --window daily -c $HOME/workspace/github.com/curtbushko/kb --json")
	[[ $# == 7 && "$6" == "$HOME/workspace/github.com/curtbushko/kb" ]]
	jq --argjson window "$shell_window" '.sessions += [{session_id:"session:kb",label:"kb"}] | .windows += [$window]' "$KB_DAILY_STATE" >"$KB_DAILY_STATE.next"
	mv "$KB_DAILY_STATE.next" "$KB_DAILY_STATE"
	printf '%s\n' '{"session_id":"session:kb"}'
	;;
"window new -s session:kb daily -c $HOME/workspace/github.com/curtbushko/kb --json")
	[[ $# == 8 && "$7" == "$HOME/workspace/github.com/curtbushko/kb" ]]
	jq --argjson window "$shell_window" '.windows += [$window]' "$KB_DAILY_STATE" >"$KB_DAILY_STATE.next"
	mv "$KB_DAILY_STATE.next" "$KB_DAILY_STATE"
	printf '%s\n' '{"window_id":"window:daily"}'
	;;
'window ls -s session:kb --json') jq '{windows}' "$KB_DAILY_STATE" ;;
split\ *)
	cwd=""
	while [[ "$1" != -- ]]; do
		if [[ "$1" == -c ]]; then cwd="$2"; shift; fi
		shift
	done
	shift
	[[ "$cwd" == "$HOME/workspace/github.com/curtbushko/kb" ]]
	(cd "$cwd"; exec "$KB_DAILY_NVIM" --headless -u NONE -i NONE "${@:2}") </dev/null >"$KB_DAILY_WORK/editor.log" 2>&1 &
	pid=$!
	printf '%s\n' "$pid" >>"$KB_DAILY_WORK/pids"
	jq --argjson pid "$pid" '.editor_pid = $pid | .windows[] |= (if .label == "daily" then .layers[0].blocks += [{block_id:"block:editor",label:"kb-daily"}] else . end)' "$KB_DAILY_STATE" >"$KB_DAILY_STATE.next"
	mv "$KB_DAILY_STATE.next" "$KB_DAILY_STATE"
	printf '%s\n' '{"block_ids":["block:editor","block:shell"]}'
	;;
'block call -s session:kb -b block:editor process')
	jq '{child:{pid:.editor_pid,name:"nvim"},foreground:{pid:.editor_pid,name:"nvim"}}' "$KB_DAILY_STATE"
	;;
'session move session:kb --index 1' | 'focus -s session:kb block:editor' | 'zoom -s session:kb block:editor --on' | 'do session.select session_id=session:kb window_id=window:daily --json') : ;;
*) printf 'Unexpected Rex command: %s\n' "$*" >&2; exit 9 ;;
esac
MOCK
chmod +x "$work/bin/"*
export PATH="$work/bin:$PATH" REX_SERVER=https://remote.example REX_SESSION=session:unrelated
for scenario in missing-session existing-session existing-daily; do
	export HOME="$work/$scenario" KB_DAILY_DAY=20261123
	kb="$HOME/workspace/github.com/curtbushko/kb"
	mkdir -p "$kb/templates"
	for kind in daily monthly yearly; do printf '{{date}} {{time}}\n' >"$kb/templates/$kind.md"; done
	case "$scenario" in
	missing-session) printf '%s\n' '{"sessions":[],"windows":[]}' >"$KB_DAILY_STATE" ;;
	existing-session) printf '%s\n' '{"sessions":[{"session_id":"session:kb","label":"kb"}],"windows":[{"window_id":"window:notes","label":"notes"}]}' >"$KB_DAILY_STATE" ;;
	existing-daily) printf '%s\n' '{"sessions":[{"session_id":"session:kb","label":"kb"}],"windows":[{"window_id":"window:daily","label":"daily","focused_block_id":"block:shell","layers":[{"blocks":[{"block_id":"block:shell","label":"shell"}]}]}]}' >"$KB_DAILY_STATE" ;;
	esac
	: >"$KB_DAILY_CALLS"
	bash "$root/kb-daily" >"$work/output"
	socket="$HOME/.cache/kb-daily/daily.sock"
	[[ "$("$KB_DAILY_NVIM" --server "$socket" --remote-expr 'getcwd()')" == "$(cd "$kb" && pwd -P)" ]]
	"$KB_DAILY_NVIM" --server "$socket" --remote-expr 'execute("call setline(1, '\''Unsaved work'\'')")' >/dev/null
	# Another day reuses the same editor and retains yesterday's modified buffer.
	export KB_DAILY_DAY=20261124
	bash "$root/kb-daily" >>"$work/output"
	[[ "$("$KB_DAILY_NVIM" --server "$socket" --remote-expr "getbufvar('$kb/daily/20261123.md', '&modified')")" == 1 ]]
	[[ "$("$KB_DAILY_NVIM" --server "$socket" --remote-expr "getbufline('$kb/daily/20261123.md', 1)[0]")" == 'Unsaved work' ]]
	[[ "$("$KB_DAILY_NVIM" --server "$socket" --remote-expr 'expand("%:p")')" == "$kb/daily/20261124.md" ]]
	"$KB_DAILY_NVIM" --server "$socket" --remote-expr 'execute("call setline(1, '\''Unsaved today'\'')")' >/dev/null
	bash "$root/kb-daily" >>"$work/output"
	[[ "$("$KB_DAILY_NVIM" --server "$socket" --remote-expr 'getline(1)')" == 'Unsaved today' ]]
	[[ "$("$KB_DAILY_NVIM" --server "$socket" --remote-expr '&modified')" == 1 ]]
	jq -e '[.windows[] | select(.label == "daily")] | length == 1' "$KB_DAILY_STATE" >/dev/null
	jq -se '[.[] | select(.[2] == "split")] | length == 1' "$KB_DAILY_CALLS" >/dev/null
	jq -e '.windows[] | select(.label == "daily") | .layers[0].blocks[0] == {block_id:"block:shell",label:"shell"}' "$KB_DAILY_STATE" >/dev/null
	# Concurrent editor launch attempts do not create panes or type commands.
	mkdir "$socket.lock"
	: >"$KB_DAILY_CALLS"
	if bash "$root/kb-daily" >"$work/output" 2>&1; then exit 1; fi
	jq -se 'all(.[]; .[2] != "split" and .[2:4] != ["window","new"])' "$KB_DAILY_CALLS" >/dev/null
	mv "$socket.lock" "$work/$scenario-held-lock"
	# Ambiguous existing daily tabs must never trigger more creation.
	jq '.windows += [{window_id:"window:duplicate",label:"daily"}]' "$KB_DAILY_STATE" >"$KB_DAILY_STATE.next"
	mv "$KB_DAILY_STATE.next" "$KB_DAILY_STATE"
	: >"$KB_DAILY_CALLS"
	if bash "$root/kb-daily" >"$work/output" 2>&1; then exit 1; fi
	jq -se 'all(.[]; .[2] != "split" and .[2:4] != ["window","new"])' "$KB_DAILY_CALLS" >/dev/null
done
printf 'kb-daily reuses the real session helper, window and nvim buffers: passed\n'
