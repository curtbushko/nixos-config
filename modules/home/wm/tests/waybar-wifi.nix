# Run with: nix-instantiate --eval --strict modules/home/wm/tests/waybar-wifi.nix
let
  evaluate = wifiInterface:
    import ../waybar.nix {
      config.ns.wm.niri = {
        enable = true;
        inherit wifiInterface;
      };
      lib = {
        mkIf = condition: value:
          if condition
          then value
          else {};
        escapeShellArg = value: "'${value}'";
      };
      pkgs = {
        stdenv.hostPlatform.isLinux = true;
        networkmanager = "networkmanager";
        jq = "jq";
        writeShellApplication = args:
          assert args.runtimeInputs == ["networkmanager" "jq"];
          assert args.text == builtins.readFile ../../scripts/waybar-wifi; "/fixture/waybar-wifi";
      };
    };
  gamingrig = import (../../../../homes + "/x86_64-linux/curtbushko@gamingrig/default.nix") {
    pkgs = {};
    inputs = {};
  };
  bar = builtins.head (evaluate gamingrig.ns.wm.niri.wifiInterface).config.programs.waybar.settings;
  defaultBar = builtins.head (evaluate "wlp*").config.programs.waybar.settings;
  wifi = bar."custom/wifi";
in
  assert builtins.head bar.modules-left == "group/network";
  assert bar."group/network".modules == ["network" "custom/wifi"];
  assert wifi.exec == "/fixture/waybar-wifi/bin/waybar-wifi 'wlp9s0'";
  assert defaultBar."custom/wifi".exec == "/fixture/waybar-wifi/bin/waybar-wifi 'wlp*'";
  assert wifi.return-type == "json";
  assert wifi.escape;
  assert wifi.interval == 5;
  assert bar.network.format-ethernet != ""; true
