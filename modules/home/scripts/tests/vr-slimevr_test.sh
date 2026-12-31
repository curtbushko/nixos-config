#!/usr/bin/env bash
set -euo pipefail
for tool in jq mktemp mkdir chmod grep; do command -v "$tool" >/dev/null; done
root=$(pwd)
fixture=$(mktemp -d)
export FIXTURE="$fixture" VR_SESSION_CONFIG="$fixture/config.json"
mkdir -p "$fixture/bin"
jq -n --arg root "$fixture" '{slimevrServer:($root+"/bin/backend"),slimevrGui:($root+"/bin/gui")}' >"$VR_SESSION_CONFIG"
tee "$fixture/bin/command" >/dev/null <<'MOCK'
#!/usr/bin/env bash
set -euo pipefail
name="${0##*/}"
printf '%s %s\n' "$name" "$*" >>"$FIXTURE/calls"
if [[ "$name" == systemctl && "${START_FAIL:-0}" == 1 ]]; then exit 1; fi
case "$name" in curl | ss | pgrep | probe) exit 97 ;; esac
MOCK
for name in backend gui systemctl curl ss pgrep probe; do ln -s command "$fixture/bin/$name"; done
chmod +x "$fixture/bin/command"
export PATH="$fixture/bin:$PATH"
script="$root/modules/home/scripts/vr-slimevr"
assert_absent() {
	if grep -Eq "$1" "$fixture/calls"; then
		printf 'Unexpected call matching %s\n' "$1" >&2
		exit 1
	fi
}
: >"$fixture/calls"
bash "$script" server
grep -qx 'backend run' "$fixture/calls"
assert_absent 'systemctl|gui|curl|^ss |pgrep|probe|steam|stop|kill'
: >"$fixture/calls"
bash "$script" gui
grep -qx 'systemctl --user start vr-slimevr.service' "$fixture/calls"
grep -qx 'gui --skip-server-if-running --ozone-platform=x11' "$fixture/calls"
awk '/systemctl/{start=NR} /^gui /{if (!start || NR<=start) exit 1; opened=1} END {if (!opened) exit 1}' "$fixture/calls"
assert_absent 'curl|^ss |pgrep|probe|steam|stop|kill'
: >"$fixture/calls"
if START_FAIL=1 bash "$script" gui; then exit 1; fi
assert_absent '^gui |^backend |stop|kill'
printf 'SlimeVR startup-order tests passed (fixtures: %s)\n' "$fixture"
