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
    hardware.wirelessRegulatoryDatabase = true;
    environment.systemPackages = [pkgs.iw];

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
        "wifi.powersave" = 2;
      };
    };

    # Steam may recreate its pairing profile; repair it without storing credentials.
    systemd.timers.steam-frame-reconcile = {
      wantedBy = ["timers.target"];
      timerConfig = {
        OnBootSec = "15s";
        OnUnitInactiveSec = "10s";
      };
    };
    systemd.services.steam-frame-reconcile = {
      description = "Reconcile Steam Frame adapter registration and WPA3 profile";
      after = ["NetworkManager.service"];
      wants = ["NetworkManager.service"];
      path = [pkgs.coreutils pkgs.gnugrep pkgs.networkmanager pkgs.iw pkgs.systemd];
      serviceConfig = {
        Type = "oneshot";
        TimeoutStartSec = 60;
        RuntimeDirectory = "steam-frame-adapter";
        RuntimeDirectoryMode = "0700";
        RuntimeDirectoryPreserve = true;
        UMask = "0077";
      };
      script = ''
        set -euo pipefail
        for tool in nmcli iw readlink systemctl grep; do
          command -v "$tool" >/dev/null
        done
        for net in /sys/class/net/*; do
          iface="''${net##*/}"
          [[ "$iface" =~ ^[a-zA-Z0-9_.:-]+$ && "$iface" != *..* ]] || continue
          device="$net/device"
          [[ -e "$device/driver" ]] || continue
          driver=$(readlink -f "$device/driver")
          [[ "''${driver##*/}" == rtw89_8852cu ]] || continue
          [[ -r "$device/../idVendor" && -r "$device/../idProduct" ]] || continue
          [[ "$(<"$device/../idVendor")" == 28de && "$(<"$device/../idProduct")" == 2432 ]] || continue
          state=$(nmcli -g GENERAL.STATE device show "$iface")
          state="''${state%% *}"
          # Wait for udev readiness and preserve explicitly unmanaged devices.
          [[ "$state" != 10 && "$state" != 20 ]] || continue
          # Do not let the supplicant cache the world domain before local rules arrive.
          iw reg get | grep -q '^country [A-Z][A-Z]:' || continue
          index=$(<"$net/ifindex")
          marker="/run/steam-frame-adapter/$iface"
          systemctl is-active --quiet NetworkManager.service || continue
          invocation=$(systemctl show --property=InvocationID --value NetworkManager.service)
          [[ "$invocation" =~ ^[[:xdigit:]]{32}$ ]] || continue
          generation="$invocation:$index"
          initialized=false
          refreshed=false
          if [[ ! -f "$marker" || "$(<"$marker")" != "$generation" ]]; then
            if [[ "$state" != 100 ]]; then
              # Refresh only this interface's stale supplicant channel table.
              trap 'nmcli device set "$iface" managed yes' EXIT
              nmcli device set "$iface" managed no
              nmcli device set "$iface" managed yes
              trap - EXIT
              refreshed=true
            fi
            systemctl start "steam-frame-disable-ips@$iface.service"
            initialized=true
          fi
          profiles=$(nmcli -g UUID connection show)
          while IFS= read -r uuid; do
            [[ -n "$uuid" ]] || continue
            name=$(nmcli -g connection.id connection show uuid "$uuid")
            [[ "$name" == 'Steam Frame Wireless Adapter' ]] || continue
            ssid=$(nmcli -g 802-11-wireless.ssid connection show uuid "$uuid")
            [[ "$ssid" =~ ^frame_[a-zA-Z0-9]+$ ]] || continue
            key=$(nmcli -g 802-11-wireless-security.key-mgmt connection show uuid "$uuid")
            pmf=$(nmcli -g 802-11-wireless-security.pmf connection show uuid "$uuid")
            changed=false
            if [[ "$key" != sae || "''${pmf%% *}" != 3 ]]; then
              nmcli connection modify uuid "$uuid" \
                802-11-wireless-security.key-mgmt sae \
                802-11-wireless-security.pmf 3
              changed=true
            fi
            # Never bounce an active stream or retry an unchanged profile every tick.
            if [[ "$state" != 100 && ( "$changed" == true || "$refreshed" == true ) ]]; then
              nmcli --wait 0 connection up uuid "$uuid" ifname "$iface"
            fi
          done <<< "$profiles"
          if [[ "$initialized" == true ]]; then
            # Do not acknowledge partial recovery or a concurrent NM restart.
            systemctl is-active --quiet NetworkManager.service || continue
            current=$(systemctl show --property=InvocationID --value NetworkManager.service)
            [[ "$current" == "$invocation" ]] || continue
            printf '%s\n' "$generation" > "$marker"
          fi
        done
      '';
    };

    # Run outside the udev worker and repeat for each newly attached dongle.
    services.udev.extraRules = ''
      ACTION=="add", SUBSYSTEM=="net", ATTRS{idVendor}=="28de", ATTRS{idProduct}=="2432", TAG+="systemd", ENV{SYSTEMD_WANTS}+="steam-frame-disable-ips@$name.service"
    '';
    systemd.services."steam-frame-disable-ips@" = {
      description = "Disable inactive power save on Steam Frame adapter %i";
      bindsTo = ["sys-subsystem-net-devices-%i.device"];
      after = ["sys-subsystem-net-devices-%i.device"];
      path = [pkgs.coreutils pkgs.gnugrep pkgs.iw];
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
        # Standard Wi-Fi power save is separate from rtw89 inactive power save.
        command -v iw >/dev/null
        iw dev "$iface" set power_save off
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
