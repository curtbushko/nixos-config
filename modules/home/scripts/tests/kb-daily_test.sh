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
	else
		printf '%s\n' '{"window_id":"window:daily","block_ids":["block:daily"]}'
	fi
	;;
do)
	[[ "$*" == 'do session.select session_id=session:kb window_id=window:daily --json' ]] || exit 94
	[[ "${DAILY_NOTE_FAIL:-}" != focus ]] || exit 9
	printf 'null\n'
	;;
*) exit 95 ;;
esac
MOCK
printf '#!/usr/bin/env bash\nexit 96\n' >"$work/bin/nvim"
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
	jq -se --arg kb "$kb" --arg editor "$work/bin/nvim" '
		map(select(.[0] != "whoami")) == [
			["kb-session"],
			["-S","unix:///test/rex.sock","ls","--json"],
			["-S","unix:///test/rex.sock","window","new","-s","session:kb","daily","-c",$kb,"--shell=none","--json","--",$editor,($kb + "/daily/20261123.md")],
			["-S","unix:///test/rex.sock","do","session.select","session_id=session:kb","window_id=window:daily","--json"]
		]' "$DAILY_NOTE_LOG" >/dev/null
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

for failure in session window focus invalid-window; do
	setup_case "$failure"
	if DAILY_NOTE_FAIL="$failure" bash "$script" >"$work/output" 2>&1; then exit 1; fi
	[[ -f "$kb/daily/20261123.md" ]]
	grep -Fq "$kb/daily/20261123.md" "$work/output"
	if [[ "$failure" != focus ]]; then
		jq -se 'all(.[]; .[3] != "session.select")' "$DAILY_NOTE_LOG" >/dev/null
	fi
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
printf 'kb-daily tests passed\n'
