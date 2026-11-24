#!/usr/bin/env bash
set -euo pipefail
command -v jq >/dev/null
script="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)/kb-note"
work="$(mktemp -d)"
mkdir -p "$work/bin"
export KB_NOTE_LOG="$work/calls" KB_NOTE_WORK="$work"
export REX_SERVER=https://remote.example REX_SESSION=session:unrelated
cat >"$work/bin/rex" <<'MOCK'
#!/usr/bin/env bash
set -euo pipefail
[[ -z "${REX_SERVER:-}" ]] || exit 90
jq -cn --args '$ARGS.positional' -- "$@" >>"$KB_NOTE_LOG"
if [[ "$*" == 'whoami --json' ]]; then
	printf '%s\n' '{"principal":{"transport":"unix"},"endpoint":"unix:///test/rex.sock"}'
	exit
fi
[[ "$1" == -S && "$2" == unix:///test/rex.sock ]] || exit 91
shift 2
case "$1" in
do)
	if [[ "$2" == session.select ]]; then
		[[ "$*" == 'do session.select session_id=session:kb window_id=window:note --json' ]] || exit 92
		[[ "${KB_NOTE_FAIL:-}" != focus ]] || exit 9
		printf 'null\n'
		exit
	fi
	[[ "$*" == 'do ui_input question={"title":"New note title?"} --json' ]] || {
		printf 'Expected the init.lua ui_input action, not a CLI script\n' >&2
		exit 92
	}
	[[ "${KB_NOTE_FAIL:-}" != prompt ]] || exit 9
	printf '%s\n' "$KB_NOTE_REPLY"
	;;
ls)
	printf '%s\n' '{"sessions":[{"session_id":"session:kb","label":"kb"}]}'
	;;
window)
	[[ "$2" == new ]] || exit 92
	[[ -f "$HOME/workspace/github.com/curtbushko/kb/20261123-090000.md" ]] || exit 93
	[[ "${KB_NOTE_FAIL:-}" != window ]] || exit 9
	if [[ -n "${KB_NOTE_WINDOW_REPLY:-}" ]]; then
		printf '%s\n' "$KB_NOTE_WINDOW_REPLY"
	else
		printf '%s\n' '{"window_id":"window:note","block_ids":["block:note"]}'
	fi
	;;
*) exit 94 ;;
esac
MOCK
cat >"$work/bin/kb-session" <<'MOCK'
#!/usr/bin/env bash
set -euo pipefail
[[ -f "$HOME/workspace/github.com/curtbushko/kb/20261123-090000.md" ]] || exit 95
printf '["kb-session"]\n' >>"$KB_NOTE_LOG"
[[ "${KB_NOTE_FAIL:-}" != session ]]
MOCK
cat >"$work/bin/date" <<'MOCK'
#!/usr/bin/env bash
set -euo pipefail
case "$1" in
+%Y%m%d-%H%M%S) printf '20261123-090000\n' ;;
+%Y-%m-%d) printf '2026-11-23\n' ;;
+%H:%M) printf '09:00\n' ;;
*) exit 96 ;;
esac
MOCK
printf '#!/usr/bin/env bash\nexit 97\n' >"$work/bin/nvim"
chmod +x "$work/bin/"*
export PATH="$work/bin:$PATH"

setup_case() {
	export HOME="$work/$1"
	kb="$HOME/workspace/github.com/curtbushko/kb"
	mkdir -p "$kb/templates"
	printf '# {{title}}\nDate: {{date}} {{time}}\nAgain: {{title}}\n' >"$kb/templates/new_note.md"
	: >"$KB_NOTE_LOG"
}
assert_no_note() {
	local notes=("$kb/"*.md)
	[[ ! -e "${notes[0]}" ]]
	jq -se 'all(.[]; .[0] != "kb-session" and .[2] != "window")' "$KB_NOTE_LOG" >/dev/null
}

setup_case cancelled
export KB_NOTE_REPLY='{"reason":"cancelled"}'
bash "$script"
assert_no_note

setup_case success
export KB_NOTE_TITLE="A & B ^ \\\\ \"quoted\" \$(touch SHOULD_NOT_EXIST) {{date}}"
KB_NOTE_REPLY="$(jq -cn --arg title "$KB_NOTE_TITLE" '{value:$title}')"
export KB_NOTE_REPLY
bash "$script"
note="$kb/20261123-090000.md"
expected="$(printf '# %s\nDate: 2026-11-23 09:00\nAgain: %s\n' "$KB_NOTE_TITLE" "$KB_NOTE_TITLE")"
[[ "$(<"$note")" == "$expected" ]]
# The GUI-started server cannot resolve programs from the caller's PATH.
jq -se --arg title "$KB_NOTE_TITLE" --arg kb "$kb" --arg note "$note" --arg editor "$work/bin/nvim" '
	map(select(.[0] == "kb-session" or .[2] == "window" or .[3] == "session.select")) as $calls |
	$calls[0] == ["kb-session"] and
	$calls[1] == ["-S","unix:///test/rex.sock","window","new","-s","session:kb",$title,"-c",$kb,"--shell=none","--json","--",$editor,$note] and
	$calls[2] == ["-S","unix:///test/rex.sock","do","session.select","session_id=session:kb","window_id=window:note","--json"] and
	($calls | length) == 3
' "$KB_NOTE_LOG" >/dev/null

# Timestamp collisions must not overwrite an existing note or open another window.
: >"$KB_NOTE_LOG"
if bash "$script" >"$work/output" 2>&1; then exit 1; fi
[[ "$(<"$note")" == "$expected" ]]
jq -se 'all(.[]; .[0] != "kb-session" and .[2] != "window")' "$KB_NOTE_LOG" >/dev/null

for reason in timeout no_client unsupported busy failed; do
	setup_case "$reason"
	KB_NOTE_REPLY="$(jq -cn --arg reason "$reason" '{reason:$reason}')"
	if bash "$script" >"$work/output" 2>&1; then exit 1; fi
	assert_no_note
done
for reply in '{"value":""}' '{"value":"   "}' 'null' 'invalid json'; do
	setup_case "invalid-$RANDOM"
	KB_NOTE_REPLY="$reply"
	if bash "$script" >"$work/output" 2>&1; then exit 1; fi
	assert_no_note
done
setup_case prompt-error
if KB_NOTE_FAIL=prompt bash "$script" >"$work/output" 2>&1; then exit 1; fi
assert_no_note

setup_case missing-template
mv "$kb/templates/new_note.md" "$kb/templates/unused.md"
KB_NOTE_REPLY='{"value":"Missing template"}'
if bash "$script" >"$work/output" 2>&1; then exit 1; fi
assert_no_note

for failure in session window focus; do
	setup_case "$failure"
	KB_NOTE_REPLY='{"value":"Retained note"}'
	if KB_NOTE_FAIL="$failure" bash "$script" >"$work/output" 2>&1; then exit 1; fi
	grep -qx '# Retained note' "$kb/20261123-090000.md"
	grep -Fq "$kb/20261123-090000.md" "$work/output"
done
# A malformed creation response must not switch to an arbitrary tab/session.
setup_case invalid-window
KB_NOTE_REPLY='{"value":"Retained note"}'
export KB_NOTE_WINDOW_REPLY='{}'
if bash "$script" >"$work/output" 2>&1; then exit 1; fi
[[ -f "$kb/20261123-090000.md" ]]
jq -se 'all(.[]; .[3] != "session.select")' "$KB_NOTE_LOG" >/dev/null
printf 'kb-note tests passed\n'
