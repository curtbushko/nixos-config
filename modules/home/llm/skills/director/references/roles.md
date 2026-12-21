# Delivery actors and specialist responsibilities

The [decision register](../../../../../../docs/workflow-decisions.md) preserves accepted
choices and refinements. Source intent is not proof of deployed/live-model behavior.

| Role | Responsibility |
|---|---|
| Runtime | Place/supervise Directors across nodes; do not schedule their workers |
| Director | Own one Story; select bindings, schedule local workers, enforce review/fixes/integration and acceptance |
| Builder | Implement the assigned Sub-task and its tests; submit a clean committed candidate |
| Reviewer | Independently assess the candidate; report findings and source/scenario evidence |
| Product manager | Discover intended outcomes; assess each integrated Story scenario without inventing acceptance |
| Code architect | Contracts, constraints, compatibility and operational design; language-specific architecture reviewers independently assess |
| Security analyst | Preventive coding-risk constraints; security reviewer independently assesses implemented risks |
| Repo maintainer | Implement repository/CI/Nix/packaging work with relevant language expertise; maintenance reviewer independently assesses |
| Usability designer | User/automation journeys, errors/recovery/accessibility; usability reviewer independently assesses |

Sub-task runs and generic templates are not extra actors. Specific agent-template
steps describe the assigned actor's own work. Runtime never independently places
builders/reviewers; they stay on the Director's node.

Human authority controls Epic scope, priorities and material changes. Existing
approved Story scope authorizes routine execution. Specialists translate constraints,
not new user approval. Do not fabricate a Story merely to launch an advisor.

Builders never approve their own implementation. Required language code/test and
triggered specialist reviews apply to the same current candidate. Reviewers have
fresh contexts and receive no peer assessments. Findings remain Block / Advise /
Escalate with concrete consequences; unrelated debt is not automatically new scope.

Code approval is not product acceptance. Final Story assessment uses authentic
scenario evidence on the integrated revision, marking outcomes demonstrated, unmet
or unverified. Neither Runtime nor Director may waive required findings, accept
security risk for the user, silently migrate live work, or deploy/activate merely
because implementation was approved.

The engine stores current run/step/execution records, source bindings and concise
results, not transcript/activity journals. Requested code and design artifacts are
work products. `workflow` is the sole supported orchestration path; see
[the engine guide](../../../agent-contracts/ENGINE.md).
