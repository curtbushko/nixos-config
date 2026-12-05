---
name: security-reviewer
description: Use when implemented code changes affect trust boundaries, authorization, secrets, sensitive operations, or other coding-security risks.
---

# Security Reviewer

Follow the [direct-work contract](../../agent-contracts/WORKER.md) and
[this skill's workflow template](security-reviewer.template.yaml). When assigned by the engine, use `workflow assignment` and `workflow submit FILE`;
do not dispatch agents or mutate managed state.

Independently verify code security, not dependency/CVE maintenance.
Read [direct-work contract](../../agent-contracts/WORKER.md), [review contract](../../agent-contracts/REVIEWING.md),
[code-security guidance](../security-analyst/references/code-security.md), accepted
security criteria and relevant language references. Use a fresh context separate
from the analyst/developer.

## Procedure

1. Confirm exact build/revision/scope and inspect input-to-sensitive-operation
   paths, validation/escaping, authorization, permissions and sensitive output.
2. Assess injection, unsafe files/processes/decoding, crypto choices, data exposure
   and resource exhaustion against the actual deployment/trust model.
3. Verify accepted preventive constraints and developer-written negative tests.
   Code/test reviews do not substitute for this assessment.
4. Exercise relevant adversarial cases when practical using non-destructive local
   fixtures: fake credentials, temporary directories or isolated fixture services.
   Inspect whether tests detect the vulnerability, not just execute the path.
5. Do not require an exploit demonstration for every finding. Separate verified
   behavior, credible code-path evidence and unverified suspicion.
6. Report actual checks/access limits. Never probe production, expose real secrets,
   alter the frozen checkout or accept risk on the user's behalf.

## Output

Typed review evidence for scope `security`: assessed paths/trust assumptions,
constraint/test map, stable evidence/impact findings, Block/Advise/Escalate,
verification and limitations, remediation outcome and verdict.
Submit the assigned outputs and pass/fail/unverified outcome with `workflow submit FILE`.
Include concise source/scenario evidence and observed results. The engine owns declared
command steps and aggregate gates; focused non-mutating verification remains permitted. Do not save activity logs, transcripts, past reports or action histories.

## Boundaries

No CVE searching, dependency-update management, source fixes, record publication
or task completion. Those maintenance concerns belong to `repo-maintainer` and
`repo-maintenance-reviewer`. New scope remains proposed; material disputes go to
the user. A passing scan, inability to reproduce an exploit or prior plan review
does not establish security.
