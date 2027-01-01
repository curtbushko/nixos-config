{
  lib,
  rustPlatform,
  fetchFromGitHub,
  makeWrapper,
  git,
  runCommand,
  ...
}:
rustPlatform.buildRustPackage (finalAttrs: {
  pname = "diffbandit";
  # v0.3.0's binaries predate configurable themes.
  version = "0.3.0-unstable-2026-12-30";

  src = fetchFromGitHub {
    owner = "CoreyKaylor";
    repo = "diffbandit";
    rev = "f2539eeb49083a1b60d0df84feb745fa71532036";
    hash = "sha256-7zr6pESA5OtHE6pLPpvw9Je0wniwjNj51UBBo1MJv7o=";
  };

  # Upstream does not commit a lockfile; keep the resolved dependencies pinned.
  cargoLock.lockFile = ./Cargo.lock;
  postPatch = ''
    cp ${./Cargo.lock} Cargo.lock
  '';
  cargoBuildFlags = ["--workspace"];
  cargoTestFlags = ["--workspace"];
  nativeBuildInputs = [makeWrapper];
  nativeCheckInputs = [git];

  postInstall = ''
    install -Dm644 crates/diffbandit-ffi/include/diffbandit.h "$out/include/diffbandit.h"
    mkdir -p "$out/share/doc/diffbandit"
    cp LICENSE README.md "$out/share/doc/diffbandit/"
    wrapProgram "$out/bin/diffbandit" --prefix PATH : ${lib.makeBinPath [git]}
    ln -s diffbandit "$out/bin/git-diffbandit"
  '';

  passthru.tests.smoke = runCommand "diffbandit-smoke" {} ''
    bash ${./tests/smoke.sh} ${finalAttrs.finalPackage}
    touch "$out"
  '';

  meta = {
    description = "Terminal diff, merge, and Git/Jujutsu workbench";
    homepage = "https://github.com/CoreyKaylor/diffbandit";
    license = lib.licenses.asl20;
    platforms = lib.platforms.linux ++ lib.platforms.darwin;
    mainProgram = "diffbandit";
  };
})
