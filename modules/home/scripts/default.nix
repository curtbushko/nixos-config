{
  config,
  lib,
  pkgs,
  ...
}: let
  inherit (lib) types mkOption mkIf;
  cfg = config.ns.scripts;
  isLinux = pkgs.stdenv.hostPlatform.isLinux;

  aocgen = pkgs.writeScriptBin "aocgen" (builtins.readFile ./aocgen);
  auto-sleep = pkgs.writeScriptBin "auto-sleep" (builtins.readFile ./auto-sleep);
  build-ghostty = pkgs.writeScriptBin "build-ghostty" (builtins.readFile ./build-ghostty);
  clean-filename = pkgs.writeScriptBin "clean-filename" (builtins.readFile ./clean-filename);
  containerwatcher = pkgs.writeScriptBin "containerwatcher" (builtins.readFile ./containerwatcher);
  context = pkgs.writeScriptBin "context" (builtins.readFile ./context);
  custom-niri-session = pkgs.writeScriptBin "custom-niri-session" (builtins.readFile ./custom-niri-session);
  docker-clean = pkgs.writeScriptBin "docker-clean" (builtins.readFile ./docker-clean);
  docker-image-dates = pkgs.writeScriptBin "docker-image-dates" (builtins.readFile ./docker-image-dates);
  epub-to-mobi = pkgs.writeScriptBin "epub-to-mobi" (builtins.readFile ./epub-to-mobi);
  file-preview = pkgs.writeScriptBin "file-preview" (builtins.readFile ./file-preview);
  ghostty-update = pkgs.writeScriptBin "ghostty-update" (builtins.readFile ./ghostty-update);
  git-checkout = pkgs.writeScriptBin "git-checkout" (builtins.readFile ./git-checkout);
  git-diff = pkgs.writeScriptBin "git-diff" (builtins.readFile ./git-diff);
  git-log = pkgs.writeScriptBin "git-log" (builtins.readFile ./git-log);
  git-migrate-to-new-branch = pkgs.writeScriptBin "git-migrate-to-new-branch" (builtins.readFile ./git-migrate-to-new-branch);
  git-open = pkgs.writeScriptBin "git-open" (builtins.readFile ./git-open);
  git-recent = pkgs.writeScriptBin "git-recent" (builtins.readFile ./git-recent);
  git-stats = pkgs.writeScriptBin "git-stats" (builtins.readFile ./git-stats);
  git-switch = pkgs.writeScriptBin "git-switch" (builtins.readFile ./git-switch);
  git-worktree-add = pkgs.writeScriptBin "git-worktree-add" (builtins.readFile ./git-worktree-add);
  git-worktree-bare-clone = pkgs.writeScriptBin "git-worktree-bare-clone" (builtins.readFile ./git-worktree-bare-clone);
  git-worktree-checkout-remote = pkgs.writeScriptBin "git-worktree-checkout-remote" (builtins.readFile ./git-worktree-checkout-remote);
  git-worktree-switch = pkgs.writeScriptBin "git-worktree-switch" (builtins.readFile ./git-worktree-switch);
  gke-delete-node = pkgs.writeScriptBin "gke-delete-node" (builtins.readFile ./gke-delete-node);
  gobuildwatcher = pkgs.writeScriptBin "gobuildwatcher" (builtins.readFile ./gobuildwatcher);
  gotestwatcher = pkgs.writeScriptBin "gotestwatcher" (builtins.readFile ./gotestwatcher);
  helm-nuke = pkgs.writeScriptBin "helm-nuke" (builtins.readFile ./helm-nuke);
  hyprstart = pkgs.writeScriptBin "hyprstart" (builtins.readFile ./hyprstart);
  jira-ls = pkgs.writeScriptBin "jira-ls" (builtins.readFile ./jira-ls);
  kb-daily = pkgs.writeScriptBin "kb-daily" (builtins.readFile ./kb-daily);
  kb-note = pkgs.writeScriptBin "kb-note" (builtins.readFile ./kb-note);
  kb-session = pkgs.writeScriptBin "kb-session" (builtins.readFile ./kb-session);
  kubewatcher = pkgs.writeScriptBin "kubewatcher" (builtins.readFile ./kubewatcher);
  leetgen = pkgs.writeScriptBin "leetgen" (builtins.readFile ./leetgen);
  levity = pkgs.writeScriptBin "levity" (builtins.readFile ./levity);
  makelintwatcher = pkgs.writeScriptBin "makelintwatcher" (builtins.readFile ./makelintwatcher);
  makeunitwatcher = pkgs.writeScriptBin "makeunitwatcher" (builtins.readFile ./makeunitwatcher);
  workflow = pkgs.callPackage ../../../packages/workflow/default.nix {};
  agentResources = import ../llm/agent-contracts/resources.nix {inherit pkgs;};
  agentLib = "${agentResources}/agent-contracts";
  agentSkills = "${agentResources}/skills";
  mkAgentCommand = name: extraInputs:
    pkgs.writeShellApplication {
      inherit name;
      extraShellCheckFlags = ["-x"];
      runtimeInputs =
        [pkgs.bash pkgs.git pkgs.jq pkgs.yq-go pkgs.coreutils pkgs.go-task]
        ++ lib.optionals isLinux [pkgs.procps pkgs.util-linux]
        ++ extraInputs;
      text =
        ''
          export AGENT_PACKAGED=1
          export AGENT_CONTRACT_ROOT=${agentLib}
          export AGENT_SKILL_ROOT=${agentSkills}
        ''
        + lib.replaceStrings
        ["# shellcheck source=../llm/agent-contracts/"]
        ["# shellcheck source=${agentLib}/"]
        (builtins.readFile (./. + "/${name}"));
    };
  agent-work = mkAgentCommand "agent-work" [];
  agent-coordinate = mkAgentCommand "agent-coordinate" [agent-work];
  agent-dispatch = mkAgentCommand "agent-dispatch" [agent-coordinate];
  new-review = pkgs.writeScriptBin "new-review" (builtins.readFile ./new-review);
  nodewatcher = pkgs.writeScriptBin "nodewatcher" (builtins.readFile ./nodewatcher);
  omniwm-permissions = pkgs.writeScriptBin "omniwm-permissions" (builtins.readFile ./omniwm-permissions);
  open-file = pkgs.writeScriptBin "open-file" (builtins.readFile ./open-file);
  pdf-clean = pkgs.writeScriptBin "pdf-clean" (builtins.readFile ./pdf-clean);
  pod-failed-cleanup = pkgs.writeScriptBin "pod-failed-cleanup" (builtins.readFile ./pod-failed-cleanup);
  pod-security-context = pkgs.writeScriptBin "pod-security-context" (builtins.readFile ./pod-security-context);
  podwatcher = pkgs.writeScriptBin "podwatcher" (builtins.readFile ./podwatcher);
  podwatcherwide = pkgs.writeScriptBin "podwatcherwide" (builtins.readFile ./podwatcherwide);
  postscript-man = pkgs.writeScriptBin "postscript-man" (builtins.readFile ./postscript-man);
  pr-create = pkgs.writeScriptBin "pr-create" (builtins.readFile ./pr-create);
  pr-review = pkgs.writeScriptBin "pr-review" (builtins.readFile ./pr-review);
  pr-view = pkgs.writeScriptBin "pr-view" (builtins.readFile ./pr-view);
  rex-env-render = pkgs.writeShellApplication {
    name = "rex-env-render";
    runtimeInputs = [pkgs.jq pkgs.coreutils];
    text = builtins.readFile ./rex-env-render;
  };
  nix-cache-include = pkgs.writeScriptBin "nix-cache-include" (builtins.readFile ./nix-cache-include);
  rex-theme-install = pkgs.writeScriptBin "rex-theme-install" (builtins.readFile ./rex-theme-install);
  snippet = pkgs.writeScriptBin "snippet" (builtins.readFile ./snippet);
  tailssh = pkgs.writeScriptBin "tailssh" (builtins.readFile ./tailssh);
  wake-gamingrig = pkgs.writeScriptBin "wake-gamingrig" (builtins.readFile ./wake-gamingrig);
  workspace-to-worktrees = pkgs.writeScriptBin "workspace-to-worktrees" (builtins.readFile ./workspace-to-worktrees);
  workspace-sync-main = pkgs.writeScriptBin "workspace-sync-main" (builtins.readFile ./workspace-sync-main);
  zigbuildwatcher = pkgs.writeScriptBin "zigbuildwatcher" (builtins.readFile ./zigbuildwatcher);
in {
  options.ns.scripts = {
    enable = mkOption {
      type = types.bool;
      default = false;
      description = ''
        Whether to enable custom scripts
      '';
    };
  };

  config = mkIf cfg.enable {
    home.packages =
      [
        aocgen
        build-ghostty
        clean-filename
        containerwatcher
        context
        custom-niri-session
        docker-clean
        docker-image-dates
        epub-to-mobi
        file-preview
        ghostty-update
        git-checkout
        git-diff
        git-log
        git-migrate-to-new-branch
        git-open
        git-recent
        git-stats
        git-switch
        git-worktree-add
        git-worktree-bare-clone
        git-worktree-checkout-remote
        git-worktree-switch
        gke-delete-node
        gobuildwatcher
        gotestwatcher
        helm-nuke
        jira-ls
        kb-daily
        kb-note
        kb-session
        kubewatcher
        leetgen
        levity
        makelintwatcher
        makeunitwatcher
        agent-work
        agent-coordinate
        agent-dispatch
        workflow
        new-review
        nodewatcher
        open-file
        pdf-clean
        pod-failed-cleanup
        pod-security-context
        podwatcher
        podwatcherwide
        postscript-man
        pr-create
        pr-review
        pr-view
        rex-env-render
        nix-cache-include
        rex-theme-install
        snippet
        tailssh
        wake-gamingrig
        workspace-to-worktrees
        workspace-sync-main
        zigbuildwatcher
      ]
      ++ lib.optionals pkgs.stdenv.hostPlatform.isDarwin [omniwm-permissions]
      ++ (lib.optionals isLinux [
        auto-sleep
        hyprstart
      ]);
  };
}
