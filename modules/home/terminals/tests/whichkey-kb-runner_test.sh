#!/usr/bin/env bash
set -euo pipefail
for tool in nix jq bash mktemp shellcheck shfmt; do command -v "$tool" >/dev/null; done
repo="$(cd "$(dirname "${BASH_SOURCE[0]}")/../../../.." && pwd)"
cd "$repo"
work="$(mktemp -d)"
profile="$work/profile with 'quotes'/bin"
logs="$work/state with 'quotes'/rex-whichkey"
mkdir -p "$profile"
KB_TEST_PATH="$profile:/usr/bin:/bin" KB_TEST_PROFILE="$profile" KB_TEST_LOGS="$logs" nix eval --impure --raw --expr '
  let
    lock = builtins.fromJSON (builtins.readFile ./flake.lock);
    source = builtins.fetchTree lock.nodes.nixpkgs.locked;
    pkgs = import source.outPath {system = builtins.currentSystem;};
  in import ./modules/home/terminals/rex/kb-action.nix {
    inherit (pkgs) lib;
    binPath = builtins.getEnv "KB_TEST_PATH";
    profileBin = builtins.getEnv "KB_TEST_PROFILE";
    logDir = builtins.getEnv "KB_TEST_LOGS";
  }
' >"$work/body"
printf '#!/usr/bin/env bash\n' >"$work/runner"
while IFS= read -r line; do printf '%s\n' "$line"; done <"$work/body" >>"$work/runner"
for name in kb-daily kb-note kb-session; do
	cat >"$profile/$name" <<'MOCK'
#!/usr/bin/env bash
set -euo pipefail
[[ "${PATH%%:*}" == *"profile with 'quotes'/bin" ]]
printf 'arg=<%s>\n' "$@"
printf 'stderr captured\n' >&2
MOCK
	chmod +x "$profile/$name"
	env -i PATH=/usr/bin:/bin HOME="$work" /bin/bash "$work/runner" "$name" "literal \$HOME; touch BAD" 'a b'
	grep -Fq "arg=<literal \$HOME; touch BAD>" "$logs/$name.log"
	grep -Fq 'arg=<a b>' "$logs/$name.log"
	grep -q 'stderr captured' "$logs/$name.log"
	[[ -n "$(find "$logs/$name.log" -type f -perm 600)" ]]
done
if /bin/bash "$work/runner" kb-calendar >"$work/output" 2>&1; then exit 1; fi
grep -q 'unsupported KB script' "$work/output"
if /bin/bash "$work/runner" arbitrary-command >"$work/output" 2>&1; then exit 1; fi
if /bin/bash "$work/runner" >"$work/output" 2>&1; then exit 1; fi
shellcheck "$work/runner"
shfmt -d "$work/runner"
printf 'Which-key generated KB runner: passed\n'
