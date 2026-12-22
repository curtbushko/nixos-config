#!/usr/bin/env bash
set -euo pipefail

for cmd in nix bash git mktemp mkdir mv ln grep stat tee chmod shellcheck shfmt; do
	command -v "$cmd" >/dev/null
done

repo=$(git rev-parse --show-toplevel)
fixtures=$(mktemp -d)
export STEAMVR_TEST_HOME="$fixtures/home"
export STEAMVR_TEST_LIBCAP="$fixtures/libcap"
export STEAMVR_TEST_CALLS="$fixtures/calls"
launcher="$STEAMVR_TEST_HOME/.local/share/Steam/steamapps/common/SteamVR/bin/linux64/vrcompositor-launcher"
mkdir -p "${launcher%/*}" "$STEAMVR_TEST_LIBCAP/bin"
printf '#!/usr/bin/env bash\nexit 0\n' >"$launcher"

# The mock checks that activation passes an open file, not a mutable user path.
tee "$STEAMVR_TEST_LIBCAP/bin/setcap" >/dev/null <<'MOCK'
#!/usr/bin/env bash
set -euo pipefail
[[ "$1" == cap_sys_nice=eip ]]
[[ "$2" == /proc/self/fd/9 && -f "$2" ]]
printf '%s\n' "$(stat -Lc %i "$2")" >> "$STEAMVR_TEST_CALLS"
exit "${STEAMVR_TEST_FAILURE:-0}"
MOCK
chmod +x "$STEAMVR_TEST_LIBCAP/bin/setcap"

nix eval --impure --raw --expr '
  let
    flake = builtins.getFlake ("git+file://" + toString '"$repo"');
    pkgs = import flake.inputs.nixpkgs { system = "x86_64-linux"; };
    module = import ('"$repo"' + "/modules/nixos/services/vr/default.nix") {
      pkgs = pkgs // { libcap = builtins.getEnv "STEAMVR_TEST_LIBCAP"; };
      lib = pkgs.lib // { mkIf = condition: value: if condition then value else {}; };
      config = {
        ns.services.vr.enable = true;
        users.users.curtbushko.home = builtins.getEnv "STEAMVR_TEST_HOME";
      };
    };
  in module.config.system.activationScripts.steamvrCapabilities.text
' >"$fixtures/activation.sh"

shellcheck -s bash "$fixtures/activation.sh"
# Nix indentation is checked by Alejandra; normalize extracted shell for shfmt.
shfmt "$fixtures/activation.sh" >"$fixtures/activation-formatted.sh"
shfmt -d "$fixtures/activation-formatted.sh"

bash "$fixtures/activation.sh"
[[ $(<"$STEAMVR_TEST_CALLS") == "$(stat -Lc %i "$launcher")" ]]
# Reapplication must run even when the launcher already existed previously.
bash "$fixtures/activation.sh"
[[ $(grep -c . "$STEAMVR_TEST_CALLS") == 2 ]]
mv "$STEAMVR_TEST_CALLS" "$fixtures/valid-calls"

mv "$launcher" "$fixtures/original-launcher"
bash "$fixtures/activation.sh"
[[ ! -e "$STEAMVR_TEST_CALLS" ]]
ln -s "$fixtures/original-launcher" "$launcher"
bash "$fixtures/activation.sh"
[[ ! -e "$STEAMVR_TEST_CALLS" ]]
mv "$launcher" "$fixtures/symlink"
ln "$fixtures/original-launcher" "$launcher"
bash "$fixtures/activation.sh"
[[ ! -e "$STEAMVR_TEST_CALLS" ]]
mv "$launcher" "$fixtures/hardlink"
mkdir "$launcher"
bash "$fixtures/activation.sh"
[[ ! -e "$STEAMVR_TEST_CALLS" ]]
mv "$launcher" "$fixtures/directory"
printf '#!/usr/bin/env bash\nexit 0\n' >"$launcher"

# A capability-setting failure should warn, without failing system activation.
STEAMVR_TEST_FAILURE=1 bash "$fixtures/activation.sh" >"$fixtures/failure.log" 2>&1
grep -q 'could not apply' "$fixtures/failure.log"
printf 'SteamVR activation tests passed (fixtures: %s)\n' "$fixtures"
