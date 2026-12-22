# Run with: nix-instantiate --eval --strict systems/x86_64-linux/gamingrig/tests/wifi.nix
let
  host = import ../default.nix {
    config.sops.secrets.wifi-env.path = "/run/secrets/wifi-env";
    inputs = {};
    lib = {};
    pkgs = {};
  };
  secret = host.sops.secrets.wifi-env;
  profiles = host.networking.networkmanager.ensureProfiles;
  wifi = profiles.profiles.vr-wifi;
in
  assert host.networking.networkmanager.enable;
  assert secret.format == "dotenv";
  assert secret.key == "";
  assert secret.mode == "0400";
  assert builtins.elem "wifi-environment.service" secret.restartUnits;
  assert builtins.elem "NetworkManager-ensure-profiles.service" secret.restartUnits;
  assert profiles.environmentFiles == ["/run/wifi-environment/environment"];
  assert host.systemd.services.wifi-environment.before == ["NetworkManager-ensure-profiles.service"];
  assert host.systemd.services.wifi-environment.requiredBy == ["NetworkManager-ensure-profiles.service"];
  assert host.systemd.services.wifi-environment.serviceConfig.RuntimeDirectoryMode == "0700";
  assert host.systemd.services.wifi-environment.serviceConfig.UMask == "0077";
  assert wifi.connection.type == "wifi";
  assert wifi.connection.autoconnect;
  assert wifi.connection.interface-name == "wlp9s0";
  assert wifi.wifi.mode == "infrastructure";
  assert wifi.wifi.ssid == "$VR_SSID";
  assert wifi.wifi-security.key-mgmt == "wpa-psk";
  assert wifi.wifi-security.psk == "$VR_PASSWORD";
  assert wifi.ipv4.method == "auto";
  assert wifi.ipv6.method == "auto";
  assert host.networking.interfaces.eno1.wakeOnLan.enable; true
