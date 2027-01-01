{
  config,
  inputs,
  lib,
  pkgs,
  ...
}: let
  inherit (lib) types mkOption mkIf;
  cfg = config.ns.tools;
  isDarwin = pkgs.stdenv.hostPlatform.isDarwin;
  isLinux = pkgs.stdenv.hostPlatform.isLinux;
  ytDlpPkgs = inputs.yt-dlp-nixpkgs.legacyPackages.${pkgs.stdenv.hostPlatform.system};
in {
  imports = [
    ./bat.nix
    ./direnv.nix
    ./diffbandit.nix
    ./exercism.nix
    ./mpv.nix
    ./notesmd-cli.nix
    ./television
    ./worktrunk
    ./yazi.nix
  ];
  options.ns.tools = {
    terminal-browser.enable = mkOption {
      type = types.bool;
      default = false;
      description = "Whether to install terminal-browser when tools are enabled";
    };
    nil.enable = mkOption {
      type = types.bool;
      default = true;
      description = "Whether to install nil when tools are enabled";
    };
    lima.enable = mkOption {
      type = types.bool;
      default = true;
      description = "Whether to install Lima when tools are enabled";
    };
    remmina.enable = mkOption {
      type = types.bool;
      default = true;
      description = "Whether to install Remmina when tools are enabled on Linux";
    };
    zathura.enable = mkOption {
      type = types.bool;
      default = true;
      description = "Whether to install Zathura when tools are enabled on Linux";
    };
    yt-dlp.enable = mkOption {
      type = types.bool;
      default = true;
      description = "Whether to install yt-dlp when tools are enabled";
    };
    sshuttle.enable = mkOption {
      type = types.bool;
      default = true;
      description = "Whether to install sshuttle when tools are enabled";
    };
    enable = mkOption {
      type = types.bool;
      default = false;
      description = ''
        Whether to enable tools
      '';
    };
  };

  config = mkIf cfg.enable {
    programs.worktrunk.package = inputs.worktrunk.packages.${pkgs.stdenv.hostPlatform.system}.default;

    home.shellAliases = mkIf cfg.terminal-browser.enable {
      tb = "terminal-browser";
    };

    # Home Manager emits these headings outside the hooks themselves.
    home.extraBuilderCommands = mkIf cfg.terminal-browser.enable ''
      substituteInPlace "$out/activate" \
        --replace-fail '_iNote "Activating %s" "terminalBrowserDarkReader"' ':' \
        --replace-fail '_iNote "Activating %s" "terminalBrowserExtensions"' ':'
    '';

    home.activation.terminalBrowserDarkReader = mkIf cfg.terminal-browser.enable (
      inputs.home-manager.lib.hm.dag.entryAfter ["linkGeneration"] ''
        run ${lib.getExe pkgs.ns.terminal-browser} extensions load ${pkgs.ns.terminal-browser.darkreader} >/dev/null 2>&1
      ''
    );

    home.activation.terminalBrowserExtensions = mkIf cfg.terminal-browser.enable (
      inputs.home-manager.lib.hm.dag.entryAfter ["linkGeneration"] ''
        run ${lib.getExe pkgs.ns.terminal-browser} extensions install ${pkgs.ns.terminal-browser.extensions.onepassword} --yes >/dev/null 2>&1
        run ${lib.getExe pkgs.ns.terminal-browser} extensions install ${pkgs.ns.terminal-browser.extensions.raindrop} --yes >/dev/null 2>&1
        run ${lib.getExe pkgs.ns.terminal-browser} extensions install ${pkgs.ns.terminal-browser.extensions.bitwarden} --yes >/dev/null 2>&1
        run ${lib.getExe pkgs.ns.terminal-browser} extensions load ${pkgs.ns.terminal-browser.extensions.ublock-origin} >/dev/null 2>&1
      ''
    );

    home.packages =
      [
        pkgs.age
        pkgs.alejandra
        pkgs.asciinema
        pkgs.bats
        pkgs.bottom
        pkgs.btop
        pkgs.difftastic
        pkgs.ns.diffbandit
        pkgs.curl
        pkgs.eza
        pkgs.fd
        pkgs.fzf
        pkgs.gnused
        pkgs.gum
        pkgs.htop
        pkgs.jq
        pkgs.ns.leaf
        pkgs.lsd
        pkgs.miller
        pkgs.mutagen
        pkgs.nixd #language server for nix
        pkgs.nodejs
        pkgs.presenterm
        pkgs.ripgrep
        pkgs.shellcheck
        pkgs.shfmt
        pkgs.stylua
        pkgs.go-task
        pkgs.tree
        pkgs.watch
        pkgs.watchexec
        pkgs.wakeonlan
        pkgs.wget
        pkgs.yq-go
        pkgs.unison
        pkgs.unzip
        pkgs.zoxide
        pkgs.zstd
      ]
      ++ (lib.optionals cfg.terminal-browser.enable [pkgs.ns.terminal-browser])
      ++ (lib.optionals cfg.nil.enable [pkgs.nil])
      ++ (lib.optionals cfg.lima.enable [pkgs.lima])
      ++ (lib.optionals (isLinux && cfg.remmina.enable) [pkgs.remmina])
      ++ (lib.optionals (isLinux && cfg.zathura.enable) [pkgs.zathura])
      ++ (lib.optionals cfg.yt-dlp.enable [ytDlpPkgs.yt-dlp])
      ++ (lib.optionals cfg.sshuttle.enable [pkgs.sshuttle])
      ++ (lib.optionals isDarwin [
        pkgs.cachix
      ])
      ++ (lib.optionals isLinux [
        #pkgs.rofi-firefox-wrapper
        pkgs.d2
        pkgs.ddcutil
        pkgs.lsof
      ]);
  };
}
