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
      pkgs.iw = "iw-fixture";
    };
  cfg = (evaluate true).config;
  nm = cfg.networking.networkmanager.settings;
  unit = cfg.systemd.services."steam-frame-disable-ips@";
  reconcile = cfg.systemd.services.steam-frame-reconcile;
  timer = cfg.systemd.timers.steam-frame-reconcile;
in
  assert (evaluate false).config == {};
  assert cfg.hardware.wirelessRegulatoryDatabase;
  assert builtins.elem "iw-fixture" cfg.environment.systemPackages;
  assert nm."device-steam-frame-dongle".match-device == "driver:rtw89_8852cu";
  assert nm."device-steam-frame-dongle"."wifi.scan-rand-mac-address" == false;
  assert nm."connection-steam-frame-dongle".match-device == "driver:rtw89_8852cu";
  assert nm."connection-steam-frame-dongle"."wifi.cloned-mac-address" == "permanent";
  assert nm."connection-steam-frame-dongle"."wifi.powersave" == 2;
  assert (builtins.head cfg.boot.kernelPatches).structuredExtraConfig.RTW89_DEBUGFS == "y";
  assert (builtins.head cfg.boot.kernelPatches).patch == null;
  assert unit.serviceConfig.Type == "oneshot";
  assert unit.serviceConfig.TimeoutStartSec == 15;
  assert unit.scriptArgs == "%i";
  assert unit.bindsTo == ["sys-subsystem-net-devices-%i.device"];
  assert builtins.match ".*28de.*2432.*SYSTEMD_WANTS.*" cfg.services.udev.extraRules != null;
  assert reconcile.after == ["NetworkManager.service"];
  assert reconcile.serviceConfig.Type == "oneshot";
  assert reconcile.serviceConfig.RuntimeDirectory == "steam-frame-adapter";
  assert reconcile.serviceConfig.RuntimeDirectoryPreserve == true;
  assert reconcile.serviceConfig.RuntimeDirectoryMode == "0700";
  assert timer.wantedBy == ["timers.target"];
  assert timer.timerConfig.OnUnitInactiveSec == "10s"; true
