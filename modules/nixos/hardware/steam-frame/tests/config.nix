# Run with: nix-instantiate --eval --strict modules/nixos/hardware/steam-frame/tests/config.nix
let
  evaluate = enabled:
    import ../default.nix {
      config.ns.hardware.steam-frame.enable = enabled;
      lib = {
        kernel.yes = "y";
        mkEnableOption = description: {inherit description;};
        mkIf = condition: value:
          if condition
          then value
          else {};
      };
      pkgs = {};
    };
  cfg = (evaluate true).config;
  nm = cfg.networking.networkmanager.settings;
  unit = cfg.systemd.services."steam-frame-disable-ips@";
in
  assert (evaluate false).config == {};
  assert nm."device-steam-frame-dongle".match-device == "driver:rtw89_8852cu";
  assert nm."device-steam-frame-dongle"."wifi.scan-rand-mac-address" == false;
  assert nm."connection-steam-frame-dongle".match-device == "driver:rtw89_8852cu";
  assert nm."connection-steam-frame-dongle"."wifi.cloned-mac-address" == "permanent";
  assert (builtins.head cfg.boot.kernelPatches).structuredExtraConfig.RTW89_DEBUGFS == "y";
  assert (builtins.head cfg.boot.kernelPatches).patch == null;
  assert unit.serviceConfig.Type == "oneshot";
  assert unit.serviceConfig.TimeoutStartSec == 15;
  assert unit.scriptArgs == "%i";
  assert unit.bindsTo == ["sys-subsystem-net-devices-%i.device"];
  assert builtins.match ".*28de.*2432.*SYSTEMD_WANTS.*" cfg.services.udev.extraRules != null; true
