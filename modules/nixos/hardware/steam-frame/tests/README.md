# Steam Frame dongle workarounds

Enabled on gamingrig through `ns.hardware.steam-frame.enable`.

- NetworkManager disables scan MAC randomization and uses the permanent connection
  MAC for `rtw89_8852cu`. The motherboard's `rtw89_8852be` is unaffected.
- A Valve `28de:2432` USB network-device add event starts a systemd instance. It
  waits up to ten seconds for debugfs and sets only bit 5 (`RTW89_DM_INACTIVE_PS`)
  in that PHY's `rtw89/disable_dm`, preserving the other bits.
- `CONFIG_RTW89_DEBUGFS` is enabled through a kernel configuration patch. This
  requires a kernel rebuild and reboot if the running kernel lacks that option.
- Journal retention, home Wi-Fi credentials, and Steam's pairing profile are not
  changed. These are stall mitigations, not a guaranteed pairing fix.

Reference: https://github.com/AnotherMike-exe/SteamFrameDongleFix
Related retry report: https://github.com/ValveSoftware/steam-for-linux/issues/13643

Run from the repository root:

```bash
nix-instantiate --eval --strict modules/nixos/hardware/steam-frame/tests/config.nix
bash modules/nixos/hardware/steam-frame/tests/power-save_test.sh
shellcheck modules/nixos/hardware/steam-frame/tests/power-save_test.sh
shfmt -d modules/nixos/hardware/steam-frame/tests/power-save_test.sh
```

The shell test uses temporary fake sysfs/debugfs files, not deployed hardware.
It checks bit preservation, idempotence, malformed data, invalid interface names,
and absent devices. It does not validate kernel-driver behavior.

After applying the configuration and booting the new kernel, replug the dongle
with the headset awake and try Steam pairing. Inspect the corresponding
`steam-frame-disable-ips@<interface>.service` journal for success or failure.
No installer, USB reset, or disruptive upstream self-test is run automatically.
