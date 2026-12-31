#!/usr/bin/env bash
set -euo pipefail

for tool in nix mktemp sed mkdir ln grep shellcheck; do
	command -v "$tool" >/dev/null
done
fixture=$(mktemp -d)
export FIXTURE="$fixture"
nix eval --impure --raw --expr '
  (import ./modules/nixos/hardware/steam-frame/default.nix {
    config.ns.hardware.steam-frame.enable = true;
    lib.mkEnableOption = _: {};
    lib.mkIf = condition: value: if condition then value else {};
    pkgs = {};
  }).config.systemd.services.steam-frame-reconcile.script
' >"$fixture/original.sh"
shellcheck -s bash "$fixture/original.sh"
sed "s|/sys/|$fixture/sys/|g; s|/run/steam-frame-adapter|$fixture/state|g" "$fixture/original.sh" >"$fixture/run.sh"
mkdir -p "$fixture/bin" "$fixture/state" "$fixture/sys/class/net" "$fixture/drivers/rtw89_8852cu"

tee "$fixture/bin/nmcli" >/dev/null <<'MOCK'
#!/usr/bin/env bash
set -euo pipefail
printf '%s\n' "$*" >>"$FIXTURE/calls"
case "$*" in
	'-g GENERAL.STATE device show '*) printf '%s\n' "${MOCK_STATE:-30 (disconnected)}" ;;
	'-g UUID connection show') printf '%s\n' 11111111-1111-1111-1111-111111111111 22222222-2222-2222-2222-222222222222 ;;
	'-g connection.id connection show uuid 11111111-'*) printf '%s\n' 'home wifi' ;;
	'-g connection.id connection show uuid 22222222-'*) printf '%s\n' 'Steam Frame Wireless Adapter' ;;
	'-g 802-11-wireless.ssid connection show uuid '*) printf '%s\n' "${MOCK_SSID:-frame_TEST123}" ;;
	'-g 802-11-wireless-security.key-mgmt connection show uuid '*) printf '%s\n' "${MOCK_KEY:-wpa-psk}" ;;
	'-g 802-11-wireless-security.pmf connection show uuid '*) printf '%s\n' "${MOCK_PMF:-0 (default)}" ;;
	'connection modify uuid '*) [[ "${MOCK_MODIFY_FAIL:-0}" == 0 ]] ;;
	'device set '*) : ;;
	'--wait 0 connection up uuid '*) [[ "${MOCK_UP_FAIL:-0}" == 0 ]] ;;
	*) printf 'Unexpected nmcli arguments: %s\n' "$*" >&2; exit 1 ;;
esac
MOCK
tee "$fixture/bin/systemctl" >/dev/null <<'MOCK'
#!/usr/bin/env bash
set -euo pipefail
printf 'systemctl %s\n' "$*" >>"$FIXTURE/calls"
case "$*" in
	'is-active --quiet NetworkManager.service') [[ "${MOCK_NM_ACTIVE:-1}" == 1 ]] ;;
	'show --property=InvocationID --value NetworkManager.service')
		printf '%s\n' "${MOCK_NM_INVOCATION-aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa}"
		;;
	'start steam-frame-disable-ips@'*) [[ "${MOCK_IPS_FAIL:-0}" == 0 ]] ;;
	*) printf 'Unexpected systemctl arguments: %s\n' "$*" >&2; exit 1 ;;
esac
MOCK
tee "$fixture/bin/iw" >/dev/null <<'MOCK'
#!/usr/bin/env bash
set -euo pipefail
[[ "$*" == 'reg get' ]]
printf 'global\ncountry %s: DFS-FCC\n' "${MOCK_COUNTRY:-CA}"
MOCK
chmod +x "$fixture/bin/"*
export PATH="$fixture/bin:$PATH"

adapter() {
	local iface="$1" vendor="$2" product="$3" index="$4"
	mkdir -p "$fixture/sys/class/net/$iface" "$fixture/usb/$iface/interface"
	ln -s "$fixture/usb/$iface/interface" "$fixture/sys/class/net/$iface/device"
	ln -s "$fixture/drivers/rtw89_8852cu" "$fixture/usb/$iface/interface/driver"
	printf '%s\n' "$vendor" >"$fixture/usb/$iface/idVendor"
	printf '%s\n' "$product" >"$fixture/usb/$iface/idProduct"
	printf '%s\n' "$index" >"$fixture/sys/class/net/$iface/ifindex"
}

assert_no_call() {
	if grep -Eq "$1" "$fixture/calls"; then
		printf 'Unexpected call matching: %s\n' "$1" >&2
		exit 1
	fi
}

# Ignore absent adapters and other hardware using the same driver.
adapter wlother 1234 2432 1
bash "$fixture/run.sh"
[[ ! -e "$fixture/calls" ]]
adapter wlwrong 28de 9999 2
bash "$fixture/run.sh"
[[ ! -e "$fixture/calls" ]]
adapter wlframe 28de 2432 3

# Do not cache channel availability until a non-world regulatory domain exists.
MOCK_COUNTRY=00 bash "$fixture/run.sh"
assert_no_call 'managed no'

# First discovery refreshes just this adapter, applies IPS, and fixes security.
: >"$fixture/calls"
bash "$fixture/run.sh"
grep -qx 'device set wlframe managed no' "$fixture/calls"
grep -qx 'device set wlframe managed yes' "$fixture/calls"
grep -qx 'systemctl start steam-frame-disable-ips@wlframe.service' "$fixture/calls"
grep -qx 'connection modify uuid 22222222-2222-2222-2222-222222222222 802-11-wireless-security.key-mgmt sae 802-11-wireless-security.pmf 3' "$fixture/calls"
grep -qx -- '--wait 0 connection up uuid 22222222-2222-2222-2222-222222222222 ifname wlframe' "$fixture/calls"
assert_no_call 'connection modify uuid 11111111'

# No periodic resets/reconnections; repair a later Steam overwrite without reset.
: >"$fixture/calls"
MOCK_KEY=sae MOCK_PMF='3 (required)' bash "$fixture/run.sh"
assert_no_call 'managed no|connection modify|connection up|systemctl start'
: >"$fixture/calls"
bash "$fixture/run.sh"
grep -q 'connection modify' "$fixture/calls"
assert_no_call 'managed no'

# Preserve an active stream even on first service start or a profile overwrite.
printf '4\n' >"$fixture/sys/class/net/wlframe/ifindex"
: >"$fixture/calls"
MOCK_STATE='100 (connected)' bash "$fixture/run.sh"
assert_no_call 'managed no|connection up'

# A fresh attachment reusing the same name gets one new refresh.
printf '5\n' >"$fixture/sys/class/net/wlframe/ifindex"
: >"$fixture/calls"
bash "$fixture/run.sh"
grep -q 'device set wlframe managed no' "$fixture/calls"

# A misleading profile name must not modify a non-Frame SSID.
: >"$fixture/calls"
MOCK_SSID=home_wifi bash "$fixture/run.sh"
assert_no_call 'connection modify|connection up'

# Failed writes must not trigger a connection using the uncorrected profile.
: >"$fixture/calls"
if MOCK_MODIFY_FAIL=1 bash "$fixture/run.sh"; then
	printf 'Failed profile update was ignored\n' >&2
	exit 1
fi
assert_no_call 'connection up'
# A NetworkManager restart with the same interface index gets one new refresh.
export MOCK_KEY=sae MOCK_PMF='3 (required)'
export MOCK_NM_INVOCATION=bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb
: >"$fixture/calls"
bash "$fixture/run.sh"
grep -qx 'device set wlframe managed no' "$fixture/calls"
grep -qx "$MOCK_NM_INVOCATION:5" "$fixture/state/wlframe"
: >"$fixture/calls"
bash "$fixture/run.sh"
assert_no_call 'managed no|connection up|systemctl start'

# A new NM generation must not reset an already-connected adapter.
export MOCK_NM_INVOCATION=cccccccccccccccccccccccccccccccc
: >"$fixture/calls"
MOCK_STATE='100 (connected)' bash "$fixture/run.sh"
assert_no_call 'managed no|connection up'
grep -qx "$MOCK_NM_INVOCATION:5" "$fixture/state/wlframe"

# Do nothing while NM is inactive or its invocation ID is unavailable.
for invocation in '' invalid; do
	: >"$fixture/calls"
	MOCK_NM_INVOCATION="$invocation" bash "$fixture/run.sh"
	assert_no_call 'managed no|connection modify|connection up|systemctl start'
done
: >"$fixture/calls"
MOCK_NM_ACTIVE=0 bash "$fixture/run.sh"
assert_no_call 'managed no|connection modify|connection up|systemctl start'

# Failed initialization must keep the previous marker and remain retryable.
export MOCK_NM_INVOCATION=dddddddddddddddddddddddddddddddd
for failure in MOCK_IPS_FAIL MOCK_MODIFY_FAIL MOCK_UP_FAIL; do
	: >"$fixture/calls"
	if env "$failure=1" MOCK_KEY=wpa-psk MOCK_PMF=0 bash "$fixture/run.sh"; then
		printf 'Recovery failure was ignored: %s\n' "$failure" >&2
		exit 1
	fi
	grep -qx 'cccccccccccccccccccccccccccccccc:5' "$fixture/state/wlframe"
done
: >"$fixture/calls"
bash "$fixture/run.sh"
grep -qx 'device set wlframe managed no' "$fixture/calls"
grep -qx "$MOCK_NM_INVOCATION:5" "$fixture/state/wlframe"
printf 'Steam Frame reconciliation fixture tests passed (fixtures: %s)\n' "$fixture"
