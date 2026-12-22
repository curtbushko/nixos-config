{
  config,
  lib,
  pkgs,
  ...
}: let
  cfg = config.ns.hardware.steam-frame;
in {
  options.ns.hardware.steam-frame.enable = lib.mkEnableOption "Steam Frame USB Wi-Fi dongle workarounds";

  config = lib.mkIf cfg.enable {
    # The per-device inactive-power-save control is exposed only through debugfs.
    boot.kernelPatches = [
      {
        name = "steam-frame-rtw89-debugfs";
        patch = null;
        structuredExtraConfig.RTW89_DEBUGFS = lib.kernel.yes;
      }
    ];

    # https://github.com/AnotherMike-exe/SteamFrameDongleFix
    # Avoid MAC-change resets without changing the motherboard Wi-Fi settings.
    networking.networkmanager.settings = {
      "device-steam-frame-dongle" = {
        match-device = "driver:rtw89_8852cu";
        "wifi.scan-rand-mac-address" = false;
      };
      "connection-steam-frame-dongle" = {
        match-device = "driver:rtw89_8852cu";
        "wifi.cloned-mac-address" = "permanent";
      };
    };

    # Run outside the udev worker and repeat for each newly attached dongle.
    services.udev.extraRules = ''
      ACTION=="add", SUBSYSTEM=="net", ATTRS{idVendor}=="28de", ATTRS{idProduct}=="2432", TAG+="systemd", ENV{SYSTEMD_WANTS}+="steam-frame-disable-ips@$name.service"
    '';
    systemd.services."steam-frame-disable-ips@" = {
      description = "Disable inactive power save on Steam Frame adapter %i";
      bindsTo = ["sys-subsystem-net-devices-%i.device"];
      after = ["sys-subsystem-net-devices-%i.device"];
      path = [pkgs.coreutils pkgs.gnugrep];
      serviceConfig = {
        Type = "oneshot";
        TimeoutStartSec = 15;
      };
      scriptArgs = "%i";
      script = ''
        set -euo pipefail
        iface="$1"
        if [[ ! "$iface" =~ ^[a-zA-Z0-9_.:-]+$ || "$iface" == *..* ]]; then
          printf 'Invalid interface name\n' >&2
          exit 1
        fi
        read -r phy < "/sys/class/net/$iface/phy80211/name"
        if [[ ! "$phy" =~ ^phy[a-zA-Z0-9_-]+$ ]]; then
          printf 'Invalid wireless PHY name\n' >&2
          exit 1
        fi
        bitmap="/sys/kernel/debug/ieee80211/$phy/rtw89/disable_dm"
        for ((attempt = 0; attempt < 10; attempt++)); do
          [[ -r "$bitmap" && -w "$bitmap" ]] && break
          sleep 1
        done
        if [[ ! -r "$bitmap" || ! -w "$bitmap" ]]; then
          printf 'rtw89 debugfs unavailable; requires CONFIG_RTW89_DEBUGFS and writable debugfs\n' >&2
          exit 1
        fi
        mask=$(grep -oE '0x[[:xdigit:]]{1,8}' "$bitmap")
        if [[ ! "$mask" =~ ^0x[[:xdigit:]]{1,8}$ ]]; then
          printf 'Unexpected rtw89 debugfs bitmap\n' >&2
          exit 1
        fi
        # RTW89_DM_INACTIVE_PS is bit 5; preserve every other debug setting.
        printf '0x%x\n' "$((mask | 0x20))" > "$bitmap"
        mask=$(grep -oE '0x[[:xdigit:]]{1,8}' "$bitmap")
        if [[ ! "$mask" =~ ^0x[[:xdigit:]]{1,8}$ ]] || (( (mask & 0x20) == 0 )); then
          printf 'Failed to disable rtw89 inactive power save\n' >&2
          exit 1
        fi
        printf 'Steam Frame inactive power save disabled on %s\n' "$iface"
      '';
    };
  };
}
