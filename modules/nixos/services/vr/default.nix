{
  config,
  lib,
  pkgs,
  ...
}: let
  inherit (lib) types mkOption mkIf;
  cfg = config.ns.services.vr;
  # Use only the upstream rules; the full package also pulls in the server.
  slimevrUdevRules = pkgs.runCommand "slimevr-udev-rules" {} ''
    install -Dm644 ${pkgs.slimevr.src}/gui/electron/resources/69-slimevr-devices.rules \
      "$out/lib/udev/rules.d/69-slimevr-devices.rules"
  '';
in {
  options.ns.services.vr = {
    enable = mkOption {
      type = types.bool;
      default = false;
      description = ''
        Whether to enable VR
      '';
    };
  };

  config = mkIf cfg.enable {
    # should allow scripts that use /bin/bash to work
    services.envfs.enable = true;

    services.udev.packages = [slimevrUdevRules];

    # SteamVR setup requests authenticated elevation to configure scheduling.
    security.polkit.enablePkexecWrapper = true;

    # SlimeVR tracker data and Steam Frame VR streaming.
    networking.firewall.allowedUDPPorts = [6969 10400 10401];

    environment.systemPackages = with pkgs; [
      android-tools
      libcap
      libdrm
      openvr
      openssl
      udev
      gobject-introspection
      mesa
      monado-vulkan-layers
      usbutils
      xdg-utils
      xdg-user-dirs
      # used by wabbajack installer (Skyrim VR)
      protontricks
      flatpak
      winetricks
      wineWow64Packages.stable
      wineWow64Packages.waylandFull
      freetype
      steamtinkerlaunch
      cemu
      python3
      python3Packages.pycairo
      python3Packages.pygobject3
    ];

    programs.steam = {
      enable = true;
      package = pkgs.steam.override {
        # Apply to desktop, URI and managed launches, not only the VR helper.
        extraArgs = "-pipewire -vrlinkforceenable";
        # SteamVR's legacy Qt cannot parse Niri's "wayland;xcb" fallback list.
        extraEnv.QT_QPA_PLATFORM = "xcb";
      };
      remotePlay.openFirewall = true; # Open ports in the firewall for Steam Remote Play
      dedicatedServer.openFirewall = true; # Open ports in the firewall for Source Dedicated Server
      localNetworkGameTransfers.openFirewall = true;
      gamescopeSession.enable = true;
      extraPackages = [
        pkgs.monado-vulkan-layers
        # SteamVR's bundled xcb plugin needs X11 session management libraries.
        pkgs.libSM
        pkgs.libICE
      ];
    };
    programs.gamescope = {
      enable = true;
      capSysNice = true;
    };
    hardware.steam-hardware.enable = true;

    # Configure monado
    services.monado = {
      enable = true;
      highPriority = true;
      # defaultRuntime = true;
    };
    hardware.graphics.extraPackages = [pkgs.monado-vulkan-layers pkgs.gamemode];

    # Steam updates can replace the launcher and clear its scheduling capability.
    system.activationScripts.steamvrCapabilities = {
      deps = ["users"];
      text = ''
        (
          launcher=${lib.escapeShellArg "${config.users.users.curtbushko.home}/.local/share/Steam/steamapps/common/SteamVR/bin/linux64/vrcompositor-launcher"}
          if [[ -f "$launcher" && ! -L "$launcher" ]]; then
            if ! exec 9< "$launcher"; then
              echo "SteamVR: could not open launcher; skipping capability setup" >&2
              exit 0
            fi
            # Pin the file across checks; never grant capabilities to another owner's file.
            if [[ -f /proc/self/fd/9 && "$(${pkgs.coreutils}/bin/stat -Lc '%U:%h' /proc/self/fd/9)" == curtbushko:1 ]]; then
              if ! ${pkgs.libcap}/bin/setcap cap_sys_nice=eip /proc/self/fd/9; then
                echo "SteamVR: could not apply CAP_SYS_NICE to launcher" >&2
              fi
            else
              echo "SteamVR: skipping launcher with unexpected ownership or hard links" >&2
            fi
          fi
        )
      '';
    };

    # Configure WiVRn
    services.wivrn = {
      enable = true;
      openFirewall = true;
      autoStart = true;
    };

    services.avahi.enable = true;

    programs.alvr = {
      enable = false; # 2025-09-16 - turning off because nix build is failing
      openFirewall = true;
    };

    # create a wireless access point
    services.create_ap = {
      enable = false;
      settings = {
        INTERNET_IFACE = "eno1";
        WIFI_IFACE = "wlp9s0";
        SSID = "hotspotvr";
        PASSPHRASE = "12345678";
      };
    };

    xdg.mime.enable = true;
  };
}
