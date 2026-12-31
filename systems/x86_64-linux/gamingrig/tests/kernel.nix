# Run with: nix eval --impure --file systems/x86_64-linux/gamingrig/tests/kernel.nix
let
  flake = builtins.getFlake ("git+file://" + toString ../../../..);
  system = flake.nixosConfigurations.gamingrig;
  inherit (system) config;
  inherit (system.pkgs) lib;
  kernel = config.boot.kernelPackages.kernel;
in
  assert lib.versionAtLeast kernel.version "7.2";
  assert !kernel.meta.broken;
  assert builtins.all (assertion: assertion.assertion) config.assertions;
  assert config.boot.loader.systemd-boot.enable;
  assert builtins.all (name: builtins.elem name config.boot.initrd.availableKernelModules) ["nvme" "xhci_pci" "ahci" "usbhid" "usb_storage" "sd_mod"];
  assert builtins.all (name: builtins.elem name config.boot.kernelModules) ["kvm-amd" "i2c-dev" "nct6775"];
  assert builtins.all (name: builtins.elem name config.boot.blacklistedKernelModules) ["amdgpu" "nouveau"];
  assert builtins.elem "cfg80211.ieee80211_regdom=CA" config.boot.kernelParams;
  assert config.hardware.wirelessRegulatoryDatabase;
  assert builtins.elem "nvidia-drm.fbdev=1" config.boot.kernelParams;
  assert builtins.elem "nvidia.NVreg_PreserveVideoMemoryAllocations=1" config.boot.kernelParams;
  assert config.hardware.nvidia.package.version == "620.85.02";
  assert config.hardware.nvidia.package.mod.drvPath == config.boot.kernelPackages.nvidiaPackages.stable.mod.drvPath;
  assert !config.hardware.nvidia.open;
  assert config.hardware.nvidia.modesetting.enable;
  assert config.hardware.nvidia.powerManagement.enable;
  assert !config.hardware.nvidia.powerManagement.finegrained;
  assert config.hardware.nvidia.nvidiaPersistenced;
  assert config.hardware.nvidia.nvidiaSettings;
  assert builtins.all (name: builtins.hasAttr name config.systemd.services) ["nvidia-suspend" "nvidia-resume" "nvidia-hibernate" "nvidia-persistenced"];
  assert builtins.elem config.hardware.nvidia.package.mod.drvPath (map (package: package.drvPath) config.boot.extraModulePackages);
  assert config.hardware.graphics.enable32Bit;
  assert config.boot.kernel.sysctl."kernel.yama.ptrace_scope" == 0;
  assert config.networking.networkmanager.enable;
  assert config.networking.interfaces.eno1.wakeOnLan.enable;
  assert config.services.tailscale.enable;
  assert config.hardware.bluetooth.enable;
  assert config.hardware.i2c.enable;
  assert config.virtualisation.docker.enable;
  assert config.virtualisation.libvirtd.enable;
  assert builtins.all (name: builtins.elem name config.boot.binfmt.emulatedSystems) ["aarch64-linux" "armv7l-linux"];
  assert config.system.stateVersion == "23.11"; {
    version = kernel.version;
    kernel = kernel.drvPath;
    nvidiaModule = config.hardware.nvidia.package.mod.drvPath;
    initrd = config.system.build.initialRamdisk.drvPath;
  }
