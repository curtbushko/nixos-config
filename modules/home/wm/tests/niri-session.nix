let
  module = import ../niri.nix {
    config.ns.wm.niri.enable = true;
    inputs = {};
    pkgs = {
      niri = "/nix/store/test-niri";
      systemd = "/nix/store/test-systemd";
    };
    lib.mkIf = _: value: value;
  };
  service = module.config.systemd.user.services.niri;
in
  # Rebuilds must not stop the compositor and its graphical-session dependents.
  assert (service.Unit.X-SwitchMethod or null) == "keep-old";
  assert service.Unit.BindsTo == "graphical-session.target";
  assert service.Unit.Wants == "graphical-session-pre.target";
  assert service.Service.ExecStart == "/nix/store/test-niri/bin/niri --session";
  assert module.config.programs.niri.package == "/nix/store/test-niri"; true
