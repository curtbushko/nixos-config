# Run with nix-instantiate --eval --strict modules/home/gaming/tests/vr-driver.nix
let
  pkg = import ../../../../packages/slimevr-openvr-driver/default.nix {
    lib.licenses.asl20 = "Apache-2.0";
    stdenvNoCC.mkDerivation = value: value;
    stdenv.cc.cc.lib = "compiler-runtime";
    fetchurl = value: value;
    autoPatchelfHook = "auto-patchelf";
    unzip = "unzip";
    jq = "jq";
  };
in
  assert pkg.version == "6.0.0";
  assert pkg.src.hash == "sha256-l+eyIQtQRqf7RST7QojtigBG3HkwrItK/xFDqHB2Ddc=";
  assert pkg.meta.platforms == ["x86_64-linux"];
  assert pkg.doInstallCheck;
  assert builtins.elem "auto-patchelf" pkg.nativeBuildInputs;
  assert builtins.match ".*driver_slimevr.so.*" pkg.installCheckPhase != null; true
