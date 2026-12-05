#!/usr/bin/env bash
set -euo pipefail
command -v jq >/dev/null
script="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)/kb-note"
work="$(mktemp -d)"
mkdir -p "$work/bin"
export KB_NOTE_LOG="$work/calls"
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
[[ "$*" == '-S unix:///test/rex.sock do ui_input question={"title":"New note title?"} --json' ]] || exit 91
[[ "${KB_NOTE_FAIL:-}" != prompt ]] || exit 9
printf '%s\n' "$KB_NOTE_REPLY"
MOCK
cat >"$work/bin/kb-daily" <<'MOCK'
#!/usr/bin/env bash
set -euo pipefail
[[ "$1" == --open && "$2" == "$HOME/workspace/github.com/curtbushko/kb/20261123-090000.md" ]] || exit 95
[[ -f "$2" ]] || exit 95
jq -cn --args '$ARGS.positional' -- kb-daily "$@" >>"$KB_NOTE_LOG"
[[ "${KB_NOTE_FAIL:-}" != daily ]]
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
	jq -se 'all(.[]; .[0] != "kb-daily")' "$KB_NOTE_LOG" >/dev/null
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
# Reuse the daily editor rather than creating a note window.
jq -se --arg note "$note" '
	map(select(.[0] == "kb-daily" or .[2] == "window" or .[3] == "session.select")) ==
	[["kb-daily", "--open", $note]]
' "$KB_NOTE_LOG" >/dev/null

# Timestamp collisions must not overwrite an existing note or open the editor.
: >"$KB_NOTE_LOG"
if bash "$script" >"$work/output" 2>&1; then exit 1; fi
[[ "$(<"$note")" == "$expected" ]]
jq -se 'all(.[]; .[0] != "kb-daily")' "$KB_NOTE_LOG" >/dev/null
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
setup_case daily-error
KB_NOTE_REPLY='{"value":"Retained note"}'
if KB_NOTE_FAIL=daily bash "$script" >"$work/output" 2>&1; then exit 1; fi
grep -qx '# Retained note' "$kb/20261123-090000.md"
grep -Fq "$kb/20261123-090000.md" "$work/output"
printf 'kb-note tests passed\n'
