{
  config,
  inputs,
  lib,
  pkgs,
  ...
}: {
  imports = [
    # Include the results of the hardware scan.
    ./hardware-configuration.nix
    ../../../modules/nixos/base
    inputs.sops-nix.nixosModules.sops
  ];

  # StevenBlack/hosts blocklist configuration
  networking.stevenBlackHosts = {
    enable = true;
    blockPorn = true;
    blockGambling = true;
    blockFakenews = true;
    blockSocial = false;
  };

  ns = {
    services.rex = {
      enable = true;
      lanAddress = "192.168.2.172";
    };
    hardware.audio.enable = true;
    hardware.cpu.enable = true;
    hardware.steam-frame.enable = true;
    services.cron.enable = true;
    services.llm.enable = true;
    services.minecraft.dj-server.enable = false;
    services.minecraft.homestead.enable = false;
    services.vr.enable = true;
    services.wm.enable = true; # qt and wayland
  };

  # Keep the kernel and out-of-tree modules on the same independently pinned set.
  boot.kernelPackages = let
    kernelPkgs = import inputs.kernel-nixpkgs {
      system = pkgs.stdenv.hostPlatform.system;
      config.allowUnfree = true; # NVIDIA kernel modules use this package set too.
    };
  in
    kernelPkgs.linuxPackages_7_3;

  # Set the local regulatory domain before the dongle/supplicant initializes.
  boot.kernelParams = ["cfg80211.ieee80211_regdom=CA"];

  # Use the systemd-boot EFI boot loader.
  boot.loader.systemd-boot.enable = true;
  boot.loader.efi.canTouchEfiVariables = true;

  # Enable cross-compilation for other architectures
  # aarch64-linux: used to build VMs for Apple Silicon
  # armv7l-linux: used as remote builder for relay (Raspberry Pi)
  boot.binfmt.emulatedSystems = ["aarch64-linux" "armv7l-linux"];

  networking.hostName = "gamingrig"; # Define your hostname.
  # Decrypt only at activation; credentials never enter the Nix store.
  sops.secrets.wifi-env = {
    sopsFile = ../../../secrets/secrets.env;
    format = "dotenv";
    key = "";
    mode = "0400";
    restartUnits = ["wifi-environment.service" "NetworkManager-ensure-profiles.service"];
  };
  # systemd EnvironmentFile does not accept dotenv's optional export prefix.
  systemd.services.wifi-environment = {
    description = "Prepare Wi-Fi environment assignments for NetworkManager";
    before = ["NetworkManager-ensure-profiles.service"];
    requiredBy = ["NetworkManager-ensure-profiles.service"];
    serviceConfig = {
      Type = "oneshot";
      RemainAfterExit = true;
      RuntimeDirectory = "wifi-environment";
      RuntimeDirectoryMode = "0700";
      UMask = "0077";
    };
    script = ''
      set -euo pipefail
      umask 077
      ${pkgs.gnused}/bin/sed -nE 's/^[[:blank:]]*(export[[:blank:]]+)?(VR_SSID|VR_PASSWORD)=/\2=/p' \
        ${lib.escapeShellArg config.sops.secrets.wifi-env.path} > "$RUNTIME_DIRECTORY/environment"
      for name in VR_SSID VR_PASSWORD; do
        if ! ${pkgs.gnugrep}/bin/grep -q "^$name=." "$RUNTIME_DIRECTORY/environment"; then
          printf 'Missing required Wi-Fi environment assignment: %s\n' "$name" >&2
          exit 1
        fi
      done
    '';
  };
  networking.networkmanager = {
    enable = true;
    ensureProfiles = {
      environmentFiles = ["/run/wifi-environment/environment"];
      profiles.vr-wifi = {
        connection = {
          id = "vr-wifi";
          type = "wifi";
          interface-name = "wlp9s0";
          autoconnect = true;
        };
        wifi = {
          mode = "infrastructure";
          ssid = "$VR_SSID";
        };
        wifi-security = {
          key-mgmt = "wpa-psk";
          psk = "$VR_PASSWORD";
        };
        ipv4.method = "auto";
        ipv6.method = "auto";
      };
    };
  };
  networking.interfaces.eno1.wakeOnLan.enable = true;

  # Ensure WoL is enabled before suspend (NixOS wakeOnLan only sets it at boot)
  powerManagement.powerDownCommands = ''
    ${pkgs.ethtool}/bin/ethtool -s eno1 wol g
  '';

  # Work around NetworkManager getting stuck waiting on tailscale0
  systemd.services.NetworkManager-wait-online = {
    serviceConfig = {
      ExecStart = ["" "${pkgs.networkmanager}/bin/nm-online -q"];
    };
  };

  # turn this on so that tailscale works with local addresses also
  # use avahi for mDNS
  services.resolved = {
    enable = true;
    settings = {
      Resolve = {
        MulticastDNS = "off";
      };
    };
  };
  services.avahi.enable = true;

  # Allow core dumps
  systemd.coredump.enable = true;

  systemd.oomd = {
    enable = true;
    enableUserSlices = true;
    enableSystemSlice = true;
    enableRootSlice = true;
  };

  # Setup settings so that I can access the video card devices to control the monitor
  services.udev.extraRules = ''
    KERNEL=="i2c-[0-9]*", GROUP="i2c", MODE="0660"
  '';

  # clear out journalctl logs
  services.journald.settings.Journal.MaxRetentionSec = "14day";

  # Setup auto suspend of gamingrig
  systemd.sleep.settings = {
    Sleep = {
      AllowSuspend = "yes";
      AllowHibernation = "no";
      AllowHybridSleep = "no";
      AllowSuspendThenHibernate = "yes";
    };
  };

  # Set your time zone.
  time.timeZone = "America/Toronto";

  # Configure network proxy if necessary
  # networking.proxy.default = "http://user:password@proxy:port/";
  # networking.proxy.noProxy = "127.0.0.1,localhost,internal.domain";

  # Select internationalisation properties.
  i18n.defaultLocale = "en_US.UTF-8";
  console = {
    font = "Lat2-Terminus16";
  };

  security.rtkit.enable = true;

  # Allow users in wheel group to suspend/hibernate without authentication
  security.polkit.extraConfig = ''
    polkit.addRule(function(action, subject) {
        if ((action.id == "org.freedesktop.login1.suspend" ||
             action.id == "org.freedesktop.login1.suspend-multiple-sessions" ||
             action.id == "org.freedesktop.login1.hibernate" ||
             action.id == "org.freedesktop.login1.hibernate-multiple-sessions") &&
            subject.isInGroup("wheel")) {
            return polkit.Result.YES;
        }
    });
  '';

  # Enable bluetoolth
  hardware.bluetooth = {
    enable = true;
    powerOnBoot = true;
    settings = {
      General = {
        Experimental = true;
        FastConnectable = true;
        JustWorksRepairing = "always";
        Privacy = "device";
        Enable = "Source,Sink,Media,Socket";
        AutoEnable = true;
        ControllerMode = "dual";
      };
      Policy = {
        AutoEnable = true;
      };
    };
  };
  services.blueman.enable = true;

  # List packages installed in system profile. To search, run:
  # $ nix search wget
  environment.systemPackages = with pkgs; [
    # llama-cpp with CUDA support for GPU acceleration
    (llama-cpp.override {
      cudaSupport = true;
      # Disable cuda_compat to work around nixpkgs bug
      cudaPackages = pkgs.cudaPackages_12_6.overrideScope (final: prev: {
        cuda_compat = null;
      });
    })
    alsa-oss
    cachix
    cmake
    dconf
    git
    gnumake
    gcc
    gdb
    inputs.ghostty.packages.${pkgs.stdenv.hostPlatform.system}.default
    killall
    pciutils
    lm_sensors
    rxvt-unicode-unwrapped
    vim
    nix-index
    wget
    xclip
    (
      waybar.overrideAttrs (oldAttrs: {
        mesonFlags = oldAttrs.mesonFlags ++ ["-Dexperimental=true"];
      })
    )
    wayland
    xwayland
    # (
    #   # 2024.07.06 - Use and older version of xwayland because it is
    #   # having flickering problems when gaming in hyprland.
    #   xwayland.overrideAttrs (oldAttrs: {
    #     version = "23.2.7";
    #   })
    # )
    libnotify # notifications too.
    tailscale
    fastfetch

    hyprland
    niri
    sway
    swaybg
    swayidle

    # Gaming
    pkgs.ns.wfhelper
    steam-run
    vulkan-tools
    # May 17th, 2026 - turning off because it is failing to compile
    #lutris
    protonup-qt
    #sunshine
  ];

  # WFHelper reads Warframe memory; this permits same-user process inspection.
  boot.kernel.sysctl."kernel.yama.ptrace_scope" = 0;

  # Needed to run things like stylua in neovim on nixos
  programs.nix-ld.enable = true;
  programs.nix-ld.libraries = with pkgs; [
    stylua
    stdenv.cc.cc.lib

    # from https://github.com/NixOS/nixpkgs/blob/nixos-23.05/pkgs/games/steam/fhsenv.nix#L72-L79
    libxcomposite
    libxtst
    libxrandr
    libxext
    libx11
    libxfixes
    libGL
    libva

    # from https://github.com/NixOS/nixpkgs/blob/nixos-23.05/pkgs/games/steam/fhsenv.nix#L124-L136
    fontconfig
    freetype
    libxt
    libxmu
    libogg
    libvorbis
    SDL
    SDL2_image
    glew_1_10
    libdrm
    libidn
    tbb
    zlib
  ];

  # Some programs need SUID wrappers, can be configured further or are
  # started in user sessions.
  programs.mtr.enable = true;

  programs.ssh.startAgent = true;

  # List services that you want to enable:

  # Enable the OpenSSH daemon.
  services.openssh.enable = true;
  services.openssh.settings.PasswordAuthentication = true;
  services.openssh.settings.PermitRootLogin = "no";

  # Configure Nix settings
  nix = {
    settings = {
      substituters = [
        "https://cache.nixos.org/"
        "https://nix-community.cachix.org"
      ];
      trusted-public-keys = [
        "cache.nixos.org-1:6NCHdD59X431o0gWypbMrAURkbJ16ZPMQFGspcDShjY="
        "nix-community.cachix.org-1:mB9FSh9qf2dCimDSUo8Zy7bkq5CX+/rkCWyvRCYg3Fs="
      ];
    };

    # Automatic garbage collection
    gc = {
      automatic = true;
      dates = "weekly";
      options = lib.mkForce "--delete-older-than 30d";
    };
  };

  # Enable tailscale
  services.tailscale.enable = true;
  # Try and slow down startup of tailscaled after waking up
  systemd.services.tailscaled.after = ["network-online.target" "systemd-resolved.service" "systemd-avahi.service"];
  systemd.services.tailscaled.wants = ["network-online.target" "systemd-resolved.service" "systemd-avahi.service"];

  # If I decide to turn on the firewall
  #networking.firewall.allowedUDPPorts = [ ${services.tailscale.port} ];

  # Open ports in the firewall.
  # networking.firewall.allowedTCPPorts = [ ... ];
  # networking.firewall.allowedUDPPorts = [ ... ];
  # Or disable the firewall altogether.
  networking.firewall.enable = false;

  # If your cursor becomes invisible
  environment.variables.WLR_NO_HARDWARE_CURSORS = "1";
  # Hint electron apps to use wayland
  environment.variables.NIXOS_OZONE_WL = "1";

  # Might help with making fonts clearer
  environment.variables.FREETYPE_PROPERTIES = "truetype:interpreter-version=35";

  # Enable OpenGL
  services.xserver.videoDrivers = ["nvidia"];
  services.lact.enable = true;
  hardware.graphics = {
    enable = true;
    enable32Bit = true;
    extraPackages = with pkgs; [nvidia-vaapi-driver mesa];
  };

  # youtube videos were hanging and this might fix it
  environment.variables.WEBKIT_DISABLE_COMPOSITING_MODE = "1";
  environment.variables.MOZ_DISABLE_RDD_SANDBOX = "1";
  environment.variables.LIBVA_DRIVER_NAME = "nvidia";
  hardware.nvidia = {
    # Modesetting is required.
    modesetting.enable = true;

    # Keep NVIDIA driver state alive to help with monitor hotplug/wake
    nvidiaPersistenced = true;

    # Nvidia power management. Experimental, and can cause sleep/suspend to fail.
    powerManagement.enable = true;
    # Fine-grained power management. Turns off GPU when not in use.
    # Experimental and only works on modern Nvidia GPUs (Turing or newer).
    powerManagement.finegrained = false;

    # Use the NVidia open source kernel module (not to be confused with the
    # independent third-party "nouveau" open source driver).
    # Support is limited to the Turing and later architectures. Full list of
    # supported GPUs is at:
    # https://github.com/NVIDIA/open-gpu-kernel-modules#compatible-gpus
    # Only available from driver 515.43.04+
    # Currently alpha-quality/buggy, so false is currently the recommended setting.
    open = false;

    # Enable the Nvidia settings menu,
    # accessible via `nvidia-settings`.
    nvidiaSettings = true;

    # The pinned kernel package set provides NVIDIA 620.85.02.
    package = config.boot.kernelPackages.nvidiaPackages.stable;
  };

  # Docker
  virtualisation = {
    libvirtd = {
      enable = true;
      qemu = {
        package = pkgs.qemu_kvm;
      };
    };
    docker.enable = true;
  };

  security.pam.services.swaylock = {
    text = ''      ;
      auth include login
    '';
  };

  # Enable PAM for Tailscale SSH remote logins
  security.pam.services.remote = {};

  users = {
    groups = {
      nm-openconnect = {};
      #netdev = {};
    };
    extraGroups = {
      # Fix for D-Bus error on missing group: netdev
      netdev = {name = "netdev";};
    };
    extraUsers = {
      # Fix for D-Bus error on missing user: nm-openconnect
      nm-openconnect = {
        name = "nm-openconnect";
        description = "System user to control OpenConnect in NetworkManager";
        isSystemUser = true;
        group = "nm-openconnect";
        extraGroups = [
          "netdev"
          "networkmanager"
        ];
      };
    };
  };

  # Do not change - ever
  system.stateVersion = "23.11";
}
