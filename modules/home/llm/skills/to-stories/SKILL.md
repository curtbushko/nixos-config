---
name: to-stories
description: Use when proposing Stories and their dependency graph and requirement coverage within an approved Epic.
---

# Requirements to Delivery Stories

Follow [direct-work ownership](../../agent-contracts/WORKER.md) and your
[workflow template](to-stories.template.yaml), [hierarchy](../../agent-contracts/HIERARCHY.md)
and [Story-file contract](../../agent-contracts/STORY-FILES.md).
Produce separate draft Story work-item files under the human-owned Epic, not engine
records or one combined Markdown plan.

1. Read the supplied approved requirements/design, stable requirement IDs, constraints,
   public contracts and actual approval sources. Identify consequential gaps.
2. Propose coherent, independently verifiable Stories covering every accepted
   requirement. Identify deliverable, producer/consumer prerequisites, interface
   inputs/outputs, integration points, ownership overlap and verification.
3. Prefer actual Sub-task edges; reserve whole-Story barriers for genuine needs.
   Numbering/order never creates a dependency or forces independent work into a chain.
4. Map every requirement to Stories, eventual Sub-tasks and observable evidence. Keep
   deferred scope/rationale and unresolved choices explicit; do not invent approval.
5. Describe ownership-bounded implementation Sub-tasks with their own RED/GREEN/refactor
   cycle, not independently completable test work. Follow [stable task descriptions](../../agent-contracts/WORKER.md#stable-task-descriptions):
   keep each description task-local; reference shared design/skills instead of copying
   parent text. Execution updates, findings and retries belong in workflow results.
6. Write one plain YAML work-item object per Story at project-root
   `.workflow/stories/<KEY>.yaml`, following `work-item.template.yaml` fields:
   key, Story issuetype, Epic parent, summary, description, status, structured
   acceptanceCriteria and issuelinks. Preserve stable keys and existing files.
7. Parse/check each file against the Story-file contract and approved Epic context.
   An optional `index.md` may link files and summarize coverage/dependencies; it is
   not the authoritative Story record. Markdown-only output is incomplete.
8. Report all created paths. In managed execution return `outputs.storyFiles` and
   `outputs.result` through the assigned reporting protocol; run executable checks
   only when bound to that assignment. Outside managed execution, report artifacts
   without initializing engine context. Drafts remain unpublished until approval;
   the operator imports approved records through `workflow`; the engine enforces dependencies.

No tracker initialization, raw JSON, mirrored progress, agent launches, source implementation,
scope approval or Sub-task acceptance. Preserve existing artifacts and stable identities.
