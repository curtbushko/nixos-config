#!/usr/bin/env bash
set -euo pipefail
for tool in jq mktemp mkdir chmod bash tee; do
	command -v "$tool" >/dev/null
done
fixture=$(mktemp -d)
mkdir -p "$fixture/bin"
tee "$fixture/bin/nmcli" >/dev/null <<'MOCK'
#!/usr/bin/env bash
set -euo pipefail
[[ "$*" == *"--rescan no"* || "$*" == *"DEVICE,TYPE"* ]] || exit 1
[[ "${MOCK_FAIL:-0}" == 0 ]] || exit 1
if [[ "$*" == *"DEVICE,TYPE"* ]]; then
	printf 'wlp9s0:wifi\nwlusb:wifi\n'
else
	printf '%s\n' "${MOCK_ROWS-*:${MOCK_SIGNAL:-65}:${MOCK_SSID:-buddhaweb-5g}}"
fi
MOCK
chmod +x "$fixture/bin/nmcli"
export PATH="$fixture/bin:$PATH"
script="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)/waybar-wifi"
output=$(bash "$script" wlp9s0)
jq -e '.text == "󰤨 buddhaweb-5g 65%" and .class == "connected"' <<<"$output" >/dev/null
output=$(MOCK_SIGNAL=0 bash "$script" wlp9s0)
jq -e '.text == "󰤨 buddhaweb-5g 0%"' <<<"$output" >/dev/null
output=$(MOCK_SSID='a:b "quoted" <wifi>' bash "$script" 'wlp*')
jq -e '.text == "󰤨 a:b \"quoted\" <wifi> 65%"' <<<"$output" >/dev/null
for rows in '' ':90:other' '*:bad:home' '*:101:home'; do
	output=$(MOCK_ROWS="$rows" bash "$script" wlp9s0)
	jq -e '.class == "disconnected"' <<<"$output" >/dev/null
done
output=$(MOCK_FAIL=1 bash "$script" wlp9s0)
jq -e '.class == "unavailable"' <<<"$output" >/dev/null
printf 'Waybar Wi-Fi tests passed (fixtures: %s)\n' "$fixture"
