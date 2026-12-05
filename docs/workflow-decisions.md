# Workflow decision register

Source: explicit user approvals/corrections in the 2026-11-29 conversation and the
subsequent explicitly identified corrections below. These are
design decisions, not verification claims. IDs below were assigned in that discussion;
no retrospective exact timestamps have been invented for unnumbered agreements.

| ID | State | Decision / relationship |
|---|---|---|
| AGENT-20261129-130841 | Refined | Jira-facing work items use status, key and parent. Later correction limits these names to work items, not runtime fields. |
| AGENT-20261129-132712 | Superseded | Initial actor/workflow-envelope proposal was not approved; replaced by the subsequent incremental agreements below. |
| AGENT-20261129-133353 | Accepted | One Director owns delivery of one Story and its Sub-tasks through integrated acceptance. |
| AGENT-20261129-133546 | Rejected | Story Coordinator naming; user ultimately chose Director instead. |
| AGENT-20261129-133940 | Accepted | Sub-tasks are deliverables, not individual builder/reviewer assignments. |
| AGENT-20261129-134025 | Rejected | Runtime dispatching individual workers. Correction: Runtime places Directors; each Director supervises its workers locally. |
| AGENT-20261129-134421 | Accepted | Actors have workflows; Jira work items remain separate inputs. |
| AGENT-20261129-135824 | Accepted | Steps support agent work and deterministic commands/checks. |
| AGENT-20261129-140011 | Accepted | Prerequisite dependency graph, not a forced sequence. |
| AGENT-20261129-140106 | Accepted | Reusable definitions and execution runs are separate records. |
| AGENT-20261129-140216 | Accepted | Runs pin immutable template versions; no silent live upgrades. |
| AGENT-20261129-140400 | Accepted | Results are valid only for the inputs actually assessed. |
| AGENT-20261129-140442 | Accepted | Shared step fields: id, kind, needs, inputs, action, criteria, outputs. |
| AGENT-20261129-140843 | Refined | Template composition; generic issue-level templates versus specific agent procedures, with no extra Directors. |
| AGENT-20261129-141351 | Accepted | Specific agent-template bindings are selected per Sub-task at run preparation. |
| AGENT-20261129-141557 | Accepted | Director selects/records required bindings before dispatch. |
| AGENT-20261129-141827 | Accepted | Bindings add requirements, never weaken generic mandatory requirements. |
| AGENT-20261129-142050 | Accepted | Explicit failure/recovery routes. |
| AGENT-20261129-142304 | Accepted | Configurable bounded recovery; exhaustion blocks, never waives checks. |
| AGENT-20261129-144433 | Accepted | Execution state, outcome and issue status are distinct. |
| AGENT-20261129-152541 | Accepted | Durable engine state is authoritative independently of process/conversation lifetime. |
| AGENT-20261129-153139 | Accepted | Structured acceptance criteria are an engine extension on work items. |
| AGENT-20261129-154035 | Accepted | Parent, blocks/is blocked by and relates to have separate semantics. |
| AGENT-20261129-154757 | Accepted | Cross-Story blocking, including direct Story blockers, preserves Director ownership. |
| AGENT-20261129-160803 | Accepted | Blocking/prerequisite graphs are acyclic; bounded repair routes may loop. |
| AGENT-20261129-161605 | Accepted | Work-item record shape; no runtime/agent fields. |
| AGENT-20261129-163630 | Refined | Named YAML workflow-template shape remains available for skills/custom definitions. Explicit 2026-11-30 correction moves generic orchestration into the workflow tool as typed Go definitions, with standard field options; versioned snapshots remain immutable. |
| AGENT-20261129-164112 | Accepted | Run pins template/bindings, concrete inputs and current progress. |
| AGENT-20261129-164829 | Accepted | One Story run owns logical Sub-task runs; child runs are not actors. |
| AGENT-20261129-165127 | Accepted | Issue-status transitions are declared in generic templates. |
| AGENT-20261129-165339 | Accepted | Named statuses map to Jira's To Do / In Progress / Done categories. |
| AGENT-20261129-165511 | Accepted | Engine-enforced declarative transition conditions. |
| AGENT-20261129-170005 | Accepted | children/forEach composes versioned child templates. |
| AGENT-20261129-170315 | Accepted | needs may reference child-group outcomes, not issue Done status. |
| AGENT-20261129-170359 | Accepted | Specific templates describe the assigned actor's work; skill actions do not launch nested actors. |
| AGENT-20261129-171614 | Accepted | Runtime shares the structure and adds Director placement. |
| AGENT-20261129-171730 | Accepted | Explicit simple input/output types. |
| AGENT-20261129-172228 | Accepted | Explicit ref objects; strings remain literal, no expression evaluation. |
| AGENT-20261129-180103 | Deferred | Extra verification-source mechanism was not approved. Builders always have independent reviewers; ordinary review steps supply external verification. No extra verifier actor. |
| AGENT-20261129-180615 | Accepted | Review role binds multiple independent reviewers; every required verdict must pass. |
| AGENT-20261129-182209 | Accepted | onFailure/recovery/restartAt/budget/onExhausted YAML representation. |
| AGENT-20261129-182802 | Refined | Explicit completion gates retained; candidate-only Sub-task completion replaced by AGENT-20261129-213032. |
| AGENT-20261129-185007 | Accepted | pending, in-progress, blocked, completed, failed, cancelled execution states. |
| AGENT-20261129-185311 | Accepted | pass, fail, unverified, null outcomes. |
| AGENT-20261129-190551 | Accepted | Exclusive Story claim; disconnection does not authorize takeover. |
| AGENT-20261129-190752 | Accepted | key, runID and executionID are distinct identities. |
| AGENT-20261129-195404 | Accepted | Execution actor/node/supervisor envelope. |
| AGENT-20261129-200507 | Accepted | parentRunID is composition, not issue ancestry or actor supervision. |
| AGENT-20261129-200818 | Accepted | Failed checks/reviews may return valid recovery outputs. |
| AGENT-20261129-211941 | Accepted | Typed outputs with requiredOn by outcome. |
| AGENT-20261129-213032 | Accepted | Sub-task includes integration; Story owns combined final verification. Refines AGENT-20261129-182802. |
| AGENT-20261129-220108 | Accepted | Exclusive declared writable-resource access; changed candidates need current checks/reviews. |
| AGENT-20261129-222250 | Accepted | Whole-workflow typed output mappings form a reusable interface. |

## Subsequent accepted corrections

| ID | State | Decision / relationship |
|---|---|---|
| WORKFLOW-20261204-234610 | Accepted | User explicitly approved updating contracts, authoring/delivery skills and regression checks so descriptions remain stable requirements. Ordinary launch, review, failure, repair, completion and resume use existing statuses/results/findings/assessments, never append handoffs or rewrite descriptions. Only an explicitly approved requirements change permits editing them under existing scope gates. Shared procedures/design are referenced, not copied into every task. No new schema/tracker or automatic cleanup of oversized live descriptions is authorized. ID assigned when recording this approval, not an asserted timestamp of its original reply. |
| WORKFLOW-20261204-215624 | Accepted | Explicit user correction: show live Pi responses/tool activity in Director and worker panes without saving session transcripts; show brief coordination and final Story result in the Director pane, not a separate Runtime/progress pane. Refines the visibility/Director-cleanup portion of WORKFLOW-20261202-170716; preserves worker quiescence cleanup and workflow evidence. Implementation keeps the stopped Director result readable and retains the required terminal bridge/supervision, rather than treating Nix's `.workflow-wrapped` process name as an extra agent. Existing live runs/panes and installed generations are not replaced or activated. ID assigned when recording the correction, not an asserted timestamp of its original approval. |
| WORKFLOW-20261203-204414 | Accepted | User explicitly instructed: “make workflow the sole supported orchestration path.” Retire the shell launchers/runtime, their packaging/tests and conflicting active guidance; keep one Director per Story under Runtime supervision. Refines the interface/implementation portion of SKILLS-20261127-123453; preserves independent review, source gates and human authority. Preserve historical template versions, engine payload meanings, existing records, installed generations, running agents and user staging. No activation, migration, project-state publication or live replacement is authorized. ID assigned when recording this approval, not an asserted timestamp of the original reply. |
| WORKFLOW-20261203-010004 | Accepted | Explicit user correction: reuse the existing Story Rex session rather than creating another session for each Director replacement. Session identity is separate from execution identity; replacement still gets a fresh supervised actor/tab. Refines WORKFLOW-20261202-093139 and supersedes its implementation choice to create a session per replacement. Existing duplicates are not merged/closed or running actors restarted implicitly. ID assigned when recording the correction, not an asserted timestamp of its original approval. |
| WORKFLOW-20261202-170716 | Refined | Explicit user correction: Rex windows are live execution surfaces, not retained history. Close actor terminals after verified quiescence, retaining workflow records instead. Refines WORKFLOW-20261202-093139; does not authorize closing unknown writers or unrelated user panes. WORKFLOW-20261204-215624 subsequently clarifies live visibility independently of saved history and retains the stopped Director result for reading; worker cleanup remains. ID assigned when recording the correction, not an asserted timestamp of its original approval. |
| WORKFLOW-20261202-093139 | Accepted | Explicit user handoff authorizes implementing supervised Rex launch support: one Story-key session, Director in the initial tab, per-worker role/execution-ID tabs, one prepared checkout, no detached writers or headless bypass. Preserve capabilities, cancellation, physical exit/quiescence, frozen-source and single-writer gates. Host/Home Manager activation is not authorized. ID assigned when recording the request, not an asserted timestamp of its original approval. |
| WORKFLOW-20261201-210722 | Accepted | Explicitly approved: to-stories and write-story author one draft Story YAML work-item file per key under .workflow/stories/, following the work-item fields, with an optional non-authoritative Markdown index. Draft authoring does not import, dispatch or approve records. Version 2 planning templates require reported storyFiles paths; version 1 remains unchanged. |
| WORKFLOW-20261130-154241 | Accepted | Explicitly approved in conversation: keep developer TDD mandatory; reviewer gates assess meaningful regression detection and current GREEN behavior, not independent proof of historical execution order. New producer-template versions export the corrected rubric; old versions/verdicts remain unchanged and reassessment uses an explicit new run. |

## Unnumbered explicit agreements and corrections

- Explicit 2026-11-30 instruction: move generic workflow templates out of Home
  Manager and into the workflow tool, express their contents as structs/types,
  and expose standard choices for fields such as status. This refines
  AGENT-20261129-163630 without changing existing version-1 workflow meanings;
  skill-specific/custom YAML remains supported.

- Jira-compatible independent engine; Jira synchronization is out of scope.
- Epic → Story → Sub-task; Epic scope remains human-owned.
- Director is the chosen actor/skill name, replacing coordinator terminology for this actor.
- Work items gain summary and issuetype; generic assignments are not issues.
- Dotted Sub-task keys were proposed by the user and then explicitly withdrawn.
  Independent keys and explicit parent links remain the design.
- YAML conversion/named template files were separately authorized and implemented before
  authorization to implement the remaining engine decisions.
- Runtime is separate to support multiple Directors at different machines/locations;
  a Director's own builders/reviewers stay on its node.
- Explicit 2026-11-30 correction: one checkout per Director/Story, shared by builders,
  reviewers and command checks. Independent review requires a fresh agent context,
  not another checkout; replacement executions reuse it. This supersedes the former
  per-execution-worktree implementation choice, not the independent-review gates.
  The local adapter implements sequencing and checkout reservations; existing
  worktrees are preserved, not implicitly migrated or removed.
