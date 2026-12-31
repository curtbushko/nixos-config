#!/usr/bin/env bash
set -euo pipefail
for tool in jq mktemp mkdir chmod grep flock; do command -v "$tool" >/dev/null; done
root=$(pwd)
fixture=$(mktemp -d)
export FIXTURE="$fixture" HOME="$fixture/home" XDG_RUNTIME_DIR="$fixture/runtime"
mkdir -p "$HOME/.config/vr-session" "$XDG_RUNTIME_DIR" "$fixture/bin"
export VR_SESSION_CONFIG="$HOME/.config/vr-session/config.json"
jq -n --arg root "$fixture" '{games:{alyx:{appId:"546560",name:"Half-Life Alyx"}},steam:($root+"/bin/steam")}' >"$VR_SESSION_CONFIG"
tee "$fixture/bin/command" >/dev/null <<'MOCK'
#!/usr/bin/env bash
set -euo pipefail
name="${0##*/}"
printf '%s %s\n' "$name" "$*" >>"$FIXTURE/calls"
if [[ "$name" == systemctl && "${START_FAIL:-0}" == 1 ]]; then exit 1; fi
if [[ "$name" == steam && "${STEAM_FAIL:-0}" == 1 ]]; then exit 1; fi
case "$name" in curl | ss | pgrep | probe | register) exit 97 ;; esac
MOCK
for name in systemctl steam notify-send curl ss pgrep probe register; do ln -s command "$fixture/bin/$name"; done
chmod +x "$fixture/bin/command"
export PATH="$fixture/bin:$PATH"
script="$root/modules/home/scripts/vr-session"
assert_absent() {
	if grep -Eq "$1" "$fixture/calls"; then
		printf 'Unexpected call matching %s\n' "$1" >&2
		exit 1
	fi
}
: >"$fixture/calls"
bash "$script" --help
bash "$script" launch alyx
grep -qx 'systemctl --user start --no-block vr-game@546560.service' "$fixture/calls"
if bash "$script" launch '546560;touch bad'; then exit 1; fi
: >"$fixture/calls"
bash "$script" run 546560
# Only start requests, in order; no process/driver/pose/readiness introspection.
awk '
/systemctl --user start vr-steam-client.service/ {steam=NR}
/systemctl --user start vr-session.target/ {helpers=NR}
/steam steam:\/\/rungameid\/250820/ {runtime=NR}
/steam steam:\/\/rungameid\/546560/ {game=NR}
END {if (!(helpers && steam>helpers && runtime>steam && game>runtime)) exit 1}
' "$fixture/calls"
assert_absent 'probe|register|curl|pgrep|^ss |walkinplace|status|is-active|stop|kill'
: >"$fixture/calls"
if START_FAIL=1 bash "$script" run 546560; then exit 1; fi
assert_absent '^steam '
: >"$fixture/calls"
if STEAM_FAIL=1 bash "$script" run 546560; then exit 1; fi
assert_absent 'steam steam://rungameid/546560'
: >"$fixture/calls"
bash "$script" stop
grep -qx 'systemctl --user stop vr-session.target' "$fixture/calls"
assert_absent '^steam |kill|stop steam|stop vrserver'
flock "$XDG_RUNTIME_DIR/vr-session/launch.lock" sleep 2 &
locker=$!
sleep 0.1
if bash "$script" run 546560; then exit 1; fi
wait "$locker"
printf 'Ordered-start launcher tests passed (fixtures: %s)\n' "$fixture"
