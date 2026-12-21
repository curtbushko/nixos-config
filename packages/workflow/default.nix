{
  pkgs,
  lib,
  buildGoModule,
  makeWrapper,
  yq-go,
  git,
  go-task,
  bash,
  jq,
  openssh,
  ...
}: let
  resources = import ../../modules/home/llm/agent-contracts/resources.nix {inherit pkgs;};
  runtimeInputs = [yq-go git go-task bash openssh];
in
  buildGoModule {
    pname = "workflow";
    version = "0.1.0";
    src = ./src;
    vendorHash = null;
    subPackages = ["cmd/workflow"];
    nativeBuildInputs = [makeWrapper];
    nativeCheckInputs = [yq-go git go-task bash jq];
    preCheck = ''
      export WORKFLOW_TEST_RESOURCES=${resources}
    '';
    checkPhase = ''
      runHook preCheck
      go test ./...
      runHook postCheck
    '';
    passthru = {inherit resources runtimeInputs;};
    doInstallCheck = true;
    installCheckPhase = ''
      runHook preInstallCheck
      mkdir -p "$TMPDIR/workflow-install-home"
      env -i HOME="$TMPDIR/workflow-install-home" PATH=/nonexistent \
        WORKFLOW_SKILL_ROOT=/missing \
        "$out/bin/workflow" --store "$TMPDIR/workflow-install-state" template bootstrap > "$TMPDIR/workflow-bootstrap.json"
      env -i HOME="$TMPDIR/workflow-install-home" PATH=/nonexistent \
        "$out/bin/workflow" --store "$TMPDIR/workflow-install-state" template list > "$TMPDIR/workflow-templates.json"
      for expected in runtime-dispatch@1 director@1 story-delivery@1 subtask-delivery@1 story-acceptance@1 go-developer@1 node-developer@1 zig-developer@1; do
        ${jq}/bin/jq -e --arg id "$expected" 'index($id) != null' "$TMPDIR/workflow-templates.json" >/dev/null
      done
      test -f ${resources}/skills/director/SKILL.md
      test -f ${resources}/agent-contracts/ENGINE.md
      ${lib.concatMapStringsSep "\n" (dependency: ''
          grep -F '${lib.getBin dependency}/bin' "$out/bin/workflow" >/dev/null || {
            echo 'Installed workflow wrapper is missing a declared runtime dependency' >&2
            exit 1
          }
        '')
        runtimeInputs}
      runHook postInstallCheck
    '';
    postInstall = ''
      wrapProgram "$out/bin/workflow" \
        --prefix PATH : "${lib.makeBinPath runtimeInputs}:$out/bin" \
        --set WORKFLOW_SKILL_ROOT ${resources}/skills
    '';
    meta = {
      description = "Versioned actor workflow engine with Jira-shaped work items";
      mainProgram = "workflow";
      platforms = lib.platforms.unix;
    };
  }
