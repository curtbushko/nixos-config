#!/usr/bin/env bash
set -euo pipefail
command -v jq >/dev/null
script="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)/kb-daily"
work="$(mktemp -d)"
mkdir -p "$work/bin"
export DAILY_NOTE_LOG="$work/calls" REX_SERVER=https://remote.example REX_SESSION=session:unrelated
cat >"$work/bin/date" <<'MOCK'
#!/usr/bin/env bash
set -euo pipefail
case "$1" in
+%Y%m%d) printf '20261123\n' ;;
+%H:%M) printf '12:24\n' ;;
+%Y) printf '2026\n' ;;
+%B) printf 'November\n' ;;
+%m) printf '11\n' ;;
+%d) printf '23\n' ;;
*) exit 90 ;;
esac
MOCK
cat >"$work/bin/kb-session" <<'MOCK'
#!/usr/bin/env bash
set -euo pipefail
for name in 20261123 202611 2026; do
	[[ -f "$HOME/workspace/github.com/curtbushko/kb/daily/$name.md" ]] || exit 91
done
printf '["kb-session"]\n' >>"$DAILY_NOTE_LOG"
[[ "${DAILY_NOTE_FAIL:-}" != session ]]
MOCK
cat >"$work/bin/rex" <<'MOCK'
#!/usr/bin/env bash
set -euo pipefail
[[ -z "${REX_SERVER:-}" ]] || exit 92
jq -cn --args '$ARGS.positional' -- "$@" >>"$DAILY_NOTE_LOG"
if [[ "$*" == 'whoami --json' ]]; then
	printf '%s\n' '{"principal":{"transport":"unix"},"endpoint":"unix:///test/rex.sock"}'
	exit
fi
[[ "$1" == -S && "$2" == unix:///test/rex.sock ]] || exit 93
shift 2
case "$1" in
ls)
	printf '%s\n' '{"sessions":[{"session_id":"session:kb","label":"kb"}]}'
	;;
window)
	[[ "${DAILY_NOTE_FAIL:-}" != window ]] || exit 9
	if [[ "${DAILY_NOTE_FAIL:-}" == invalid-window ]]; then
		printf '{}\n'
	elif [[ "${DAILY_NOTE_EMPTY:-}" == true ]]; then
		printf '%s\n' '{"windows":[{"window_id":"window:daily","label":"daily","focused_block_id":"block:shell","layers":[{"blocks":[]}]}]}'
	else
		printf '%s\n' '{"windows":[{"window_id":"window:daily","label":"daily","focused_block_id":"block:daily","layers":[{"blocks":[{"block_id":"block:daily","label":"kb-daily"}]}]}]}'
	fi
	;;
split)
	[[ "$*" == *'--label kb-daily --shell=none --json -- '* ]] || exit 95
	[[ "$*" == *' --listen '* ]] || exit 95
	printf '%s\n' '{"block_ids":["block:daily"]}'
	;;
block)
	[[ "$*" == 'block call -s session:kb -b block:daily process' ]]
	pid=42
	if [[ "${DAILY_NOTE_CHILD:-}" == true ]]; then pid=41; fi
	if [[ "${DAILY_NOTE_FAIL:-}" == wrong-pid ]]; then pid=43; fi
	jq -cn --argjson pid "$pid" '{child:{pid:$pid,name:"nvim"},foreground:{pid:$pid,name:"nvim"}}'
	;;
focus) [[ "$*" == 'focus -s session:kb block:daily' ]] ;;
zoom) [[ "$*" == 'zoom -s session:kb block:daily --on' ]] ;;
do)
	[[ "$*" == 'do session.select session_id=session:kb window_id=window:daily --json' ]] || exit 94
	[[ "${DAILY_NOTE_FAIL:-}" != focus ]] || exit 9
	printf 'null\n'
	;;
*) exit 95 ;;
esac
MOCK
cat >"$work/bin/nvim" <<'MOCK'
#!/usr/bin/env bash
set -euo pipefail
jq -cn --args '$ARGS.positional' -- nvim "$@" >>"$DAILY_NOTE_LOG"
[[ "$1" == --server && "$3" == --remote-expr ]]
if [[ "$4" == 'getpid()' ]]; then
	[[ "${DAILY_NOTE_FAIL:-}" != rpc ]] || exit 9
	printf '42\n'
fi
MOCK
cat >"$work/bin/ps" <<'MOCK'
#!/usr/bin/env bash
set -euo pipefail
[[ "$*" == '-o ppid= -p 42' ]] || exit 9
printf '41\n'
MOCK
chmod +x "$work/bin/"*
export PATH="$work/bin:$PATH"
setup_case() {
	export HOME="$work/$1"
	kb="$HOME/workspace/github.com/curtbushko/kb"
	mkdir -p "$kb/templates"
	for kind in daily monthly yearly; do
		printf '%s {{date:MMMM}} {{date:MM}} {{date:DD}} {{date:YYYY}} {{date}} {{time}}\ndate: {{date}} {{time}}\n' "$kind" >"$kb/templates/$kind.md"
	done
	: >"$DAILY_NOTE_LOG"
}
assert_navigation() {
	jq -se --arg kb "$kb" '
		(map(select(.[0] != "whoami" and .[0] != "nvim")) == [
			["kb-session"],
			["-S","unix:///test/rex.sock","ls","--json"],
			["-S","unix:///test/rex.sock","window","ls","-s","session:kb","--json"],
			["-S","unix:///test/rex.sock","window","ls","-s","session:kb","--json"],
			["-S","unix:///test/rex.sock","block","call","-s","session:kb","-b","block:daily","process"],
			["-S","unix:///test/rex.sock","focus","-s","session:kb","block:daily"],
			["-S","unix:///test/rex.sock","zoom","-s","session:kb","block:daily","--on"],
			["-S","unix:///test/rex.sock","do","session.select","session_id=session:kb","window_id=window:daily","--json"]
		]) and
		any(.[]; .[0] == "nvim" and (.[-1] | contains($kb + "/daily/20261123.md")))' "$DAILY_NOTE_LOG" >/dev/null
}
setup_case fresh
bash "$script"
grep -qx 'daily November 11 23 2026 2026-11-23 12:24' "$kb/daily/20261123.md"
grep -qx 'monthly November 11 23 2026 2026-11-23 12:24' "$kb/daily/202611.md"
grep -qx 'yearly November 11 23 2026 2026-11-23 12:24' "$kb/daily/2026.md"
for name in 20261123 202611 2026; do
	grep -qx 'date: 2026-11-23 12:24' "$kb/daily/$name.md"
done
assert_navigation

# Neovim 0.12's TUI can own a separate RPC server child process.
setup_case editor-child
DAILY_NOTE_CHILD=true bash "$script"
assert_navigation

# Each existing note is independently preserved; only missing notes need templates.
for existing in 20261123 202611 2026 all; do
	setup_case "existing-$existing"
	mkdir -p "$kb/daily"
	for pair in '20261123 daily' '202611 monthly' '2026 yearly'; do
		read -r name kind <<<"$pair"
		if [[ "$existing" == all || "$existing" == "$name" ]]; then
			printf 'Existing %s\n' "$name" >"$kb/daily/$name.md"
			mv "$kb/templates/$kind.md" "$kb/templates/$kind.unused"
		fi
	done
	bash "$script"
	for name in 20261123 202611 2026; do
		if [[ "$existing" == all || "$existing" == "$name" ]]; then
			grep -qx "Existing $name" "$kb/daily/$name.md"
		fi
	done
	assert_navigation
done

setup_case missing-template
mv "$kb/templates/daily.md" "$kb/templates/daily.unused"
if bash "$script" >"$work/output" 2>&1; then exit 1; fi
[[ ! -e "$kb/daily/20261123.md" ]]
jq -se 'all(.[]; .[0] != "kb-session" and .[2] != "window")' "$DAILY_NOTE_LOG" >/dev/null

for failure in session window focus invalid-window wrong-pid rpc; do
	setup_case "$failure"
	if DAILY_NOTE_FAIL="$failure" bash "$script" >"$work/output" 2>&1; then exit 1; fi
	[[ -f "$kb/daily/20261123.md" ]]
	grep -Fq "$kb/daily/20261123.md" "$work/output"
	if [[ "$failure" != focus ]]; then
		jq -se 'all(.[]; .[3] != "session.select")' "$DAILY_NOTE_LOG" >/dev/null
	fi
	if [[ "$failure" == wrong-pid || "$failure" == rpc ]]; then
		jq -se 'all(.[]; .[0] != "nvim" or .[-1] == "getpid()")' "$DAILY_NOTE_LOG" >/dev/null
	fi
	[[ ! -d "$HOME/.cache/kb-daily/daily.sock.lock" ]]
done
# Creation-only mode ensures notes without creating or selecting a Rex tab.
setup_case ensure-today
bash "$script" --ensure
[[ -f "$kb/daily/20261123.md" && -f "$kb/daily/202611.md" && -f "$kb/daily/2026.md" ]]
[[ ! -s "$DAILY_NOTE_LOG" ]]
setup_case ensure-other
bash "$script" --ensure 20240229
grep -qx 'daily February 02 29 2024 2024-02-29 12:24' "$kb/daily/20240229.md"
grep -qx 'date: 2024-02-29 12:24' "$kb/daily/20240229.md"
[[ ! -f "$kb/daily/202402.md" && ! -f "$kb/daily/2024.md" ]]
[[ ! -s "$DAILY_NOTE_LOG" ]]
printf 'User edits\n' >"$kb/daily/20240229.md"
bash "$script" --ensure 20240229
grep -qx 'User edits' "$kb/daily/20240229.md"
for invalid in 20230229 20260431 20261301 20260001 20261100 00000101 '../bad' '20261123;false'; do
	if bash "$script" --ensure "$invalid" >"$work/output" 2>&1; then exit 1; fi
done
# Opening a new note reuses the daily pane, or launches it if absent.
for state in running missing; do
	setup_case "open-$state"
	path="$kb/a 'quoted' note.md"
	printf 'New note\n' >"$path"
	DAILY_NOTE_EMPTY="$([[ "$state" == missing ]] && printf true || printf false)" bash "$script" --open "$path"
	jq -se --arg path "${path//\'/\'\'}" --arg state "$state" '
		any(.[]; .[0] == "nvim" and .[-1] != "getpid()" and (.[-1] | contains($path))) and
		([.[] | select(.[2] == "split")] | length) == (if $state == "missing" then 1 else 0 end) and
		all(.[]; .[2] != "window" or .[3] == "ls")
	' "$DAILY_NOTE_LOG" >/dev/null
	grep -qx 'New note' "$path"
done
setup_case open-missing-file
if bash "$script" --open "$kb/missing.md" >"$work/output" 2>&1; then exit 1; fi
[[ ! -s "$DAILY_NOTE_LOG" ]]
printf 'kb-daily tests passed\n'
