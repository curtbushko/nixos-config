# Steam Frame dongle workarounds

Enabled on gamingrig through `ns.hardware.steam-frame.enable`.

- NetworkManager disables scan MAC randomization and uses the permanent connection
  MAC for `rtw89_8852cu`, with standard Wi-Fi power saving disabled by default.
  The motherboard's `rtw89_8852be` is unaffected.
- A Valve `28de:2432` USB network-device add event starts a systemd instance. It
  disables standard Wi-Fi power saving with `iw`, then waits up to ten seconds
  for debugfs and sets only bit 5 (`RTW89_DM_INACTIVE_PS`)
  in that PHY's `rtw89/disable_dm`, preserving the other bits.
- `CONFIG_RTW89_DEBUGFS` is enabled through a kernel configuration patch. This
  requires a kernel rebuild and reboot if the running kernel lacks that option.
- A reconciliation timer checks every ten seconds after boot. For Valve
  `28de:2432` adapters using `rtw89_8852cu`, it refreshes NetworkManager registration
  once per attachment or NetworkManager invocation, after a non-world regulatory
  domain is available. This
  clears stale supplicant channel information (`skip - channel disabled`) without
  changing the regulatory domain or touching the motherboard Wi-Fi.
- The timer also applies the power-save workaround if the udev event was missed.
  Its root-only `/run/steam-frame-adapter` state survives individual service runs,
  but not reboot. Markers contain NetworkManager's invocation ID and the interface
  index, so either a daemon restart or replugging triggers initialization.
  Markers are written only after successful initialization and profile operations;
  failed attempts remain retryable. Connection requests are asynchronous: a saved
  marker does not prove that association or VR streaming succeeded.
- Steam can recreate its pairing profile using `wpa-psk`. The timer repairs only
  profiles named `Steam Frame Wireless Adapter` with a `frame_*` SSID, setting
  WPA3 SAE and required protected management frames. It preserves the existing
  pairing password without reading it or putting it into the Nix store.
- An already-connected adapter is never reset or reconnected. Disconnected
  adapters get one asynchronous connection request after initialization or a
  profile correction, not a connection attempt on every timer tick.
- Journal retention and home Wi-Fi credentials are unchanged. Explicitly unmanaged
  adapters are left alone by reconciliation. The module installs `iw` and the
  wireless regulatory database; gamingrig explicitly sets its local `CA` country
  at boot, rather than relying on a runtime regulatory-domain change.

Reference: https://github.com/AnotherMike-exe/SteamFrameDongleFix
Related retry report: https://github.com/ValveSoftware/steam-for-linux/issues/13643
Related connection report: https://github.com/ValveSoftware/steam-for-linux/issues/13868

On gamingrig, refreshing registration and using SAE/required PMF together
established a working 6 GHz connection after repeated association timeouts.
The automated boot/replug path still needs validation after deployment.

Steam's shared Nix wrapper enables `-pipewire -vrlinkforceenable` and forces Qt
XCB. After activation, fully exit Steam before relaunching it; an existing client
will not acquire new startup flags. Select SteamVR's beta branch manually in
Steam Properties > Betas. Pair the dongle on the headset, then select Streaming
Status > host > Advanced > Stream VR Without Game. No Steam branch or pairing
state is rewritten by Nix.

Run from the repository root:

```bash
task agent-verify-steam-frame
```

The shell tests use temporary fake sysfs/debugfs files and mocked NetworkManager,
not deployed hardware. They check standard power-save commands and failures,
bit preservation, malformed data, absent devices,
USB identity filtering, regulatory readiness, one refresh per attachment or
NetworkManager invocation, unavailable invocation IDs, retryable initialization failures,
recreated-profile repair, unrelated-profile exclusion, active-stream preservation,
and failed profile writes. They do not validate kernel-driver behavior.

After applying the configuration and booting the new kernel, replug the dongle
with the headset awake and try Steam pairing. Inspect the corresponding
`steam-frame-disable-ips@<interface>.service` and `steam-frame-reconcile.service`
journals for success or failure. The reconciliation timer repairs Steam profile
overwrites while it is enabled. Disabling the module stops reconciliation but does
not undo the existing profile's WPA3 settings.
No installer, USB reset, or disruptive upstream self-test is run automatically.
