#!/usr/bin/env bash
set -euo pipefail

for tool in nix sed mktemp dirname diff grep stat shellcheck; do
	command -v "$tool" >/dev/null
done

# Fixtures only; never read deployed credentials.
fixture=$(mktemp -d)
export WIFI_TEST_INPUT="$fixture/input"
export WIFI_TEST_SED WIFI_TEST_GREP
WIFI_TEST_SED=$(dirname "$(dirname "$(command -v sed)")")
WIFI_TEST_GREP=$(dirname "$(dirname "$(command -v grep)")")
export RUNTIME_DIRECTORY="$fixture"

nix eval --impure --raw --expr '
  let host = import ./systems/x86_64-linux/gamingrig/default.nix {
    config.sops.secrets.wifi-env.path = builtins.getEnv "WIFI_TEST_INPUT";
    pkgs.gnused = builtins.getEnv "WIFI_TEST_SED";
    pkgs.gnugrep = builtins.getEnv "WIFI_TEST_GREP";
    # mktemp fixture paths contain no shell metacharacters.
    lib.escapeShellArg = value: value;
    inputs = {};
  }; in host.systemd.services.wifi-environment.script
' >"$fixture/normalize.sh"
shellcheck -s bash "$fixture/normalize.sh"

password="VR_PASSWORD='a \$literal \`value\` \$(touch sentinel)'"
printf '%s\n' '# fixture' 'export VR_SSID="Fixture Wi-Fi"' "export $password" 'export UNRELATED="excluded"' >"$WIFI_TEST_INPUT"
printf '%s\n' 'VR_SSID="Fixture Wi-Fi"' "$password" >"$fixture/expected"
(cd "$fixture" && bash normalize.sh)
diff -u "$fixture/expected" "$fixture/environment"
[[ ! -e "$fixture/sentinel" ]]
[[ $(stat -c %a "$fixture/environment") == 600 ]]

printf '%s\n' 'VR_SSID="Fixture Wi-Fi"' 'VR_PASSWORD="fixture-password"' >"$WIFI_TEST_INPUT"
bash "$fixture/normalize.sh"
diff -u "$WIFI_TEST_INPUT" "$fixture/environment"

printf '%s\n' 'export VR_SSID="Fixture Wi-Fi"' >"$WIFI_TEST_INPUT"
if bash "$fixture/normalize.sh" >"$fixture/output" 2>&1; then
	printf 'Missing password was accepted\n' >&2
	exit 1
fi
if grep -q 'Fixture Wi-Fi' "$fixture/output"; then
	printf 'Failure output exposed a fixture value\n' >&2
	exit 1
fi
printf 'Wi-Fi environment fixture tests passed\n'
