{
  inputs = {
    nixpkgs.url = "github:nixos/nixpkgs/nixpkgs-unstable";

    # Independent pin: update gamingrig's kernel without updating system packages.
    kernel-nixpkgs.url = "github:NixOS/nixpkgs/1e69be93f90631933f1b6cb823bc985c152d2575";

    home-manager = {
      url = "github:nix-community/home-manager";
      inputs.nixpkgs.follows = "nixpkgs";
    };

    leaf = {
      url = "github:DeepanshuMishraa/leaf/v0.18.2";
      inputs.nixpkgs.follows = "nixpkgs";
    };

    hunk = {
      url = "github:modem-dev/hunk";
      inputs.nixpkgs.follows = "nixpkgs";
    };

    claude-code = {
      url = "github:sadjow/claude-code-nix";
      inputs.nixpkgs.follows = "nixpkgs";
    };

    codex-nixpkgs.url = "github:nixos/nixpkgs/6510408d147d8c5e6d76043e899e9251756f6a75";

    yt-dlp-nixpkgs.url = "github:nixos/nixpkgs/5545adfad2e98de106a5544ca7067e03010410bd";

    darwin = {
      url = "github:LnL7/nix-darwin";
      inputs.nixpkgs.follows = "nixpkgs";
    };

    firefox-addons = {
      url = "gitlab:rycee/nur-expressions?dir=pkgs/firefox-addons";
      inputs.nixpkgs.follows = "nixpkgs";
    };

    flair = {
      url = "github:curtbushko/flair";
      inputs.nixpkgs.follows = "nixpkgs";
    };

    ghostty = {
      url = "github:ghostty-org/ghostty";
    };

    minecraft-servers = {
      url = "github:curtbushko/minecraft-servers";
      inputs.nixpkgs.follows = "nixpkgs";
    };

    neovim = {
      url = "github:curtbushko/neovim-flake";
      # Don't override nixpkgs - neovim-flake needs its own nixpkgs for nixvim compatibility
    };

    # Independent package set: update niri without upgrading system packages.
    niri-nixpkgs.url = "github:NixOS/nixpkgs/2996381a2e5e795cb45c4fa0d24255d4684a71f1";

    niri = {
      url = "github:sodiboo/niri-flake";
      inputs.nixpkgs.follows = "nixpkgs";
    };

    rex = {
      url = "https://pkgs.superlogical.com/rex/nix/snapshot.tar.gz";
      inputs.nixpkgs.follows = "nixpkgs";
    };

    rex-whichkey = {
      url = "github:curtbushko/rex-whichkey";
      inputs.nixpkgs.follows = "nixpkgs";
    };

    pi = {
      url = "github:lukasl-dev/pi.nix/a8ce1745fcfae2cbb86b37f9e89f76941893d00e";
      inputs.nixpkgs.follows = "nixpkgs";
    };

    snowfall-lib = {
      url = "github:snowfallorg/lib";
      inputs.nixpkgs.follows = "nixpkgs";
    };

    sops-nix.url = "github:Mic92/sops-nix";

    stevenblack-hosts = {
      url = "github:StevenBlack/hosts";
      inputs.nixpkgs.follows = "nixpkgs";
    };

    stylix = {
      url = "github:danth/stylix";
      #  02/17/25 - home manager broke something with qt6 and theming. It interacted poorly with stylix
      # pin to this version of stylix
      #https://github.com/danth/stylix/issues/835
      #url = "github:danth/stylix?ref=b00c9f46ae6c27074d24d2db390f0ac5ebcc329f";
    };

    vicinae = {
      # Pin 0.21.6 while newer releases have a numen C++ runtime mismatch.
      url = "github:vicinaehq/vicinae/0337cb670dcd113b35151f8f0fcfc22900937284";
      inputs.nixpkgs.follows = "nixpkgs";
    };

    worktrunk = {
      url = "github:max-sixty/worktrunk";
      inputs.nixpkgs.follows = "nixpkgs";
    };

    tuicr = {
      url = "github:agavra/tuicr";
      inputs.nixpkgs.follows = "nixpkgs";
    };

    zig.url = "github:mitchellh/zig-overlay";
  };

  outputs = inputs: let
    lib = inputs.snowfall-lib.mkLib {
      # Snowfall inspects every input's lib. Keep the private Linux-only flake lazy.
      inputs =
        inputs
        // {
          rex = {inherit (inputs.rex) nixosModules packages;};
        };
      src = ./.;

      snowfall = {
        namespace = "ns";
        meta = {
          name = "curtbushko";
          title = "Custom Flake";
        };
      };
    };

    # Generate devShells for all supported systems
    devShells =
      inputs.nixpkgs.lib.genAttrs
      ["x86_64-linux" "aarch64-linux" "x86_64-darwin" "aarch64-darwin"]
      (system: let
        pkgs = import inputs.nixpkgs {
          inherit system;
          config.allowUnfree = true;
        };
        make-wrapper = pkgs.writeShellScriptBin "make" ''
          exec ${pkgs.go-task}/bin/task "$@"
        '';
      in {
        default = pkgs.mkShell {
          packages = with pkgs;
            [
              # Version control
              git

              # Agent workflow validation
              pkgs.go
              pkgs.stdenv.cc
              pkgs.jq
              pkgs.yq-go
              pkgs.nodejs
              pkgs.shellcheck
              pkgs.shfmt

              # Nix formatting and linting
              alejandra
              nixpkgs-fmt
              nixd

              # YAML linting
              yamllint

              # Secrets management (sops-nix)
              sops
              age

              # Task runner
              go-task
              make-wrapper
            ]
            ++ pkgs.lib.optionals pkgs.stdenv.hostPlatform.isLinux [
              # Linux specific
              nixos-rebuild
            ];
        };
      });

    flakeOutputs = lib.mkFlake {
      # Add armv7l-linux to the default supported systems
      supportedSystems = ["x86_64-linux" "aarch64-linux" "x86_64-darwin" "aarch64-darwin" "armv7l-linux"];

      channels-config = {
        allowUnfree = true;
        allowUnsupportedSystem = true;
        allowBroken = true;
        permittedInsecurePackages = [
          # "python-2.7.18.6"
          "electron-25.9.0"
          "qtwebengine-5.15.19"
        ];
      };

      overlays = with inputs; [
        zig.overlays.default
        (_final: prev:
          lib.optionalAttrs prev.stdenv.hostPlatform.isLinux {
            niri = niri-nixpkgs.legacyPackages.${prev.stdenv.hostPlatform.system}.niri;
          })
      ];

      systems.modules.darwin = with inputs; [
        home-manager.darwinModules.home-manager
        stylix.darwinModules.stylix
      ];

      systems.modules.nixos = with inputs; [
        home-manager.nixosModules.home-manager
        stylix.nixosModules.stylix
        stevenblack-hosts.nixosModule
      ];
    };
  in
    flakeOutputs // {inherit devShells;};
}
