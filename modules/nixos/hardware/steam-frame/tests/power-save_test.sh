#!/usr/bin/env bash
set -euo pipefail

for tool in nix mktemp sed mkdir mv grep shellcheck; do
	command -v "$tool" >/dev/null
done

fixture=$(mktemp -d)
nix eval --impure --raw --expr '
  (import ./modules/nixos/hardware/steam-frame/default.nix {
    config.ns.hardware.steam-frame.enable = true;
    lib.mkEnableOption = _: {};
    lib.mkIf = condition: value: if condition then value else {};
    pkgs = {};
  }).config.systemd.services."steam-frame-disable-ips@".script
' >"$fixture/original.sh"
shellcheck -s bash "$fixture/original.sh"
sed "s|/sys/|$fixture/sys/|g; s|sleep 1|sleep 0|g" "$fixture/original.sh" >"$fixture/run.sh"

mkdir -p "$fixture/bin" "$fixture/sys/class/net/wlfixture/phy80211" "$fixture/sys/kernel/debug/ieee80211/phy-fixture/rtw89"
export PATH="$fixture/bin:$PATH"
export IW_CALLS="$fixture/iw-calls"
printf '' >"$IW_CALLS"
cat >"$fixture/bin/iw" <<'EOF'
#!/usr/bin/env bash
set -euo pipefail
printf '%s\n' "$*" >>"$IW_CALLS"
exit "${IW_EXIT:-0}"
EOF
chmod +x "$fixture/bin/iw"
printf 'phy-fixture\n' >"$fixture/sys/class/net/wlfixture/phy80211/name"
bitmap="$fixture/sys/kernel/debug/ieee80211/phy-fixture/rtw89/disable_dm"

# Keep unrelated bits and make repeated application idempotent.
printf 'Disabled DM: 0x4\n' >"$bitmap"
bash "$fixture/run.sh" wlfixture
grep -qx '0x24' "$bitmap"
bash "$fixture/run.sh" wlfixture
grep -qx '0x24' "$bitmap"
[[ $(grep -cx 'dev wlfixture set power_save off' "$IW_CALLS") == 2 ]]

# A failed standard power-save operation must not report success.
printf '0x4\n' >"$bitmap"
if IW_EXIT=1 bash "$fixture/run.sh" wlfixture >"$fixture/error" 2>&1; then
	printf 'Failed iw operation was ignored\n' >&2
	exit 1
fi
grep -qx '0x4' "$bitmap"

printf 'unexpected output\n' >"$bitmap"
if bash "$fixture/run.sh" wlfixture >"$fixture/error" 2>&1; then
	printf 'Malformed debugfs data was accepted\n' >&2
	exit 1
fi
grep -qx 'unexpected output' "$bitmap"

if bash "$fixture/run.sh" '../wlfixture' >"$fixture/error" 2>&1; then
	printf 'Invalid interface name was accepted\n' >&2
	exit 1
fi

# A disappearing device or unavailable debugfs must fail, not report success.
if bash "$fixture/run.sh" missing >"$fixture/error" 2>&1; then
	printf 'Missing device was accepted\n' >&2
	exit 1
fi
mv "$bitmap" "$fixture/saved-bitmap"
if bash "$fixture/run.sh" wlfixture >"$fixture/error" 2>&1; then
	printf 'Unavailable debugfs was accepted\n' >&2
	exit 1
fi
grep -q 'rtw89 debugfs unavailable' "$fixture/error"
printf 'Steam Frame power-save fixture tests passed\n'
