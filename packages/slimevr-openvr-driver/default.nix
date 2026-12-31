{
  lib,
  stdenvNoCC,
  stdenv,
  fetchurl,
  autoPatchelfHook,
  unzip,
  jq,
}:
stdenvNoCC.mkDerivation {
  pname = "slimevr-openvr-driver";
  version = "6.0.0";
  src = fetchurl {
    url = "https://github.com/SlimeVR/SlimeVR-OpenVR-Driver/releases/download/v6.0.0/slimevr-openvr-driver-x64-linux.zip";
    hash = "sha256-l+eyIQtQRqf7RST7QojtigBG3HkwrItK/xFDqHB2Ddc=";
  };
  sourceRoot = "slimevr";
  nativeBuildInputs = [unzip autoPatchelfHook];
  buildInputs = [stdenv.cc.cc.lib];
  dontConfigure = true;
  dontBuild = true;
  installPhase = ''
    runHook preInstall
    mkdir -p "$out/lib/openvr/slimevr"
    cp -r bin resources driver.vrdrivermanifest "$out/lib/openvr/slimevr/"
    runHook postInstall
  '';
  doInstallCheck = true;
  nativeInstallCheckInputs = [jq];
  installCheckPhase = ''
    runHook preInstallCheck
    driver="$out/lib/openvr/slimevr"
    test -f "$driver/bin/linux64/driver_slimevr.so"
    test -d "$driver/resources/input"
    jq -e '.name == "slimevr" and .alwaysActivate == true' "$driver/driver.vrdrivermanifest"
    ldd "$driver/bin/linux64/driver_slimevr.so" > linkage.txt
    if grep -q 'not found' linkage.txt; then
      cat linkage.txt >&2
      exit 1
    fi
    runHook postInstallCheck
  '';
  meta = {
    description = "SlimeVR OpenVR driver, pinned upstream Linux release";
    homepage = "https://github.com/SlimeVR/SlimeVR-OpenVR-Driver";
    license = lib.licenses.asl20;
    platforms = ["x86_64-linux"];
  };
}
