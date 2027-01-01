{
  lib,
  stdenvNoCC,
  fetchurl,
  fetchzip,
  autoPatchelfHook,
  makeWrapper,
  nodejs,
  testers,
  runCommand,
  alsa-lib,
  at-spi2-atk,
  cairo,
  cups,
  dbus,
  expat,
  glib,
  gtk3,
  nspr,
  nss,
  libx11,
  libxcb,
  libxcomposite,
  libxdamage,
  libxext,
  libxfixes,
  libxrandr,
  libgbm,
  libxkbcommon,
  libGL,
  vulkan-loader,
  pango,
  stdenv,
  udev,
  coreutils,
  procps,
  glibc,
  ...
}: let
  sources = {
    aarch64-darwin = {
      target = "darwin-arm64";
      sha256 = "13772f67803ac73d9567b3925b9c61b6c976b5de700ba877de075d283aed4858";
    };
    x86_64-darwin = {
      target = "darwin-x64";
      sha256 = "aa71e8c3829b9af17ab7508131e7883c16e42ecfc9ef308b5edab5d2017002e9";
    };
    aarch64-linux = {
      target = "linux-arm64";
      sha256 = "f9657b30120ff0bc7927d2302b4bece80e06550c30853657e39ee0b774617438";
    };
    x86_64-linux = {
      target = "linux-x64";
      sha256 = "745c2ae5ec2cf67e4319ebda32eb4b5c04279a30c085f6124e2c9f967af5ecd5";
    };
  };
  source = sources.${stdenvNoCC.hostPlatform.system};
  isLinux = stdenvNoCC.hostPlatform.isLinux;
  runtimeLibraries = [libGL vulkan-loader udev gtk3];
in
  stdenvNoCC.mkDerivation (finalAttrs: {
    pname = "terminal-browser";
    version = "0.20.0";

    src = fetchurl {
      url = "https://terminal-browser.sh/install/dl/stable/v${finalAttrs.version}/terminal-browser-${source.target}.tar.gz";
      inherit (source) sha256;
    };

    nativeBuildInputs = [makeWrapper] ++ lib.optionals isLinux [autoPatchelfHook];
    buildInputs = lib.optionals isLinux [
      alsa-lib
      at-spi2-atk
      cairo
      cups
      dbus
      expat
      glib
      gtk3
      nspr
      nss
      libx11
      libxcb
      libxcomposite
      libxdamage
      libxext
      libxfixes
      libxrandr
      libgbm
      libxkbcommon
      pango
      stdenv.cc.cc.lib
      udev
    ];
    # Electron loads graphics drivers and GTK dynamically.
    runtimeDependencies = lib.optionals isLinux (map lib.getLib runtimeLibraries);

    # AppleDouble sidecars invalidate the sealed Electron bundle on macOS.
    unpackPhase = ''
      runHook preUnpack
      tar -xzf "$src" --exclude='._*' ${lib.optionalString isLinux "--exclude='terminal-browser/bin/node'"}
      sourceRoot=terminal-browser
      runHook postUnpack
    '';

    dontBuild = true;
    # Preserve the signed macOS Electron bundle and bundled native helpers.
    dontStrip = true;

    installPhase = ''
      runHook preInstall
      mkdir -p "$out/lib/terminal-browser" "$out/bin"
      cp -R . "$out/lib/terminal-browser/"
      ${lib.optionalString isLinux ''
        # The patched upstream Node binary crashes in the dynamic loader on Linux.
        ln -s ${lib.getExe nodejs} "$out/lib/terminal-browser/bin/node"
      ''}
      makeWrapper "$out/lib/terminal-browser/bin/terminal-browser" "$out/bin/terminal-browser" \
        --prefix PATH : ${lib.makeBinPath ([coreutils] ++ lib.optionals isLinux [procps glibc.bin])}${lib.optionalString stdenvNoCC.hostPlatform.isDarwin ":/bin"}
      runHook postInstall
    '';

    passthru.tests.version = testers.testVersion {
      package = finalAttrs.finalPackage;
      version = "terminal-browser v${finalAttrs.version}";
    };

    passthru.extensions = import ./extensions.nix {inherit fetchurl fetchzip;};

    passthru.darkreader = fetchzip {
      name = "darkreader-chromium-4.9.138";
      url = "https://github.com/darkreader/darkreader/releases/download/v4.9.138/darkreader-chrome-mv3.zip";
      hash = "sha256-1JloAo/A/8JUFhIMyCcZmWFw2NTP4YkQ4E4LpuVl1XY=";
      stripRoot = false;
    };

    passthru.tests.darkreader = runCommand "terminal-browser-darkreader" {} ''
      test -f "${finalAttrs.finalPackage.darkreader}/manifest.json"
      test -f "${finalAttrs.finalPackage.darkreader}/background/index.js"
      test -f "${finalAttrs.finalPackage.darkreader}/inject/index.js"
      touch "$out"
    '';

    meta = {
      description = "Chromium-based browser inside your terminal";
      homepage = "https://github.com/zenbu-labs/terminal-browser";
      license = lib.licenses.mit;
      sourceProvenance = [lib.sourceTypes.binaryNativeCode];
      platforms = builtins.attrNames sources;
      mainProgram = "terminal-browser";
    };
  })
