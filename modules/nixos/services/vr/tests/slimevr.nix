let
  flake = builtins.getFlake ("git+file://" + toString ../../../../..);
  pkgs = import flake.inputs.nixpkgs {system = "x86_64-linux";};
  lib = pkgs.lib;
  evaluate = enable:
    (import ../default.nix {
      pkgs = pkgs // {steam.override = args: args;};
      inputs = flake.inputs;
      lib =
        lib
        // {
          mkIf = condition: value:
            if condition
            then value
            else {};
        };
      config = {
        ns.services.vr = {inherit enable;};
        users.users.curtbushko.home = "/home/curtbushko";
      };
    }).config;
  config = evaluate true;
  isSlimeVR = package: builtins.elem (lib.getName package) ["slimevr" "slimevr-server"];
in
  assert lib.assertMsg (!(lib.any isSlimeVR config.environment.systemPackages)) "SlimeVR must not be installed";
  assert lib.assertMsg (!(lib.any isSlimeVR (config.services.udev.packages or []))) "Full SlimeVR package must not be used for udev rules";
  assert lib.assertMsg (lib.any (package: lib.getName package == "slimevr-udev-rules") (config.services.udev.packages or [])) "Expected the rules-only SlimeVR udev package";
  assert lib.assertMsg (builtins.elem 6969 (config.networking.firewall.allowedUDPPorts or [])) "Expected SlimeVR tracker UDP port 6969 to be open";
  assert lib.assertMsg (!(builtins.elem 6969 (config.networking.firewall.allowedTCPPorts or []))) "SlimeVR tracker port does not require TCP";
  assert lib.assertMsg (config.security.polkit.enablePkexecWrapper or false) "Expected authenticated pkexec for SteamVR setup";
  assert lib.assertMsg ((config.system.activationScripts.steamvrCapabilities.deps or []) == ["users"]) "Expected SteamVR capability activation after user setup";
  assert lib.assertMsg ((config.programs.steam.package.extraArgs or "") == "-pipewire -vrlinkforceenable") "Expected VR Link flags on every Steam launch";
  assert lib.assertMsg (builtins.all (port: builtins.elem port config.networking.firewall.allowedUDPPorts) [10400 10401]) "Expected VR streaming UDP ports";
  assert lib.assertMsg ((config.programs.steam.package.extraEnv.QT_QPA_PLATFORM or "") == "xcb") "Expected X11 for SteamVR's legacy Qt monitor";
  assert lib.assertMsg (builtins.elem pkgs.libSM config.programs.steam.extraPackages && builtins.elem pkgs.libICE config.programs.steam.extraPackages) "Expected X11 session libraries for SteamVR's xcb plugin";
  assert evaluate false == {}; true
