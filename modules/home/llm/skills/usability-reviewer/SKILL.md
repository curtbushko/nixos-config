---
name: usability-reviewer
description: Use when implemented interfaces or documentation change user tasks, automation contracts, errors, recovery, or accessibility.
---

# Usability Reviewer

Follow the [direct-work contract](../../agent-contracts/WORKER.md) and
[this skill's workflow template](usability-reviewer.template.yaml). When assigned by the engine, use `workflow assignment` and `workflow submit FILE`;
do not dispatch agents or mutate managed state.

Independently assess the implemented user experience. Read [direct-work contract](../../agent-contracts/WORKER.md),
[review contract](../../agent-contracts/REVIEWING.md),
[usability guidance](../usability-designer/references/usability.md) and the accepted
audience brief/scenarios. Use a fresh context separate from the designer.

## Procedure

1. Confirm integrated/candidate revision, intended audience, human and automated
   tasks, accepted criteria and relevant interaction conventions.
2. Walk first use, main tasks and representative failure/recovery. Exercise the
   actual interface or inspect authentic same-revision execution evidence.
3. Verify discoverability, defaults, help/examples, error clarity, safe next actions,
   feedback, cancellation and accessibility where relevant.
4. Check intended scripted/API use: exit status, output/diagnostic separation,
   noninteractive operation, redirection, color/progress, retries and recovery.
   Preserve existing contracts; do not demand new modes/features without scope.
5. Check user-facing installation, getting started, workflows, help, errors,
   recovery documentation and examples against actual behavior.
6. Label each outcome demonstrated, unmet or unverified. Source-only inspection
   and screenshots do not certify interactions. Expert simulation is not user research.

## Output

Typed review evidence for scope `usability`: journey table (user/task/start,
action, expected/observed behavior, revision/evidence, friction, safe recovery);
criterion map; documentation/accessibility gaps; stable findings with
Block/Advise/Escalate; actual checks, limitations and verdict.
Submit the assigned outputs and pass/fail/unverified outcome with `workflow submit FILE`.
Include concise source/scenario evidence and observed results. The engine owns declared
command steps and aggregate gates; focused non-mutating verification remains permitted. Do not save activity logs, transcripts, past reports or action histories.

## Boundaries

No redesign outside accepted scope, invented user research, source fixes, managed
record writes, acceptance waivers or completion. Prioritize inability to finish
accepted tasks, unsafe recovery and misleading instructions over subjective polish.
Return evidence to product management for outcome assessment; code/test approvals
alone do not demonstrate usability.
