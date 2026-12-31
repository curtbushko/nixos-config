# Gamingrig kernel validation

## NVIDIA update — 2026-12-30

Gamingrig now selects **620.85.02** via `nvidiaPackages.stable` from the existing
pinned kernel package set. Its source hashes are supplied by that pin; no input
or lock-file update was needed. Proprietary modules and existing NVIDIA settings
are unchanged.

The updated version/selection regression test, Nix formatting, and full-system
derivation evaluation pass. The NVIDIA kernel-module build passes, with
`nvidia.ko.xz` reporting version **620.85.02** and kernel ABI **7.3.9**. A full-system
build and runtime graphics validation have not been performed for this update.
No activation or reboot was performed.

## Original kernel-pin scope

Approved proposal `NIXOS-20261221-115418`: independently pin gamingrig's
kernel without updating the main system package set. No activation or reboot.

The kernel pin selects Linux **7.3.9**. NVIDIA **580.95.05** failed to compile
against it (removed kernel interfaces, including `linux/of_gpio.h`). Use the
same-branch maintenance release **580.196.07** from that pin instead. Proprietary
kernel modules, modesetting, persistence, and power-management settings remain
unchanged.

## Reproduce

Run from the repository root:

```console
nix eval --impure --json --file systems/x86_64-linux/gamingrig/tests/kernel.nix
alejandra --check flake.nix systems/x86_64-linux/gamingrig/default.nix systems/x86_64-linux/gamingrig/tests/kernel.nix
nix flake check --impure --no-build
nix build --impure --no-link .#nixosConfigurations.gamingrig.config.hardware.nvidia.package.mod
nix build --impure --no-link .#nixosConfigurations.gamingrig.config.system.modulesTree
nix build --impure --no-link .#nixosConfigurations.gamingrig.config.system.build.initialRamdisk
nix build --impure --no-link .#nixosConfigurations.gamingrig.config.system.build.toplevel
```

The evaluation test uses a Git flake URL to exclude ignored runtime files such
as sockets in `.trash/`. It covers NixOS assertions, the minimum kernel version,
NVIDIA selection and service settings, boot modules/parameters, ptrace, WoL,
networking, Bluetooth, I2C, Docker, libvirt, emulation, and `stateVersion`.

Do not use `task test` for non-activating validation: it runs `nixos-rebuild test`
on this host and changes the running configuration.

## Verified on 2026-12-21

- The kernel-version test failed on 6.18.60 before the change; the NVIDIA-version
  test failed before replacing the incompatible driver. Both now pass.
- Formatting and host-platform flake evaluation pass, including all four NixOS
  host configurations. Other-platform flake checks were not run.
- Kernel, NVIDIA module, combined module tree, and initrd builds pass.
- All four NVIDIA modules, AMD KVM, I2C, NCT6775 sensors, Realtek r8169 Ethernet,
  rtw89_8852be Wi-Fi, Bluetooth USB, and HDA audio report kernel ABI 7.3.9.
- The compressed initrd contains NVMe, AHCI, SCSI disk, USB host/storage/HID,
  and ext4 modules, plus the init/systemd entry points. The early archive
  contains AMD microcode.
- Kernel configuration enables suspend, AMD P-state, Yama, namespaces, cgroups,
  overlayfs, bridge/veth, TUN, WireGuard, FUSE, and binary-format emulation.
- Existing lock entries are unchanged; only the new kernel input was added.
  node00, node01, and node02 still evaluate to kernel 6.18.60.
- The full-system dry build passes. Two full-system build attempts exceeded
  five minutes each in the unrelated `workflow` package's Go test phase;
  **a complete system build has not been verified**.
- The initrd build emits unresolved-library warnings for ancillary systemd
  tools. Its main systemd binary is identical to the running system's initrd;
  this does not prove every optional tool is functional. Package-collision
  warnings also appear in the system package environment.

## Runtime follow-up recorded on 2026-12-21

The machine still runs **6.18.60**. Before activation, complete the full-system
build and assess any remaining warnings. After an explicitly authorized boot,
verify the kernel and NVIDIA versions, Wayland/gaming and 32-bit graphics,
video decoding/CUDA, monitor hotplug, audio/Bluetooth, Ethernet/Wi-Fi, suspend
and resume, Wake-on-LAN, Docker/libvirt, and emulated binaries. Build-time
checks cannot establish that these hardware-dependent behaviors work.
