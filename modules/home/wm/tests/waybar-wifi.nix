# Run with: nix-instantiate --eval --strict modules/home/wm/tests/waybar-wifi.nix
let
  module = import ../waybar.nix {
    config.ns.wm.niri.enable = true;
    lib.mkIf = condition: value:
      if condition
      then value
      else {};
    pkgs.stdenv.hostPlatform.isLinux = true;
  };
  bar = builtins.head module.config.programs.waybar.settings;
  wifi = bar."network#wifi";
in
  assert builtins.head bar.modules-left == "group/network";
  assert bar."group/network".modules == ["network" "network#wifi"];
  assert wifi.interface == "wlp*";
  assert builtins.match ".*[{]essid[}].*" wifi.format-wifi != null;
  assert builtins.match ".*[{]signalStrength[}].*" wifi.format-wifi != null;
  assert wifi.format-disconnected != "";
  assert wifi.format-disabled != "";
  assert wifi.tooltip-format-wifi != "";
  assert bar.network.format-ethernet != ""; true
